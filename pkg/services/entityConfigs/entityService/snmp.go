package entityService

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	entityConfigs "github.com/grafana/grafana/pkg/services/entityConfigs"
	"github.com/grafana/grafana/pkg/services/entityConfigs/entityDao"
	"github.com/grafana/grafana/pkg/setting"
	_ "github.com/mattn/go-sqlite3"
)

type SnmpConfigProv interface {
	ImportSnmpConfig(csvConfig []models.EntitySnmpConfigCSV, ds models.DataSource) error
	GetSnmpConfig() ([]*models.EntitySnmpConfig, error)
	GetSnmpConfigById(id string) (*models.EntitySnmpConfig, error)
	AddSnmpConfig(*models.EntitySnmpConfig, models.DataSource) ([]*models.EntitySnmpConfig, error)
	DeleteSnmpConfig(id string) error
	EditSnmpConfig(*models.EntitySnmpConfig, models.DataSource) (*models.EntitySnmpConfig, error)
	UpdateAuthPassword(id string, pwds models.SnmpPasswordConfig) (Invalid bool, err error)
	UpdateEncPassword(id string, pwds models.SnmpPasswordConfig) (Invalid bool, err error)
}

type snmpConfImpl struct {
	log log.Logger
}

var NewSnmpConfService = func() SnmpConfigProv {
	return &snmpConfImpl{
		log: log.New("entityConfig_snmp"),
	}
}

func (sc *snmpConfImpl) GetSnmpConfig() (snmpConfList []*models.EntitySnmpConfig, err error) {
	time.Sleep(1 * time.Second)
	snmpConfDaoList, err := entityDao.NewSnmpDao().GetSnmpConfig()
	if err != nil {
		return
	}
	snmpConfList, err = getAllSnmpConfigFromDAOList(snmpConfDaoList)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getAllSnmpConfigFromDAOList", "GetSnmpConfig", err)
		return
	}
	return
}

func (sc *snmpConfImpl) GetSnmpConfigById(id string) (snmpConfig *models.EntitySnmpConfig, err error) {
	snmpConfDao, err := entityDao.NewSnmpDao().GetSnmpConfigById(id)
	if err != nil {
		return
	}
	if snmpConfDao.Version == "v3" {
		err = getDecryptedSnmpCred(snmpConfDao)
		if err != nil {
			sc.log.Error("unable to decrypt SNMP configuration: getDecryptedSnmpCred", "GetSnmpConfigById", err)
		}
	}

	snmpConfigval, err := getSnmpConfigFromDAO(snmpConfDao)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getSnmpConfigFromDAO", "GetSnmpConfigById", err)
		return nil, err
	}
	return &snmpConfigval, nil
}

