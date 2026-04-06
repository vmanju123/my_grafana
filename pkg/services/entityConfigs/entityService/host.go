package entityService

import (
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	entityDao "github.com/grafana/grafana/pkg/services/entityConfigs/entityDao"
	"github.com/grafana/grafana/pkg/setting"
)

type hostConfigType struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Domain   string `json:"domain"`
	Keyfile  string `json:"keyfile"`
}

// type HostConfigRes struct {
// 	Id             string `json:"id"`
// 	Name           string `json:"name"`
// 	Protocol       string `json:"protocol"`
// 	Hostname       string `json:"hostname"`
// 	Accessport     string `json:"accessport"`
// 	HostUsername   string `json:"host_username"`
// 	HostDomain     string `json:"host_domain"`
// 	HostSensorName string `json:"host_sensor_name"`
// }

type HostConfigProv interface {
	GetHostConfig() ([]*models.EntityHostConfig, error)
	GetHostConfigById(id string) (*models.EntityHostConfig, error)
	AddHostConfig(*models.EntityHostConfig, models.DataSource) ([]*models.EntityHostConfig, error)
	EditHostConfig(*models.EntityHostConfig, models.DataSource) (*models.EntityHostConfig, error)
	DeleteHostConfigById(id string) error
	UpdatePassword(*models.ChangePassword, string) (bool, error)
	BulkUploadHosts(hostConfigCsv []models.HostConfigCsv, filename string, ds models.DataSource) (status int, invalidData bool, err error)
	GetBlacklistedHosts() ([]*models.EntityBlacklist, error)
	GetHostCsvFileDetails() ([]*models.EntityFileDetails, error)
	DeleteBlacklistedHostConfig(id string) error
	// UpdateBlacklistedHost(id string, bl_host *models.EntityBlacklist, host *models.EntityHostConfig) error
	// saveAndRefreshBin() (err error)
}

type hostConfImpl struct {
	log log.Logger
}

var NewHostConfig = func() HostConfigProv {
	return &hostConfImpl{
		log: log.New("entityConfig_host"),
	}
}

func (hc *hostConfImpl) BulkUploadHosts(hostConfigCsv []models.HostConfigCsv, filename string, ds models.DataSource) (status int, invalidData bool, err error) {
	hostCheckList := make(map[string]interface{})
	var blacklistedHosts []*entityDao.EntityBlacklist
	var validhostConfigs []*models.EntityHostConfig
	var hasChanges bool

	fileDetails := models.EntityFileDetails{
		Filename: filename,
		Filetype: "csv",
		Entity:   "host",
		Count:    len(hostConfigCsv),
	}

	id, err := entityDao.NewHostDao().AddFileDetailsForBulkHost(fileDetails)
	if err != nil {
		return 400, invalidData, err
	}

	hostConfigList, err := entityDao.NewHostDao().GetHostConfig()
	if err != nil {
		return 400, invalidData, err
	}
	for _, hconfig := range hostConfigList {
		if hconfig.Name == "host" {
			hostCheckList[hconfig.Hostname] = nil
		}
	}

	getBlackListType := func(count int, status string, host models.HostConfigCsv) (blcList *entityDao.EntityBlacklist) {
		return &entityDao.EntityBlacklist{
			Status:       status,
			Entity:       "host",
			CsvFilename:  filename,
			CsvFileId:    int(id),
			LineNo:       count + 2,
			Hostname:     host.Hostname,
			Domain:       host.Domain,
			SensorName:   host.SensorName,
			DateUploaded: time.Now(),
			Description:  host.Description,
		}
	}
	for i, host := range hostConfigCsv {
		// validate the host/ip is unique
		if _, ok := hostCheckList[host.Hostname]; ok {
			invalidData = true
			blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "error: Host/IP already exists. ", host))
			continue
		} else {
			hostCheckList[host.Hostname] = nil
		}

		// to get a credentials in hostConfigType model
		hcType, err := hc.getCredentialForBulkHosts(host.Username, host.Password, host.Domain, host.KeyfilePath, host.HasKeyfile)
		if err != nil {
			invalidData = true
			blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "error in getting credentials. "+err.Error(), host))
			continue
		}

		hvTypeBArr, err := json.Marshal(hcType)
		if err != nil {
			invalidData = true
			blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "error in parsing credentials. "+err.Error(), host))
			continue
		}

		hostConfig := getHostConfigFromHostConfigCSV(host, hvTypeBArr, filename)
		hostConfig.Id = uuid.New().String()
		hostConfig.FileId = int(id)

		hostConfig.PollingInterval, err = getPollingInterval(hostConfig.PollingIntervalString)
		if err != nil {
			invalidData = true
			blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "error in parsing PollingIntervalString. "+err.Error(), host))
			continue
		}

		if err = hc.validateHostconfig(hostConfig, ds, true); err == nil {
			if err = hc.encryptHostCredentials(hostConfig); err != nil {
				invalidData = true
				blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "unable to encrypt credentials. "+err.Error(), host))
				continue
			}
			validateAndAssignPorts(hostConfig)
			hc.applyHostCredentialValues(hostConfig)
			hasChanges = true
			validhostConfigs = append(validhostConfigs, hostConfig)
			// fmt.Println(2, hostConfig)
		} else {
			invalidData = true
			// fmt.Println("error", err)
			blacklistedHosts = append(blacklistedHosts, getBlackListType(i, "invalid record. "+err.Error(), host))
			continue
		}
	}
	err = entityDao.NewHostDao().BulkUploadtHostConfig(validhostConfigs)
	if err != nil {
		return 400, invalidData, err
	}
	// fmt.Println("valid", validhostConfigs)
	// fmt.Println("invalid", blacklistedHosts)
	if len(blacklistedHosts) > 0 {
		err = entityDao.NewHostDao().InsertBlacklistedHosts(blacklistedHosts)
		if err != nil {
			return 400, invalidData, err
		}
	}
	if hasChanges {
		go func() {
			err1 := hc.saveAndRefreshBin()
			if err1 != nil {
				hc.log.Error("BulkUploadHosts: saveAndRefreshBin", "Unable to add or send bin file", err1)
			}
		}()
	}

	{
		fileDetails.Success = len(validhostConfigs)
		fileDetails.Invalid = len(blacklistedHosts)
		fileDetails.Id = int(id)
		err := entityDao.NewHostDao().UpdateFileDetailsCountForBulkHost(fileDetails)
		if err != nil {
			return 400, invalidData, err
		}

	}
	return 201, invalidData, nil
}