func (sc *snmpConfImpl) AddSnmpConfig(snmpConf *models.EntitySnmpConfig, ds models.DataSource) (snmpList []*models.EntitySnmpConfig, err error) {
	msg, isvalid := validateSnmpConfig(snmpConf, ds, true)
	if !isvalid {
		err = errors.New("Invalid SNMP Configurations: " + msg)
		sc.log.Error("unable to add new snmp configuration", "validateSnmpConfig", err)
		return
	}
	snmpConfDaoList, err := entityDao.NewSnmpDao().GetSnmpConfig()
	if err != nil {
		return
	}
	for _, conf := range snmpConfDaoList {
		if conf.Hostname == snmpConf.Hostname && conf.Profile == snmpConf.Profile {
			err = errors.New("hostname already exists")
			sc.log.Error("unable to add new snmp configuration", "", err)
			return
		}
	}
	snmpConf.Id = uuid.New().String()
	snmpDAO, err := getSnmpDAOFromConfig(snmpConf)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getSnmpDAOFromConfig", "AddSnmpConfig", err)
		return
	}
	if snmpDAO.Version == "v3" {
		err = getEncryptedSnmpCred(&snmpDAO)
		if err != nil {
			sc.log.Error("unable to encrypt SNMP configuration: getEncryptedSnmpCred", "AddSnmpConfig", err)
			return
		}
	} else {
		snmpDAO.Credentials = ""
	}
	snmpDAOList, err := entityDao.NewSnmpDao().InsertSnmpConfig(&snmpDAO)
	if err != nil {
		return
	}
	snmpList, err = getAllSnmpConfigFromDAOList(snmpDAOList)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getAllSnmpConfigFromDAOList", "AddSnmpConfig", err)
		return
	}
	go func() {
		err1 := sc.saveAndRefreshBin()
		if err1 != nil {
			sc.log.Error("AddSnmpConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return
}

func (sc *snmpConfImpl) EditSnmpConfig(newSnmpConf *models.EntitySnmpConfig, ds models.DataSource) (snmpConf *models.EntitySnmpConfig, err error) {
	// fmt.Println(newSnmpConf)
	snmpConfDaoList, err := entityDao.NewSnmpDao().GetSnmpConfig()
	if err != nil {
		return
	}
	for _, conf := range snmpConfDaoList {
		if conf.Hostname == newSnmpConf.Hostname && conf.Id != newSnmpConf.Id && conf.Profile == newSnmpConf.Profile {
			err = errors.New("device Hostname/IP already exists")
			sc.log.Error("unable to edit snmp configuration", "", err)
			return
		}
	}
	msg, isvalid := validateSnmpConfig(newSnmpConf, ds, false)
	if !isvalid {
		err = errors.New("Invalid SNMP Configurations: " + msg)
		sc.log.Error("unable to edit snmp configuration", "validateSnmpConfig", err)
		return
	}
	newSnmpDAO, err := getSnmpDAOFromConfig(newSnmpConf)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getSnmpDAOFromConfig", "EditSnmpConfig", err)
		return
	}
	oldSnmpDAO, err := entityDao.NewSnmpDao().GetSnmpConfigById(newSnmpConf.Id)
	if err != nil {
		return
	}
	if newSnmpDAO.AliasName == "" {
		oldSnmpDAO.AliasName = ""
	}
	if newSnmpDAO.Version == "v3" {
		encCredentials := ""
		if oldSnmpDAO.Version == "v3" {
			encCredentials, err = getNewSnmpCredentials(oldSnmpDAO, newSnmpConf)
			if err != nil {
				sc.log.Error("unable to process SNMP configuration: getNewSnmpCredentials", "EditSnmpConfig", err)
				return
			}
		} else {
			if newSnmpConf.AuthenticationProtocol != "None" && newSnmpConf.AuthenticationPassword == "" {
				err = errors.New("invalid Authendication password")
				return
			}
			if newSnmpConf.EncryptionProtocol != "None" && newSnmpConf.EncryptionPassword == "" {
				err = errors.New("invalid Encryption password")
				return
			}
		}
		// entityConfigs.MergeConfigurations(oldSnmpDAO, &newSnmpDAO)
		if encCredentials == "" && oldSnmpDAO.Version == "v3" {
			if newSnmpConf.UserName != "" {
				err = errors.New("unable to Update Credentials")
				sc.log.Error("unable to process SNMP configuration: getNewSnmpCredentials2", "EditSnmpConfig", err)
				return
			} else if newSnmpConf.AuthenticationProtocol != "" || newSnmpConf.EncryptionProtocol != "" {
				err = errors.New("unable to Update Protocols")
				sc.log.Error("unable to process SNMP configuration: getNewSnmpCredentials3", "EditSnmpConfig", err)
				return
			}
		}
		if oldSnmpDAO.Version == "v3" {
			newSnmpDAO.Credentials = encCredentials
		} else {
			err = getEncryptedSnmpCred(&newSnmpDAO)
			if err != nil {
				sc.log.Error("unable to encrypt credentials: getEncryptedSnmpCred", "EditSnmpConfig", err)
				return
			}
		}
		newSnmpDAO.Community = ""
	} else {
		// entityConfigs.MergeConfigurations(oldSnmpDAO, &newSnmpDAO)
	}

	if (newSnmpDAO.Version == "v1" || newSnmpDAO.Version == "v2c") && oldSnmpDAO.Version == "v3" {
		newSnmpDAO.Credentials = ""
	}

	newSnmpDAO2, err := entityDao.NewSnmpDao().UpdateSnmpConfig(&newSnmpDAO)
	if err != nil {
		return
	}
	// fmt.Println(newSnmpDAO2.Description)
	if newSnmpDAO2.Version == "v3" {
		err = getDecryptedSnmpCred(newSnmpDAO2)
		if err != nil {
			sc.log.Error("unable to decrypt credentials: getDecryptedSnmpCred", "EditSnmpConfig", err)
			return
		}
	}

	snmpConf2, err := getSnmpConfigFromDAO(newSnmpDAO2)
	if err != nil {
		sc.log.Error("unable to process SNMP configuration: getSnmpConfigFromDAO", "EditSnmpConfig", err)
		return
	}
	newSnmpDAO2 = nil
	go func() {
		err1 := sc.saveAndRefreshBin()
		if err1 != nil {
			sc.log.Error("EditSnmpConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return &snmpConf2, nil
}

func (sc *snmpConfImpl) UpdateEncPassword(id string, pwds models.SnmpPasswordConfig) (Invalid bool, err error) {
	snmpConfigDAO, err := entityDao.NewSnmpDao().GetSnmpConfigById(id)
	if snmpConfigDAO != nil && snmpConfigDAO.Credentials != "" {
		err = getDecryptedSnmpCred(snmpConfigDAO)
		if err != nil {
			sc.log.Error("1 invalid SNMP configuration: ID"+id, "UpdateEncPassword", err)
			return
		}

		if snmpConfigDAO.Version != "v3" {
			err = errors.New("invalid protocol")
			sc.log.Error("2 invalid SNMP configuration: ID"+id, "UpdateEncPassword", err)
			return
		}

		cred := make(map[string]string)
		err = json.Unmarshal([]byte(snmpConfigDAO.Credentials), &cred)
		if err != nil {
			sc.log.Error("3 invalid SNMP configuration: ID"+id, "UpdateEncPassword", err)
			return
		}

		if pwds.OldPassword == cred["encryption_password"] {
			cred["encryption_password"] = pwds.NewPassword
			cred["encryption_protocol"] = pwds.Protocol
			// newcredentials, _ := json.Marshal(cred)
			var buf bytes.Buffer
			encoder := json.NewEncoder(&buf)
			encoder.SetEscapeHTML(false)
			encoder.Encode(cred)
			newcredentials := buf.String()

			snmpConfigDAO.Credentials = string(newcredentials)
			err = getEncryptedSnmpCred(snmpConfigDAO)
			if err != nil {
				sc.log.Error("4 invalid SNMP configuration: ID"+id, "UpdateEncPassword", err)
				return
			}
			err = entityDao.NewSnmpDao().UpdateSnmpCredentials(id, snmpConfigDAO.Credentials)
			if err != nil {
				sc.log.Error("5 invalid SNMP configuration: ID"+id, "UpdateEncPassword", err)
				return
			}
			cred = nil
			go func() {
				err1 := sc.saveAndRefreshBin()
				if err1 != nil {
					sc.log.Error("UpdateEncPassword: saveAndRefreshBin", "Unable to add or send bin file", err1)
				}
			}()
		} else {
			sc.log.Error("The current password entered is Invalid", id, "UpdateEncPassword")
			err = errors.New("the current password you entered is Invalid")
			Invalid = true
		}

	} else {
		sc.log.Error("invalid SNMP configuration ID"+id, "UpdateEncPassword", err)
	}
	return
}

func (sc *snmpConfImpl) UpdateAuthPassword(id string, pwds models.SnmpPasswordConfig) (Invalid bool, err error) {
	snmpConfigDAO, err := entityDao.NewSnmpDao().GetSnmpConfigById(id)
	if snmpConfigDAO != nil && snmpConfigDAO.Credentials != "" {
		err = getDecryptedSnmpCred(snmpConfigDAO)
		if err != nil {
			sc.log.Error("1 invalid SNMP configuration: ID"+id, "UpdateAuthPassword", err)
			return
		}
		if snmpConfigDAO.Version != "v3" {
			err = errors.New("invalid protocol")
			sc.log.Error("2 invalid SNMP configuration: ID"+id, "UpdateAuthPassword", err)
			return
		}

		cred := make(map[string]string)
		err = json.Unmarshal([]byte(snmpConfigDAO.Credentials), &cred)
		if err != nil {
			sc.log.Error("3 invalid SNMP configuration: ID"+id, "UpdateAuthPassword", err)
			return
		}

		if pwds.OldPassword == cred["authentication_password"] {
			cred["authentication_password"] = pwds.NewPassword
			cred["authentication_protocol"] = pwds.Protocol
			// newcredentials, _ := json.Marshal(cred)

			var buf bytes.Buffer
			encoder := json.NewEncoder(&buf)
			encoder.SetEscapeHTML(false)
			encoder.Encode(cred)
			newcredentials := buf.String()

			snmpConfigDAO.Credentials = string(newcredentials)
			err = getEncryptedSnmpCred(snmpConfigDAO)
			if err != nil {
				sc.log.Error("4 invalid SNMP configuration: ID"+id, "UpdateAuthPassword", err)
				return
			}
			err = entityDao.NewSnmpDao().UpdateSnmpCredentials(id, snmpConfigDAO.Credentials)
			if err != nil {
				sc.log.Error("5 invalid SNMP configuration: ID"+id, "UpdateAuthPassword", err)
				return
			}
			cred = nil
			go func() {
				err1 := sc.saveAndRefreshBin()
				if err1 != nil {
					sc.log.Error("UpdateAuthPassword: saveAndRefreshBin", "Unable to add or send bin file", err1)
				}
			}()
		} else {
			sc.log.Info("The current password entered is Invalid", id, "UpdateEncPassword")
			err = errors.New("the current password you entered is Invalid")
			Invalid = true
		}

	} else {
		sc.log.Error("invalid SNMP configuration ID"+id, "UpdateEncPassword", err)
	}
	return
}

func (sc *snmpConfImpl) DeleteSnmpConfig(id string) (err error) {
	err = entityDao.NewSnmpDao().DeleteSnmpConfig(id)
	if err != nil {
		return
	}
	go func() {
		err1 := sc.saveAndRefreshBin()
		if err1 != nil {
			sc.log.Error("DeleteSnmpConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return
}

func validateSnmpConfig(snmpConf *models.EntitySnmpConfig, ds models.DataSource, isnew bool) (msg string, isvalid bool) {
	// sensor name validation
	sensorNames := entityConfigs.GetSnmpSensorNames(entityConfigs.GetSensorNames(ds))
	if snmpConf.SensorName == "" || !entityConfigs.ContainsString(sensorNames, snmpConf.SensorName) {
		msg = "Invalid SensorName"
		isvalid = false
		return
	}

	// host validation
	if snmpConf.Hostname == "" && isnew {
		msg = "Invalid hostname"
		isvalid = false
		return
	}
	// version validation
	if snmpConf.Version != "v1" && snmpConf.Version != "v2c" && snmpConf.Version != "v3" {
		msg = "invalid SNMP version"
		isvalid = false
		return
	}

	// polling interval limit 60 , %5, 1
	// if (snmpConf.PollingInterval > 60 || snmpConf.PollingInterval%5 != 0) && snmpConf.PollingInterval != 1 {
	// 	msg = "invalid PollingInterval(>60 and !=%5)"
	// 	return
	// }

	// v3 fields validation
	if snmpConf.Version == "v3" {
		msg = "invalid v3 values"
		snmpConf.Community = ""
		validAuthProtocols := [4]string{"None", "MD5", "SHA1", "SHA256"}
		validEncProtocols := [5]string{"None", "DES56", "AES128", "AES192", "AES256"}

		// name validation
		if snmpConf.UserName == "" {
			msg = "invalid UserName"
			isvalid = false
			return
		}
		// protocol validation
		if !entityConfigs.ContainsString(validAuthProtocols[:], snmpConf.AuthenticationProtocol) {
			msg += ": Auth Protocol"
			isvalid = false
			return
		}
		if !entityConfigs.ContainsString(validEncProtocols[:], snmpConf.EncryptionProtocol) {
			msg += ": Enc Protocol"
			isvalid = false
			return
		}
		if isnew && snmpConf.AuthenticationProtocol != "None" {
			if snmpConf.AuthenticationPassword == "" {
				msg += ": Auth Password"
				isvalid = false
				return
			}
			if snmpConf.EncryptionProtocol != "None" && snmpConf.EncryptionPassword == "" {
				msg += ": Enc Password"
				isvalid = false
				return
			}
		}

	} else {
		if snmpConf.Community == "" && isnew {
			msg = "invalid community"
			isvalid = false
			return
		}
	}
	// access port validation
	if snmpConf.Accessport != "" {
		if _, err := strconv.Atoi(snmpConf.Accessport); err != nil {
			msg = "invalid AccessPort"
			isvalid = false
			return
		}
	}

	// profile validation
	if snmpConf.Profile == "" && isnew {
		msg = "invalid profile"
		isvalid = false
		return
	}
	isvalid = true
	return
}

func getNewSnmpCredentials(oldSnmpDAO *entityDao.SnmpConfDao, newSnmpConf *models.EntitySnmpConfig) (cred string, err error) {
	if newSnmpConf.UserName != "" {
		err = getDecryptedSnmpCred(oldSnmpDAO)
		if err != nil {
			return
		}
		credJson := make(map[string]interface{})
		err = json.Unmarshal([]byte(oldSnmpDAO.Credentials), &credJson)
		if err != nil {
			return
		}
		if newSnmpConf.UserName != "" {
			credJson["username"] = newSnmpConf.UserName
		}
		// if newSnmpConf.Context != "" {
		credJson["context"] = newSnmpConf.Context
		// }

		if oldSnmpDAO.Version == "v3" {
			if credJson["authentication_protocol"] == "None" {
				if newSnmpConf.AuthenticationProtocol != "None" && newSnmpConf.AuthenticationPassword == "" {
					err = errors.New("invaild authentication_password")
					return
				}
				credJson["authentication_password"] = newSnmpConf.AuthenticationPassword
			}
			if credJson["encryption_protocol"] == "None" {
				if newSnmpConf.EncryptionProtocol != "None" && newSnmpConf.EncryptionPassword == "" {
					err = errors.New("invaild encryption_password")
					return
				}
				credJson["encryption_password"] = newSnmpConf.EncryptionPassword
			}
		}
		if newSnmpConf.EncryptionProtocol != "" {
			credJson["encryption_protocol"] = newSnmpConf.EncryptionProtocol
		}
		if newSnmpConf.AuthenticationProtocol != "" {
			credJson["authentication_protocol"] = newSnmpConf.AuthenticationProtocol
		}
		if oldSnmpDAO.Version == "v2c" || oldSnmpDAO.Version == "v1" {
			if newSnmpConf.AuthenticationPassword != "" {
				credJson["authentication_password"] = newSnmpConf.AuthenticationPassword
			}
			if newSnmpConf.EncryptionPassword != "" {
				credJson["encryption_password"] = newSnmpConf.EncryptionPassword
			}
		}

		if newSnmpConf.EncryptionProtocol == "None" {
			credJson["encryption_password"] = ""
		}
		if newSnmpConf.AuthenticationProtocol == "None" {
			credJson["authentication_password"] = ""
			credJson["encryption_password"] = ""
			credJson["encryption_protocol"] = "None"
		}
		// fmt.Println(newSnmpConf.AuthenticationProtocol, credJson)
		// credJson2, err := json.Marshal(credJson)
		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		encoder.SetEscapeHTML(false)
		err := encoder.Encode(credJson)
		if err != nil {
			return "", err
		}

		oldSnmpDAO.Credentials = buf.String()

		// oldSnmpDAO.Credentials = string(credJson2)
		// fmt.Println("string(credJson2)", string(credJson2))
		err = getEncryptedSnmpCred(oldSnmpDAO)
		if err != nil {
			return "", err
		}
		cred = oldSnmpDAO.Credentials
		return cred, err
	} else {
		cred = oldSnmpDAO.Credentials
		return
	}
}

func getAllSnmpConfigFromDAOList(snmpDAOList []*entityDao.SnmpConfDao) (snmpList []*models.EntitySnmpConfig, err error) {
	for _, snmpDao := range snmpDAOList {
		if snmpDao.Version == "v3" {
			err = getDecryptedSnmpCred(snmpDao)
			if err != nil {
				return
			}
		}
		snmpConfig, err := getSnmpConfigFromDAO(snmpDao)
		if err != nil {
			return nil, err
		}
		snmpList = append(snmpList, &snmpConfig)
		snmpDao = nil
	}
	return
}

func getSnmpConfigFromDAO(snmpDAO *entityDao.SnmpConfDao) (snmpConf models.EntitySnmpConfig, err error) {
	snmpConf.Id = snmpDAO.Id
	snmpConf.Version = snmpDAO.Version
	snmpConf.Hostname = snmpDAO.Hostname
	snmpConf.Accessport = snmpDAO.Accessport
	snmpConf.TrapPort = snmpDAO.TrapPort
	snmpConf.SensorName = snmpDAO.SensorName
	snmpConf.PollingInterval = snmpDAO.PollingInterval
	snmpConf.AliasName = snmpDAO.AliasName
	snmpConf.Profile = snmpDAO.Profile
	snmpConf.Description = snmpDAO.Description
	snmpConf.PollingIntervalString = snmpDAO.PollingIntervalString
	// snmpConf.SensorId = snmpDAO.SensorId
	// snmpConf.Timeout = snmpDAO.Timeout
	// snmpConf.Retries = snmpDAO.Retries

	if snmpDAO.Version == "v2c" || snmpDAO.Version == "v1" {
		snmpConf.Community = snmpDAO.Community
	} else if snmpDAO.Version == "v3" {
		credentials := make(map[string]interface{})
		err = json.Unmarshal([]byte(snmpDAO.Credentials), &credentials)
		if err != nil {
			return
		}
		snmpConf.UserName = credentials["username"].(string)
		snmpConf.Context = credentials["context"].(string)
		snmpConf.AuthenticationProtocol = credentials["authentication_protocol"].(string)
		snmpConf.EncryptionProtocol = credentials["encryption_protocol"].(string)
	}

	return
}

func getSnmpDAOFromConfig(snmpConf *models.EntitySnmpConfig) (snmpDAO entityDao.SnmpConfDao, err error) {
	snmpDAO.Id = snmpConf.Id
	snmpDAO.Version = snmpConf.Version
	snmpDAO.Hostname = snmpConf.Hostname
	snmpDAO.Accessport = snmpConf.Accessport
	snmpDAO.TrapPort = snmpConf.TrapPort
	snmpDAO.SensorName = snmpConf.SensorName
	// snmpDAO.PollingInterval = snmpConf.PollingInterval
	snmpDAO.AliasName = snmpConf.AliasName
	snmpDAO.Profile = snmpConf.Profile
	snmpDAO.Description = snmpConf.Description
	snmpDAO.PollingIntervalString = snmpConf.PollingIntervalString
	snmpDAO.PollingInterval, err = GetPollingInterval(snmpDAO.PollingIntervalString)
	if err != nil {
		return
	}

	val := strings.Split(snmpConf.SensorName, "-")
	snmpDAO.SensorId, err = strconv.Atoi(val[len(val)-1])
	if err != nil {
		return
	}
	// snmpDAO.Timeout = snmpConf.Timeout
	// snmpDAO.Retries = snmpConf.Retries

	if snmpConf.AuthenticationProtocol == "None" {
		snmpConf.EncryptionProtocol = "None"
		snmpConf.AuthenticationPassword = ""
		snmpConf.EncryptionPassword = ""
	}

	if snmpConf.EncryptionProtocol == "None" {
		snmpConf.EncryptionPassword = ""
	}

	if snmpConf.Version == "v2c" || snmpConf.Version == "v1" {
		snmpDAO.Community = snmpConf.Community
	} else if snmpConf.Version == "v3" {
		// credentials, err1 := json.Marshal(map[string]interface{}{
		// 	"username":                snmpConf.UserName,
		// 	"context":                 snmpConf.Context,
		// 	"authentication_protocol": snmpConf.AuthenticationProtocol,
		// 	"authentication_password": snmpConf.AuthenticationPassword,
		// 	"encryption_protocol":     snmpConf.EncryptionProtocol,
		// 	"encryption_password":     snmpConf.EncryptionPassword,
		// })

		credentials := map[string]string{
			"username":                snmpConf.UserName,
			"context":                 snmpConf.Context,
			"authentication_protocol": snmpConf.AuthenticationProtocol,
			"authentication_password": snmpConf.AuthenticationPassword,
			"encryption_protocol":     snmpConf.EncryptionProtocol,
			"encryption_password":     snmpConf.EncryptionPassword,
		}
		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		encoder.SetEscapeHTML(false)
		err1 := encoder.Encode(credentials)

		if err1 != nil {
			err = err1
			return
		}
		// snmpDAO.Credentials = string(credentials)
		snmpDAO.Credentials = buf.String()
	}
	return
}

func getEncryptedSnmpCred(snmpDAO *entityDao.SnmpConfDao) (err error) {
	uuid16 := uuid.Must(uuid.Parse(snmpDAO.Id))
	iv, _ := uuid16.MarshalBinary()
	encCred, err := entityConfigs.EncryptText(snmpDAO.Credentials, iv)
	if err != nil {
		return
	}
	snmpDAO.Credentials = encCred
	return
}

func getDecryptedSnmpCred(snmpDAO *entityDao.SnmpConfDao) (err error) {
	uuid16 := uuid.Must(uuid.Parse(snmpDAO.Id))
	iv, _ := uuid16.MarshalBinary()
	decCred, err := entityConfigs.DecryptText(snmpDAO.Credentials, iv)
	if err != nil {
		return
	}
	snmpDAO.Credentials = decCred
	return
}

func (sc *snmpConfImpl) saveAndRefreshBin() (err error) {
	snmpConfigList, err := entityDao.NewSnmpDao().GetSnmpConfig()
	if err != nil {
		return
	}

	type SnmpConf struct {
		Id                    string
		Version               string
		Hostname              string
		Accessport            string
		TrapPort              int
		Credentials           string
		SensorId              int
		Community             string
		PollingInterval       int
		AliasName             string
		Profile               string
		Description           string
		PollingIntervalString string
	}

	var snmpConfSlice []*SnmpConf
	for _, config := range snmpConfigList {
		snmpConf := SnmpConf{
			config.Id,
			config.Version,
			config.Hostname,
			config.Accessport,
			config.TrapPort,
			config.Credentials,
			config.SensorId,
			config.Community,
			config.PollingInterval,
			config.AliasName,
			config.Profile,
			config.Description,
			config.PollingIntervalString,
		}
		snmpConfSlice = append(snmpConfSlice, &snmpConf)
	}

	// for _, config := range snmpConfigList {
	// 	vals := strings.Split(config.SensorName, "-")
	// 	config.SensorName = strings.Join(vals[:len(vals)-1], "-")
	// }

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_snmp_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	// defer writer.Flush()

	headers := []string{}
	v := reflect.ValueOf(SnmpConf{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(snmpConfSlice) == 0 {
		writer.Flush()
		err = sc.hostBinRefresh(fName, setting.PlatformUrl)
		return
	}

	for _, snmp := range snmpConfSlice {
		snmp.Credentials = hex.EncodeToString(entityConfigs.Decode(snmp.Credentials))
		val := reflect.Indirect(reflect.ValueOf(snmp))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		for i := range row {
			row[i] = strings.ReplaceAll(row[i], "\\n", "")
			row[i] = strings.ReplaceAll(row[i], "\n", "")

			row[i] = strings.ReplaceAll(row[i], "\\t", "")
			row[i] = strings.ReplaceAll(row[i], "\t", "")

			row[i] = strings.ReplaceAll(row[i], "\\r", "")
			row[i] = strings.ReplaceAll(row[i], "\r", "")

			row[i] = strings.ReplaceAll(row[i], "\\b", "")
			row[i] = strings.ReplaceAll(row[i], "\b", "")
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = sc.hostBinRefresh(fName, setting.PlatformUrl)
	return
}

func (sc *snmpConfImpl) hostBinRefresh(fName string, url string) (err error) {
	file, err := os.Open(fName)
	if err != nil {
		return
	}
	defer file.Close()

	res, err := http.Post(url+"/face/refresh/snmp", "application/octet-stream", file)
	if err != nil {
		return
	}

	message, _ := ioutil.ReadAll(res.Body)
	sc.log.Info("face refresh response: ", "", string(message))

	defer res.Body.Close()
	return
}

func (sc *snmpConfImpl) ImportSnmpConfig(csvConfig []models.EntitySnmpConfigCSV, ds models.DataSource) (err error) {
	// var csvConfig []models.EntitySnmpConfigCSV
	// err1 := gocsv.UnmarshalFile(csvFile, &csvConfig)
	// if err1 != nil {
	// 	return err1
	// }
	snmpMap := make(map[string]string)
	var snmpConfDAOArr []*entityDao.SnmpConfDao

	snmpConfDaoList, err2 := entityDao.NewSnmpDao().GetSnmpConfig()
	if err2 != nil {
		sc.log.Error("unable to add snmp configurations. GetSnmpConfig", "ImportSnmpConfig", err2)
		err = errors.New("unable to add snmp configurations")
		return err
	}

	for _, snmpVal := range snmpConfDaoList {
		snmpMap[snmpVal.Hostname] = snmpVal.Profile
	}

	for _, v := range csvConfig {
		snmpCnf := models.EntitySnmpConfig{
			Id:                     uuid.New().String(),
			Version:                v.Version,
			Hostname:               v.Hostname,
			AliasName:              v.AliasName,
			Accessport:             v.Accessport,
			TrapPort:               v.TrapPort,
			Community:              v.Community,
			UserName:               v.UserName,
			Context:                v.Context,
			AuthenticationProtocol: v.AuthenticationProtocol,
			AuthenticationPassword: v.AuthenticationPassword,
			EncryptionProtocol:     v.EncryptionProtocol,
			EncryptionPassword:     v.EncryptionPassword,
			SensorName:             v.SensorName,
			Timeout:                v.Timeout,
			Retries:                v.Retries,
			// PollingInterval:        v.PollingInterval,
			Profile:               v.Profile,
			Description:           v.Description,
			PollingIntervalString: v.PollingIntervalString,
		}
		snmpCnf.PollingInterval, err = GetPollingInterval(snmpCnf.PollingIntervalString)
		if err != nil {
			err = errors.New("invalid SNMP Configurations: Invalid polling interval ")
			sc.log.Error("unable to add snmp configuration. GetPollingInterval", "ImportSnmpConfig", err)
			return
		}

		msg, isvalid := validateSnmpConfig(&snmpCnf, ds, true)
		if !isvalid {
			err = errors.New("Invalid SNMP Configurations: " + msg)
			sc.log.Error("unable to add snmp configuration. validateSnmpConfig", "ImportSnmpConfig", err)
			return
		}

		for _, conf := range snmpConfDaoList {
			if conf.Hostname == snmpCnf.Hostname && conf.Profile == snmpCnf.Profile {
				err = errors.New("snmp hostname already exists. hostname:" + conf.Hostname)
				sc.log.Error("unable to add snmp configuration. hostname already exists.", "ImportSnmpConfig", err)
				return err
			} else {
				snmpMap[conf.Hostname] = conf.Profile
			}
		}

		snmpCnfDAO, err := getSnmpDAOFromConfig(&snmpCnf)
		if err != nil {
			sc.log.Error("unable to add snmp configuration. getSnmpDAOFromConfig", "ImportSnmpConfig", err)
			err = errors.New("unable to add snmp configuration")
			return err
		}
		if snmpCnfDAO.Version == "v3" {
			err = getEncryptedSnmpCred(&snmpCnfDAO)
			if err != nil {
				sc.log.Error("unable to encrypt SNMP configuration: getEncryptedSnmpCred", "ImportSnmpConfig", err)
				return err
			}
		}
		snmpConfDAOArr = append(snmpConfDAOArr, &snmpCnfDAO)
	}

	err2 = entityDao.NewSnmpDao().ImportSnmpConfig(snmpConfDAOArr)
	if err2 != nil {
		sc.log.Error("unable to add snmp configuration. dao.ImportSnmpConfig", "ImportSnmpConfig", err2)
		err = errors.New("unable to add snmp configurations")
		return err
	}
	go func() {
		err1 := sc.saveAndRefreshBin()
		if err1 != nil {
			sc.log.Error("ImportSnmpConfig: saveAndRefreshBin", "Unable to import SNMP configurations", err1)
		}
	}()
	return
}

func Respond(i int, s string) {
	panic("unimplemented")
}