func getHostConfigFromHostConfigCSV(host models.HostConfigCsv, hvTypeBArr []byte, filename string) (hostConfig *models.EntityHostConfig) {
	hostConfig = &models.EntityHostConfig{
		Name:                  "host",
		Protocol:              host.Protocol,
		Hostname:              host.Hostname,
		AliasName:             host.AliasName,
		Accessport:            host.Accessport,
		Credentials:           string(hvTypeBArr),
		HasKeyfile:            host.HasKeyfile,
		FileName:              getFileNameFromPath(host.KeyfilePath),
		HostUsername:          host.Username,
		HostDomain:            host.Domain,
		HostSensorName:        host.SensorName,
		DateCreated:           fmt.Sprint(time.Now().Unix()),
		DateModified:          "",
		Version:               "1",
		PollingIntervalString: host.PollingIntervalString,
		Description:           host.Description,
	}
	return
}

func getFileNameFromPath(filepath string) (filename string) {
	if strings.Contains(filepath, "\\") {
		names := strings.Split(filepath, "\\")
		return names[len(names)-1]
	} else if strings.Contains(filepath, "/") {
		names := strings.Split(filepath, "/")
		return names[len(names)-1]
	}
	return filepath
}

func (hc *hostConfImpl) getCredentialForBulkHosts(username, password, domain, filename string, hasKeyfile bool) (hcType hostConfigType, err error) {
	// hostConfigList, err = entityDao.NewHostDao().GetHostConfig()
	if hasKeyfile {
		keyFile, err := os.ReadFile(filename)
		if err != nil {
			// fmt.Print("error in read file", err)
			return hcType, err
		}
		hcType = hostConfigType{
			Username: username,
			Keyfile:  string(keyFile),
			Domain:   domain,
		}
	} else {
		hcType = hostConfigType{
			Username: username,
			Password: password,
			Domain:   domain,
		}
	}
	return
}

func (hc *hostConfImpl) GetHostCsvFileDetails() (fileDetails []*models.EntityFileDetails, err error) {
	fileDetails, err = entityDao.NewHostDao().GetFileDetailsForBulkHost()
	return
}

func (hc *hostConfImpl) GetBlacklistedHosts() (blacklistedHosts []*models.EntityBlacklist, err error) {
	blacklistedHosts, err = entityDao.NewHostDao().GetBlacklistedHosts()
	return
}

func (hc *hostConfImpl) DeleteBlacklistedHostConfig(id string) (err error) {
	return entityDao.NewHostDao().DeleteBlacklistedHostConfig(id)
}

func (hc *hostConfImpl) GetHostConfig() (hostConfigList []*models.EntityHostConfig, err error) {
	time.Sleep(1 * time.Second)
	hostConfigList, err = entityDao.NewHostDao().GetHostConfig()
	return
}

func (hc *hostConfImpl) GetHostConfigById(id string) (hostConfig *models.EntityHostConfig, err error) {
	hostConfig, err = entityDao.NewHostDao().GetHostConfigById(id)
	return
}

func GetPollingInterval(pis string) (int, error) {
	return getPollingInterval(pis)
}

// todo: update golang to use generics
func getPollingInterval(pis string) (int, error) {
	if pis == "" {
		return 0, nil
	}
	chars := strings.Split(pis, "")
	if chars[len(chars)-1] == "s" {
		// val, err := strconv.Atoi(strings.Join(chars[:len(chars)-1], ""))
		// if err != nil {
		// 	return 0, err
		// }
		// return val / 60, nil
		return 0, nil
	} else {
		val, err := strconv.Atoi(pis)
		if err != nil {
			return 0, nil
		}
		return val, nil
	}
}

// todo: update golang to use generics
func getPollingIntervalFloat64(pis string) (float64, error) {
	if pis == "" {
		return 0, nil
	}
	chars := strings.Split(pis, "")
	if chars[len(chars)-1] == "s" {
		// val, err := strconv.Atoi(strings.Join(chars[:len(chars)-1], ""))
		// if err != nil {
		// 	return 0, err
		// }
		// dur := time.Duration(val) * time.Second
		// return dur.Minutes(), nil
		// // return float64(val) / 60, nil
		return 0, nil
	} else {
		val, err := strconv.Atoi(pis)
		if err != nil {
			return 0, nil
		}
		return float64(val), nil
	}
}

func (hc *hostConfImpl) AddHostConfig(hostConfig *models.EntityHostConfig, ds models.DataSource) (hostConfigList []*models.EntityHostConfig, err error) {
	hostConfigCheckList, err := entityDao.NewHostDao().GetHostConfig()
	if err != nil {
		hc.log.Error("unable to add new host configuration", "GetHostConfig", err)
		return
	}
	for _, conf := range hostConfigCheckList {
		// fmt.Println(conf.Hostname, hostConfig.Hostname, conf.Name, hostConfig.Name)
		if conf.Hostname == hostConfig.Hostname && conf.Name == hostConfig.Name {
			err = errors.New("hostname already exists")
			hc.log.Error("unable to add new host configuration", "", err)
			return
		}
	}
	hostConfig.Id = uuid.New().String()

	hostConfig.PollingInterval, err = getPollingInterval(hostConfig.PollingIntervalString)
	if err != nil {
		return
	}

	if hostConfig.Name == "host" {
		err = hc.validateHostconfig(hostConfig, ds, true)
		if err != nil {
			err = errors.New("invalid host configurations")
			hc.log.Error("unable to add new host configuration", "validateHostconfig", err)
			return
		}
		if err = hc.encryptHostCredentials(hostConfig); err != nil {
			err = errors.New("invalid host configurations")
			hc.log.Error("unable to add new host configuration", "encryptHostCredentials", err)
			return
		}

		validateAndAssignPorts(hostConfig)
		hc.applyHostCredentialValues(hostConfig)
	} else if hostConfig.Name == "ncm-device" {
		err = hc.validateNcmConfig(hostConfig, true)
		if err != nil {
			hc.log.Error("unable to add new host configuration", "validateNcmConfig", err)
			return
		}
		hc.encodeNcmCredentials(hostConfig)
		validateAndAssignPorts(hostConfig)
		hc.applyDefaultsForNcmConfig(hostConfig)
		// ncm valication
	} else {
		err = errors.New("invalid configurations")
		return
	}

	hostConfigList, err = entityDao.NewHostDao().InsertHostConfig(hostConfig)
	if err != nil {
		hc.log.Error("unable to add new host configuration", "InsertHostConfig", err)
	}
	go func() {
		err1 := hc.saveAndRefreshBin()
		if err1 != nil {
			hc.log.Error("AddHostConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()

	return
}

func (hc *hostConfImpl) DeleteHostConfigById(id string) (err error) {
	err = entityDao.NewHostDao().DeleteHostConfig(id)
	if err != nil {
		err = errors.New("unable to delete host")
		return
	}
	go func() {
		err1 := hc.saveAndRefreshBin()
		if err1 != nil {
			hc.log.Error("DeleteHostConfigById: saveAndRefreshBin", "Unable to delete or send bin file", err1)
		}
	}()
	return
}

// deprecated
func (hc *hostConfImpl) UpdatePassword(pwds *models.ChangePassword, Id string) (Invalid bool, err error) {
	if pwds.NewPassword == pwds.OldPassword {
		hc.log.Error("invalid password: both passwords are same", Id, err)
		err = errors.New("invalid Password: both passwords are same")
		return
	}
	hostConfig, err := entityDao.NewHostDao().GetHostWithCredentialsById(Id)
	if hostConfig != nil && hostConfig.Credentials != "" {
		if hostConfig.Name == "host" {
			if err = hc.decriptHostCredentials(hostConfig); err != nil {
				hc.log.Error("unable to update password", "decriptHostCredentials", err)
				return
			}
			var hostconftype hostConfigType
			cJsonByteArr := []byte(hostConfig.Credentials)
			err1 := json.Unmarshal(cJsonByteArr, &hostconftype)
			if err1 != nil {
				hc.log.Error("UpdatePassword: invalid server configuration", "unable to parse json 1", err1)
			}
			if pwds.OldPassword != hostconftype.Password {
				hc.log.Info("The current password entered is Invalid", Id, "")
				err = errors.New("the current password you entered is Invalid")
				Invalid = true
				return
			}
			// if pwds.OldPassword == hostconftype.Password {
			hostconftype.Password = pwds.NewPassword
			newcredentials, _ := json.Marshal(hostconftype)
			hostConfig.Credentials = string(newcredentials)
			if err = hc.encryptHostCredentials(hostConfig); err != nil {
				hc.log.Error("unable to update password", "encryptHostCredentials", err)
				return
			}
		}
		// using edit for password update
		// if hostConfig.Name == "ncm-device" {
		// 	err = hc.decodeNcmCredentials(hostConfig)
		// 	if err != nil {
		// 		hc.log.Error("unable to update password", "decodeNcmCredentials", err)
		// 	}
		// 	if pwds.OldPassword != hostConfig.Credentials {
		// 		hc.log.Info("The current password entered is Invalid", Id, "")
		// 		err = errors.New("the current password you entered is Invalid")
		// 		Invalid = true
		// 		return
		// 	}
		// 	hostConfig.Credentials = pwds.NewPassword
		// 	hc.encodeNcmCredentials(hostConfig)
		// 	return
		// }
		err = entityDao.NewHostDao().UpdatePassword(Id, hostConfig.Credentials)
		if err != nil {
			hc.log.Info("unable to update password", Id, err)
			return
		}
		go func() {
			err1 := hc.saveAndRefreshBin()
			if err1 != nil {
				hc.log.Error("UpdatePassword: saveAndRefreshBin", "Unable to update or send bin file", err1)
			}
		}()

	} else {
		hc.log.Error("invalid host configuration ID", Id, err)
	}
	return
}

func (hc *hostConfImpl) EditHostConfig(newHostConfig *models.EntityHostConfig, ds models.DataSource) (hostConfig *models.EntityHostConfig, err error) {
	// fmt.Println("EditHostConfig", newHostConfig)
	hostConfigCheckList, err := entityDao.NewHostDao().GetHostConfig()
	if err != nil {
		err = errors.New("unable to get host Configurations")
		hc.log.Error("unable to edit host configuration", "GetHostConfig", err)
		return
	}
	for _, conf := range hostConfigCheckList {
		if conf.Hostname == newHostConfig.Hostname && conf.Id != newHostConfig.Id && conf.Name == newHostConfig.Name {
			err = errors.New("hostname already exists")
			hc.log.Error("unable to edit host configuration", "", err)
			return
		}
	}

	newHostConfig.PollingInterval, err = getPollingInterval(newHostConfig.PollingIntervalString)
	if err != nil {
		return
	}

	if newHostConfig.Name == "host" {
		err1 := hc.applyNewConfiguration(newHostConfig)
		if err1 != nil {
			err = errors.New("unable to apply host configuration")
			hc.log.Error("unable to edit host configuration", "applyNewConfiguration", err)
			return
		}
		err = hc.validateHostconfig(newHostConfig, ds, false)
		if err != nil {
			err = errors.New("invalid host configurations")
			hc.log.Error("unable to edit host configuration", "validateHostconfig", err)
			return
		}

		if err = hc.applyHostCredentialValues(newHostConfig); err != nil {
			hc.log.Error("unable to edit host configuration", "applyHostCredentialValues", err)
			return
		}
	} else if newHostConfig.Name == "ncm-device" {
		err = hc.validateNcmConfig(newHostConfig, false)
		if err != nil {
			hc.log.Error("unable to edit host configuration", "validateNcmConfig", err)
			return
		}
		if newHostConfig.Credentials == "" {
			existingHost, err := entityDao.NewHostDao().GetHostConfigById(newHostConfig.Id)
			if err != nil {
				hc.log.Error("unable to update host configuration", "GetHostConfigById2", err)
				return nil, err
			}
			if existingHost.HostUsername != newHostConfig.HostUsername {
				existingHost.Credentials, _, err = entityDao.NewHostDao().GetHostCredById(existingHost.Id)
				if err != nil {
					hc.log.Error("unable to update host configuration", "GetHostCredByIdDAO2", err)
					return nil, err
				}
				err = hc.decodeNcmCredentials(existingHost)
				if err != nil {
					hc.log.Error("unable to update host configuration", "decodeNcmCredentials", err)
					return nil, err
				}
				newHostConfig.Credentials = existingHost.Credentials
				hc.encodeNcmCredentials(newHostConfig)
			} else {
				newHostConfig.Credentials, newHostConfig.NcmSecretPassword, err = entityDao.NewHostDao().GetHostCredById(newHostConfig.Id)
				if err != nil {
					hc.log.Error("unable to update host configuration", "GetHostCredByIdDAO", err)
					return nil, err
				}
			}
		} else {
			hc.encodeNcmCredentials(newHostConfig)
		}
		hc.applyDefaultsForNcmConfig(newHostConfig)
	} else {
		err = errors.New("invalid host configurations")
		hc.log.Error("unable to edit host configuration", "else", err)
		return
	}
	validateAndAssignPorts(newHostConfig)
	hostConfig, err = entityDao.NewHostDao().UpdateHostConfig(newHostConfig)
	if err != nil {
		hc.log.Error("unable to update host configuration", "UpdateHostConfigDAO", err)
		return
	}
	go func() {
		err1 := hc.saveAndRefreshBin()
		if err1 != nil {
			hc.log.Error("EditHostConfig: saveAndRefreshBin", "Unable to update or send bin file", err1)
		}
	}()

	return
}

func validateAndAssignPorts(hostConfig *models.EntityHostConfig) {
	if hostConfig.Accessport == "" {
		if hostConfig.Protocol == "ssh" {
			hostConfig.Accessport = "22"
		} else if hostConfig.Protocol == "wmi" {
			hostConfig.Accessport = "135"
		} else if hostConfig.Protocol == "winrm" {
			hostConfig.Accessport = "5986"
		} else if hostConfig.Protocol == "telnet" {
			hostConfig.Accessport = "23"
		}
	}
}

func (hc *hostConfImpl) applyNewConfiguration(newHostConfig *models.EntityHostConfig) (err error) {
	hostConfig, err := entityDao.NewHostDao().GetHostWithCredentialsById(newHostConfig.Id)
	if err != nil {
		return
	}
	if hostConfig.Name == "ncm-device" {
		if err = hc.encryptHostCredentials(newHostConfig); err != nil {
			err = errors.New("invalid host configurations")
			return
		}
		return
	}

	if strings.TrimSpace(newHostConfig.Credentials) == "" {
		newHostConfig.Credentials = hostConfig.Credentials
	} else {
		if err = hc.decriptHostCredentials(hostConfig); err != nil {
			return
		}
		var hostconftype hostConfigType
		cJsonByteArr := []byte(newHostConfig.Credentials)
		err1 := json.Unmarshal(cJsonByteArr, &hostconftype)
		if err1 != nil {
			hc.log.Error("invalid server configuration", "unable to parse json 2", err1)
		}

		var oldhostconftype hostConfigType
		cJsonByteArrOld := []byte(hostConfig.Credentials)
		err1 = json.Unmarshal(cJsonByteArrOld, &oldhostconftype)
		if err1 != nil {
			hc.log.Error("invalid server configuration", "unable to parse json 3", err1)
		}

		if oldhostconftype.Password != "" {
			if newHostConfig.HasKeyfile || hostconftype.Keyfile != "" {
				newHostConfig.HasKeyfile = true
				hostconftype.Password = ""
			} else {
				// hostconftype.Password = oldhostconftype.Password
				newHostConfig.HasKeyfile = false
				hostconftype.Keyfile = ""
			}
		} else if hostConfig.HasKeyfile {
			if newHostConfig.HasKeyfile || hostconftype.Keyfile != "" {
				if hostconftype.Keyfile == "" {
					if newHostConfig.FileName == hostConfig.FileName {
						hostconftype.Keyfile = oldhostconftype.Keyfile
					}
				}
				newHostConfig.HasKeyfile = true
				hostconftype.Password = ""
			} else {
				// if !newHostConfig.HasKeyfile {
				hostconftype.Keyfile = ""
				hostConfig.HasKeyfile = false
				// } else {
				// 	hostconftype.Keyfile = oldhostconftype.Keyfile
				// 	hostconftype.Password = ""
				// }
			}
		}

		// if strings.TrimSpace(hostconftype.Domain) == "" {
		// 	hostconftype.Domain = oldhostconftype.Domain
		// } else
		if hostconftype.Domain != oldhostconftype.Domain {
			newHostConfig.HostDomain = hostconftype.Domain
		}
		if strings.TrimSpace(hostconftype.Password) == "" {
			hostconftype.Password = oldhostconftype.Password
		}

		if strings.TrimSpace(hostconftype.Username) == "" {
			hostconftype.Username = oldhostconftype.Username
		} else if hostconftype.Username != oldhostconftype.Username {
			newHostConfig.HostUsername = hostconftype.Username
		}

		newcredentials, _ := json.Marshal(hostconftype)
		newHostConfig.Credentials = string(newcredentials)
		if err = hc.encryptHostCredentials(newHostConfig); err != nil {
			return
		}
	}

	if newHostConfig.AliasName == "" {
		hostConfig.AliasName = ""
	}
	// entityConfigs.MergeConfigurations(hostConfig, newHostConfig)
	return
}

func (hc *hostConfImpl) validateNcmConfig(hostConfig *models.EntityHostConfig, isNew bool) (err error) {
	if hostConfig.Protocol == "" {
		err = errors.New("invalid protocol")
		hc.log.Error(err.Error())
		return err
	}
	validProtocols := [2]string{"ssh", "telnet"}
	if !entityConfigs.ContainsString(validProtocols[:], hostConfig.Protocol) {
		err = errors.New("invalid protocol")
		hc.log.Error(err.Error())
		return err
	}
	if hostConfig.Accessport != "" {
		if _, err := strconv.Atoi(hostConfig.Accessport); err != nil {
			err = errors.New("invalid access_port." + err.Error())
			hc.log.Error(err.Error())
			return err
		}
	}
	if hostConfig.NcmPlatform == "" {
		err = errors.New("invalid platform")
		hc.log.Error(err.Error())
		return err
	}
	if hostConfig.HostUsername == "" {
		err = errors.New("invalid username")
		hc.log.Error(err.Error())
		return err
	}
	if isNew && hostConfig.Credentials == "" {
		err = errors.New("invalid credentials")
		hc.log.Error(err.Error())
		return err
	}
	// if hostConfig.NcmSecretPassword == "" {
	// 	err = errors.New("invalid credentials")
	// 	hc.log.Error(err.Error())
	// 	return err
	// }
	return
}

func (hc *hostConfImpl) applyDefaultsForNcmConfig(hostConfig *models.EntityHostConfig) {
	hostConfig.HostSensorName = ""
	hostConfig.PollingInterval = 0
	hostConfig.PollingIntervalString = ""
	hostConfig.HasKeyfile = false
	hostConfig.HostDomain = ""
	hostConfig.HostSensorName = ""
}

func (hc *hostConfImpl) encodeNcmCredentials(newHostConfig *models.EntityHostConfig) {
	stringToBeEncoded := newHostConfig.HostUsername + "," + newHostConfig.Credentials
	newHostConfig.Credentials = base64.StdEncoding.EncodeToString([]byte(stringToBeEncoded))
	newHostConfig.NcmSecretPassword = base64.StdEncoding.EncodeToString([]byte(newHostConfig.NcmSecretPassword))
}

func (hc *hostConfImpl) decodeNcmCredentials(newHostConfig *models.EntityHostConfig) (err error) {
	decodedVal, err := base64.StdEncoding.DecodeString(newHostConfig.Credentials)
	if err != nil {
		err = errors.New("invalid encoding")
		hc.log.Error(err.Error())
		return
	}
	decodedStr := strings.Split(string(decodedVal), ",")
	newHostConfig.HostUsername, newHostConfig.Credentials = decodedStr[0], decodedStr[1]
	return
}

func (hc *hostConfImpl) validateHostconfig(hostConfig *models.EntityHostConfig, ds models.DataSource, isNew bool) (err error) {

	//sensorName Validation
	sensorNames := entityConfigs.GetHostSensorNames(entityConfigs.GetSensorNames(ds))
	if hostConfig.HostSensorName == "" || !entityConfigs.ContainsString(sensorNames, hostConfig.HostSensorName) {
		// hc.log.Error("invalid sensor name", "invalid config name", "")
		if len(sensorNames) == 0 {
			err = errors.New("invalid sensor name: Unable to get sensor details from database")
		} else {
			err = errors.New("invalid sensor name")
		}
		hc.log.Error(err.Error())
		return err
	}

	// name, hostname validation
	// if hostConfig.Name != "host" || strings.TrimSpace(hostConfig.Hostname) == "" {
	// 	err = errors.New("invalid host configuration")
	// 	hc.log.Error(err.Error())
	// 	return err
	// 	// hc.log.Error("invalid server configuration", "invalid config name", "")
	// 	// return false
	// }

	// removing validation for polling interval as we use PollingIntervalString
	// polling interval limit 60 , %5
	// if hostConfig.PollingInterval > 60 || hostConfig.PollingInterval%5 != 0 {
	// 	err = errors.New("invalid PollingInterval(>60 and !=%5)")
	// 	hc.log.Error(err.Error())
	// 	return err
	// 	// hc.log.Error("invalid PollingInterval(>60 and !=%5)", "validateHostconfig", "")
	// 	// return false
	// }

	// protocol, port validation
	validProtocols := [3]string{"ssh", "winrm", "wmi"}
	if !entityConfigs.ContainsString(validProtocols[:], hostConfig.Protocol) {
		err = errors.New("invalid protocol")
		hc.log.Error(err.Error())
		return err
		// hc.log.Error("invalid server configuration", "invalid protocol", "")
		// return false
	} else if hostConfig.Accessport != "" {
		if _, err := strconv.Atoi(hostConfig.Accessport); err != nil {
			err = errors.New("invalid access_port." + err.Error())
			hc.log.Error(err.Error())
			return err
			// hc.log.Error("invalid server configuration", "invalid port", "")
			// return false
		}
	}
	if !isNew {
		if err := hc.decriptHostCredentials(hostConfig); err != nil {
			err = errors.New("error in host config decryption." + err.Error())
			hc.log.Error(err.Error())
			return err
			// hc.log.Error("error in host config decription", "validation 1", err)
			// return false
		}
	}

	// credential validation
	cJsonByteArr := []byte(hostConfig.Credentials)
	var hostconftype hostConfigType

	if hostConfig.Credentials != "" && json.Valid(cJsonByteArr) {
		err := json.Unmarshal(cJsonByteArr, &hostconftype)
		if err != nil {
			err = errors.New("error in parsing credentials." + err.Error())
			hc.log.Error(err.Error())
			return err
			// hc.log.Error("invalid server configuration", "unable to parse json 4", err)
			// return false
		}
		// if strings.TrimSpace(hostconftype.Domain) == "" ||
		if strings.TrimSpace(hostconftype.Username) == "" ||
			(strings.TrimSpace(hostconftype.Password) == "" && hostconftype.Keyfile == "") {
			err = errors.New("invalid credentials")
			hc.log.Error(err.Error())
			return err
			// return false
		}
		if hostConfig.HasKeyfile && hostconftype.Keyfile == "" {
			err = errors.New("invalid credentials: keyfile should not be empty." + err.Error())
			hc.log.Error(err.Error())
			return err
			// return false
		}
		if !isNew {
			if err = hc.encryptHostCredentials(hostConfig); err != nil {
				err = errors.New("error in host config encryption." + err.Error())
				hc.log.Error(err.Error())
				return err
				// hc.log.Error("error in host config encryption", "validation 1", err)
				// return false
			}
		}
		return nil
	} else {
		err = errors.New("invalid configuration: credential. invalid json format")
		hc.log.Error(err.Error())
		return err
		// hc.log.Error("invalid server configuration: credential", "invalid json format", "")
		// return false
	}
}

func (hc *hostConfImpl) applyHostCredentialValues(hostConfig *models.EntityHostConfig) (err error) {
	if err = hc.decriptHostCredentials(hostConfig); err != nil {
		hc.log.Error("error in host config decription", "merger 1", err)
		return
	}
	cJsonByteArr := []byte(hostConfig.Credentials)
	var hostconftype hostConfigType
	err = json.Unmarshal(cJsonByteArr, &hostconftype)
	if err != nil {
		hc.log.Error("invalid server configuration", "unable to parse json 5", err)
	}
	hostConfig.HostDomain = hostconftype.Domain
	hostConfig.HostUsername = hostconftype.Username
	if err = hc.encryptHostCredentials(hostConfig); err != nil {
		hc.log.Error("error in host config encryption", "merger 1", err)
		return
	}
	return
}

func (hc *hostConfImpl) encryptHostCredentials(newHostConfig *models.EntityHostConfig) (err error) {

	var hostconftype hostConfigType
	cJsonByteArr := []byte(newHostConfig.Credentials)
	err1 := json.Unmarshal(cJsonByteArr, &hostconftype)
	if err1 != nil {
		hc.log.Error("invalid server configuration", "unable to parse json 6", err1)
		return
	}
	var stringToBeEncrypted string

	if hostconftype.Keyfile != "" {
		if hostconftype.Domain == "" {
			stringToBeEncrypted = hostconftype.Username + "," + hostconftype.Keyfile + ",NA"
		} else {
			stringToBeEncrypted = hostconftype.Username + "," + hostconftype.Keyfile + "," + hostconftype.Domain
		}
		newHostConfig.HasKeyfile = true
	} else {
		if hostconftype.Domain == "" {
			stringToBeEncrypted = hostconftype.Username + "," + hostconftype.Password + ",NA"
		} else {
			stringToBeEncrypted = hostconftype.Username + "," + hostconftype.Password + "," + hostconftype.Domain
		}
		newHostConfig.HasKeyfile = false
	}

	uuid16 := uuid.Must(uuid.Parse(newHostConfig.Id))
	iv, _ := uuid16.MarshalBinary()

	encCred, err := entityConfigs.EncryptText(stringToBeEncrypted, iv)
	if err != nil {
		hc.log.Error("Error in Host config encryption 1", "unable encrypt data", err)
	}
	newHostConfig.Credentials = encCred
	return
}

func (hc *hostConfImpl) decriptHostCredentials(newHostConfig *models.EntityHostConfig) (err error) {
	decdCredCsv := ""
	var hostconftype hostConfigType

	// iv8 := []byte(newHostConfig.Id[:8])
	// iv16 := append(iv8, []byte(newHostConfig.Id[len(newHostConfig.Id)-8:])...)
	uuid16 := uuid.Must(uuid.Parse(newHostConfig.Id))
	iv, _ := uuid16.MarshalBinary()

	// decdCredCsv, err = Decrypt(newHostConfig.Credentials, thdataSecret32Byte, iv16)
	decdCredCsv, err = entityConfigs.DecryptText(newHostConfig.Credentials, iv)
	if err != nil {
		hc.log.Error("Error in Host config Decription 1", "unable encrypt data", err)
		return
	}

	// if setting.EncEnvVar == "" {
	// 	defaultSecret := newHostConfig.Id[:32]
	// 	decdCredCsv, err = Decrypt(newHostConfig.Credentials, defaultSecret, iv2)
	// 	if err != nil {
	// 		hc.log.Error("Error in Host config Decription 1", "unable encrypt data", err)
	// 		return
	// 	}
	// } else {
	// 	decdCredCsv, err = Decrypt(newHostConfig.Credentials, setting.EncEnvVar, iv2)
	// 	if err != nil {
	// 		hc.log.Error("Error in Host config Decription 2", "unable encrypt data", err)
	// 		return
	// 	}
	// }

	if decdCredCsv != "" {
		decdCredArr := strings.Split(decdCredCsv, ",")
		if len(decdCredArr) == 3 {
			hostconftype.Username = decdCredArr[0]
			if newHostConfig.HasKeyfile {
				hostconftype.Keyfile = decdCredArr[1]
			} else {
				hostconftype.Password = decdCredArr[1]
			}
			hostconftype.Domain = decdCredArr[2]
			if hostconftype.Domain == "NA" {
				hostconftype.Domain = ""
			}
			decodedCred, err := json.Marshal(hostconftype)
			if err != nil {
				return err
			}
			newHostConfig.Credentials = string(decodedCred)
		} else {
			err = errors.New("unable to decript credentials 1")
		}
	} else {
		err = errors.New("unable to decript credentials 2")
	}

	return
}

// func (hc *hostConfImpl) changePollingInterval(polInt int) (newPolInt string) {
// 	switch {
// 	case polInt == 0:
// 		return "0s"
// 	case polInt <= 60:
// 		// fmt.Println(polInt, fmt.Sprintf("%ds", polInt))
// 		return fmt.Sprintf("%ds", polInt)
// 	case polInt > 60:
// 		return fmt.Sprint(polInt / 60)
// 	}
// 	return ""
// }

func (hc *hostConfImpl) saveAndRefreshBin() (err error) {
	go func() {
		err = hc.saveAndRefreshBinHost()
		if err != nil {
			hc.log.Error("host", "error", err.Error())
		}
	}()
	go func() {
		err = hc.saveAndRefreshBinNcm()
		if err != nil {
			hc.log.Error("ncm", "error", err.Error())
		}
	}()
	return
}

func (hc *hostConfImpl) saveAndRefreshBinHost() (err error) {
	hostConfigList, err := entityDao.NewHostDao().GetHostForBin()
	if err != nil {
		return
	}

	type hostConfig struct {
		Version               string
		Name                  string
		Protocol              string
		Hostname              string
		Accessport            string
		Credentials           string
		Id                    string
		SensorId              string
		PollingInterval       float64
		HasKeyfile            *bool
		AliasName             string
		Description           string
		PollingIntervalString string
	}

	var hostConfSlice []*hostConfig
	for _, config := range hostConfigList {

		hostConf := hostConfig{
			Version:     config.Version,
			Name:        config.Name,
			Protocol:    config.Protocol,
			Hostname:    config.Hostname,
			Accessport:  config.Accessport,
			Credentials: config.Credentials,
			Id:          config.Id,
			SensorId:    config.HostSensorName,
			// PollingInterval:       config.PollingInterval,
			HasKeyfile:            &config.HasKeyfile,
			AliasName:             config.AliasName,
			Description:           config.Description,
			PollingIntervalString: config.PollingIntervalString,
		}
		hostConf.PollingInterval, err = getPollingIntervalFloat64(config.PollingIntervalString)
		// fmt.Println(hostConf.PollingInterval)
		if err != nil {
			fmt.Println(err)
			return err
		}
		hostConfSlice = append(hostConfSlice, &hostConf)
	}

	for _, config := range hostConfSlice {
		vals := strings.Split(config.SensorId, "-")
		config.SensorId = vals[len(vals)-1]
		config.Description = strings.ReplaceAll(config.Description, "\n", "")
	}

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_host_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writting headers
	v := reflect.ValueOf(hostConfig{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	// writting headers
	// val := reflect.Indirect(reflect.ValueOf(hostConfSlice[0]))
	// for i := 0; i < val.Type().NumField(); i++ {
	// 	headers = append(headers, val.Type().Field(i).Name)
	// }

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(hostConfSlice) <= 0 {
		writer.Flush()
		err = hc.hostBinRefresh(fName, setting.PlatformUrl)
		return
	}

	// Version Name Protocol Hostname Accessport Credentials Id SensorId PollingInterval HasKeyfile AliasName Description
	for _, host := range hostConfSlice {
		host.Credentials = hex.EncodeToString(entityConfigs.Decode(host.Credentials))
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Float64 {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(float64)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = hc.hostBinRefresh(fName, setting.PlatformUrl)
	return
}

func (hc *hostConfImpl) saveAndRefreshBinNcm() (err error) {
	// fmt.Println("saveAndRefreshBinNcm")
	hostConfigList, err := entityDao.NewHostDao().GetNcmForBin()
	if err != nil {
		return
	}

	// fmt.Println("hostConfigList", hostConfigList)
	for _, config := range hostConfigList {
		b := false
		config.Description = strings.ReplaceAll(config.Description, "\n", "")
		config.SensorId = "0"
		config.Id = ""
		config.PollingInterval = 0
		config.HasKeyfile = &b
	}

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_ncm_devcfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writting headers
	v := reflect.ValueOf(entityDao.NcmConfigBin{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	// writting headers
	// val := reflect.Indirect(reflect.ValueOf(hostConfSlice[0]))
	// for i := 0; i < val.Type().NumField(); i++ {
	// 	headers = append(headers, val.Type().Field(i).Name)
	// }

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(hostConfigList) <= 0 {
		writer.Flush()
		// err = hc.hostBinRefresh(fName, setting.PlatformUrl)
		return
	}

	// Version Name Protocol Hostname Accessport Credentials Id SensorId PollingInterval HasKeyfile AliasName Description Secert Platform
	for _, host := range hostConfigList {
		// host.Credentials = hex.EncodeToString(entityConfigs.Decode(host.Credentials))
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Float64 {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(float64)))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	// err = hc.hostBinRefresh(fName, setting.PlatformUrl)
	return
}

func (hc *hostConfImpl) hostBinRefresh(fName string, url string) (err error) {
	file, err := os.Open(fName)
	if err != nil {
		return
	}
	defer file.Close()

	// res, err := http.Post(url+"/face/hostconf-refresh", "binary/octet-stream", file)
	res, err := http.Post(url+"/face/refresh/host", "application/octet-stream", file)
	if err != nil {
		return
	}

	message, _ := io.ReadAll(res.Body)
	hc.log.Info("face refresh response: ", "", string(message))

	defer res.Body.Close()
	return
}
