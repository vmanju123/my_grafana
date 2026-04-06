package entityConfigs

import (
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/registry"
	"github.com/grafana/grafana/pkg/services/sqlstore"
	"github.com/grafana/grafana/pkg/setting"
	"xorm.io/xorm"
)

var Ecs EntityConfigService

type EntityConfigService struct {
	Log    log.Logger
	Cfg    *setting.Cfg `inject:""`
	Engine *xorm.Engine
}

var postgresFlag bool

func setDatabaseVar() {
	if setting.DbType == "postgres" {
		postgresFlag = true
	}
}

func init() {
	registry.RegisterService(&EntityConfigService{})
}

func (ecs *EntityConfigService) Init() error {
	ecs.Log = log.New("entity_configuration_service")
	defer func() {
		if rec := recover(); rec != nil {
			ecs.Log.Error("unable to initiate entity_config_service", "recover()", rec)
			ecs.Log.Error("Backtrace", "recover()", string(debug.Stack()))
		}
	}()
	ecs.Engine = sqlstore.GetEngine()
	setDatabaseVar()
	ecs.createServerConfTablesIfNotExists()
	Ecs.Cfg = ecs.Cfg
	Ecs.Engine = ecs.Engine

	go func() {
		err := ecs.saveAndRefreshHostBin()
		if err != nil {
			ecs.Log.Error("unable to update config", "saveAndRefreshHostBin", err)
		}
	}()

	go func() {
		err := ecs.saveAndRefreshBinNcm()
		if err != nil {
			ecs.Log.Error("unable to update config", "saveAndRefreshBinNcm", err)
		}
	}()

	go func() {
		err := ecs.saveAndRefreshSNMPBin()
		if err != nil {
			ecs.Log.Error("unable to update config", "saveAndRefreshSNMPBin", err)
		}
	}()

	go func() {
		err := ecs.saveAndRefreshDiscoveryBin()
		if err != nil {
			ecs.Log.Error("unable to update config", "saveAndRefreshDiscoveryBin", err)
		}
	}()

	go func() {
		err := ecs.saveAndRefreshURLBin()
		if err != nil {
			ecs.Log.Error("unable to update config", "saveAndRefreshURLBin", err)
		}
	}()
	ecs.ApplySmtpSettings()

	return nil
}

func getPollingIntervalFloat64(pis string) (float64, error) {
	if pis == "" {
		return 0, nil
	}
	chars := strings.Split(pis, "")
	if chars[len(chars)-1] == "s" {
		// val, err := strconv.Atoi(strings.Join(chars[:len(chars)-1], ""))
		// if err != nil {
		//     return 0, err
		// }
		// dur := time.Duration(val) * time.Second
		// // return float64(val) / 60, nil
		// return dur.Minutes(), nil
		return 0, nil
	} else {
		val, err := strconv.Atoi(pis)
		if err != nil {
			return 0, nil
		}
		return float64(val), nil
	}
}

func (ecs *EntityConfigService) saveAndRefreshHostBin() (err error) {
	hostConfigList, err := ecs.getHostForBin()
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
		PollingInterval       int
		HasKeyfile            *bool
		AliasName             string
		Description           string
		PollingIntervalString string
	}

	var hostConfSlice []*hostConfig
	var err1 error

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
			// PollingInterval: changePollingInterval(config.PollingInterval),
			// PollingInterval:       config.PollingInterval,
			HasKeyfile:            &config.HasKeyfile,
			AliasName:             config.AliasName,
			Description:           config.Description,
			PollingIntervalString: config.PollingIntervalString,
		}
		// hostConf.PollingInterval, err = getPollingIntervalFloat64(config.PollingIntervalString)
		// fmt.Println(hostConf.PollingInterval)
		hostConf.PollingInterval, err1 = GetPollingInterval(hostConf.PollingIntervalString)
		if err1 != nil {
			fmt.Println(err1)
			err1 = nil
		}
		hostConfSlice = append(hostConfSlice, &hostConf)
	}

	for _, config := range hostConfSlice {
		vals := strings.Split(config.SensorId, "-")
		config.SensorId = vals[len(vals)-1]
	}

	fName := ecs.Cfg.DataPath + "/" + "thdata_host_cfg.bin"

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
	//     headers = append(headers, val.Type().Field(i).Name)
	// }

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(hostConfSlice) <= 0 {
		writer.Flush()
		err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "host")
		return
	}

	// Version Name Protocol Hostname Accessport Credentials Id SensorId PollingInterval
	for _, host := range hostConfSlice {
		host.Credentials = hex.EncodeToString(Decode(host.Credentials))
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
	err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "host")
	return
}

func (ecs *EntityConfigService) saveAndRefreshBinNcm() (err error) {
	// fmt.Println("saveAndRefreshBinNcm")
	hostConfigList, err := ecs.GetNcmForBin()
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

	fName := ecs.Cfg.DataPath + "/" + "thdata_ncm_devcfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writting headers
	v := reflect.ValueOf(ncmConfigBin{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	// writting headers
	// val := reflect.Indirect(reflect.ValueOf(hostConfSlice[0]))
	// for i := 0; i < val.Type().NumField(); i++ {
	//     headers = append(headers, val.Type().Field(i).Name)
	// }

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(hostConfigList) <= 0 {
		writer.Flush()
		// err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "host")
		return
	}

	// Version Name Protocol Hostname Accessport Credentials Id SensorId PollingInterval
	for _, host := range hostConfigList {
		// host.Credentials = hex.EncodeToString(entityConfigs.Decode(host.Credentials))
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	// err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "host")
	return
}

func (ecs *EntityConfigService) saveAndRefreshSNMPBin() (err error) {
	snmpConfigList, err := ecs.getSnmpConfig()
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
	var err1 error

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
		snmpConf.PollingInterval, err1 = GetPollingInterval(config.PollingIntervalString)
		if err1 != nil {
			fmt.Println(err1)
			err1 = nil
		}
		snmpConfSlice = append(snmpConfSlice, &snmpConf)
	}

	// for _, config := range snmpConfigList {
	//     vals := strings.Split(config.SensorName, "-")
	//     config.SensorName = strings.Join(vals[:len(vals)-1], "-")
	// }

	fName := ecs.Cfg.DataPath + "/" + "thdata_snmp_cfg.bin"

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
		err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "snmp")
		return
	}

	for _, snmp := range snmpConfSlice {
		snmp.Credentials = hex.EncodeToString(Decode(snmp.Credentials))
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
			// row[i] = strings.Map(func(r rune) rune {
			// 	if unicode.IsControl(r) {
			// 		return -1 // drop control/escape chars
			// 	}
			// 	return r
			// }, row[i])
			// \n, \t, \r, \b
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
	err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "snmp")
	return
}

func (ecs *EntityConfigService) saveAndRefreshDiscoveryBin() (err error) {
	disConfList, err := ecs.getAllDiscoveryConfigs()
	if err != nil {
		return
	}
	var err1 error
	for _, config := range disConfList {
		vals := strings.Split(config.SensorName, "-")
		config.SensorName = vals[len(vals)-1]

		config.PollingInterval, err1 = GetPollingInterval(config.PollingIntervalString)
		if err1 != nil {
			fmt.Println(err1)
			err1 = nil
		}
	}

	fName := ecs.Cfg.DataPath + "/" + "thdata_discovery_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writing headers
	v := reflect.ValueOf(models.EntityDiscoveryConfig{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(disConfList) <= 0 {
		writer.Flush()
		err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "discovery")
		return
	}
	// writing columns
	for _, host := range disConfList {
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				// if val.Field(i).Addr().Elem().Type().Elem().Kind() == reflect.Bool {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
				// }
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "discovery")
	return
}

func (ecs *EntityConfigService) saveAndRefreshURLBin() (err error) {
	urlConfList, err := ecs.getAllUrlConfigsWithCred()
	if err != nil {
		return
	}
	var err1 error
	for _, config := range urlConfList {
		vals := strings.Split(config.SensorName, "-")
		config.SensorName = vals[len(vals)-1]
		config.RequestBody = strings.ReplaceAll(config.RequestBody, "\n", "")
		config.Frequency, err1 = GetPollingInterval(config.FrequencyString)
		if err1 != nil {
			fmt.Println(err1)
			err1 = nil
		}
	}

	fName := ecs.Cfg.DataPath + "/" + "thdata_url_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writing headers
	v := reflect.ValueOf(models.EntityUrlConfig{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(urlConfList) <= 0 {
		writer.Flush()
		err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "url")
		return
	}
	// writing columns
	for _, host := range urlConfList {
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = ecs.faceBinRefresh(fName, setting.PlatformUrl, "url")
	return
}

func (ecs *EntityConfigService) faceBinRefresh(fName, url, config string) (err error) {
	file, err := os.Open(fName)
	if err != nil {
		return
	}
	defer file.Close()

	// res, err := http.Post(url+"/face/hostconf-refresh", "binary/octet-stream", file)
	res, err := http.Post(url+"/face/refresh/"+config, "application/octet-stream", file)
	if err != nil {
		return
	}

	message, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return
	}
	ecs.Log.Info("face refresh response: ", "", string(message))

	defer res.Body.Close()
	return
}

type hostConfigBin struct {
	Version               string  `json:"version"`
	Name                  string  `json:"name"`
	Protocol              string  `json:"protocol"`
	Hostname              string  `json:"hostname"`
	Accessport            string  `json:"accessport"`
	Credentials           string  `json:"credentials"`
	Id                    string  `json:"id"`
	HostSensorName        string  `json:"host_sensor_name"`
	PollingInterval       float64 `json:"polling_interval"`
	HasKeyfile            bool    `json:"has_keyfile"`
	FileName              string  `json:"file_name"`
	AliasName             string  `json:"alias_name"`
	Description           string  `json:"description"`
	PollingIntervalString string  `json:"polling_interval_string"`
}
type ncmConfigBin struct {
	Version         string `json:"version"`
	Name            string `json:"name"`
	Protocol        string `json:"protocol"`
	Hostname        string `json:"hostname"`
	Accessport      string `json:"accessport"`
	Credentials     string `json:"credentials"`
	Id              string `json:"id"`
	SensorId        string `json:"host_sensor_name"`
	PollingInterval int    `json:"polling_interval"`
	HasKeyfile      *bool  `json:"has_keyfile"`
	AliasName       string `json:"alias_name"`
	Description     string `json:"description"`
	Secert          string `json:"ncm_secret_password`
	Platform        string `json:"ncm_platform`
}

type SnmpConfDao struct {
	Id                     string
	Version                string
	Hostname               string
	AliasName              string
	Description            string
	Accessport             string
	TrapPort               int
	Credentials            string
	SensorName             string
	SensorId               int
	Community              string
	PollingInterval        int
	Profile                string
	UserName               string
	Context                string
	AuthenticationProtocol string
	AuthenticationPassword string
	EncryptionProtocol     string
	EncryptionPassword     string
	Timeout                int
	Retries                int
	PollingIntervalString  string
}

func (ecs *EntityConfigService) getHostForBin() (hostconf []*hostConfigBin, err error) {
	err = ecs.Engine.SQL(`SELECT    id,
                                    version,
                                    name,
                                    protocol,
                                    hostname,
                                    accessport,
                                    credentials,
                                    host_sensor_name,
                                    polling_interval,
                                    has_keyfile,
                                    file_name,
                                    alias_name,
                                    description,
                                    polling_interval_string
                            FROM    entity_host_config
                           WHERE    name = 'host';`).Find(&hostconf)
	if err != nil {
		ecs.Log.Error("unable to get server configurations from table", "getHostForBin", err)
	}
	return
}

func (ecs *EntityConfigService) GetNcmForBin() (hostconf []*ncmConfigBin, err error) {
	err = ecs.Engine.SQL(`SELECT    id,
                                    version,
                                    name,
                                    protocol,
                                    hostname,
                                    accessport,
                                    credentials,
                                    host_sensor_name,
                                    polling_interval,
                                    has_keyfile,
                                    alias_name,
                                    description,
                                    ncm_secret_password AS Secert,
                                    ncm_platform AS Platform
                            FROM    entity_host_config
                           WHERE    name = 'ncm-device';`).Find(&hostconf)

	if err != nil {
		ecs.Log.Error("unable to get server configurations from table", "GetNcmForBin", err)
	}
	return
}

func (ecs *EntityConfigService) getSnmpConfig() (snmpCnfs []*SnmpConfDao, err error) {
	err = ecs.Engine.SQL(`SELECT     id,
                                    version,
                                    hostname,
                                    alias_name,
                                    accessport,
                                    trap_port,
                                    credentials,
                                    sensor_name,
                                    sensor_id,
                                    community,
                                    timeout,
                                    retries,
                                    polling_interval,
                                    profile,
                                    description,
                                    polling_interval_string
                            FROM    entity_snmp_config`).Find(&snmpCnfs)
	if err != nil {
		ecs.Log.Error("unable to get snmp configurations from table", "getSnmpConfig", err)
		return
	}
	return
}

func (ecs *EntityConfigService) getAllDiscoveryConfigs() (disConfList []*models.EntityDiscoveryConfig, err error) {
	err = ecs.Engine.SQL(`SELECT id,
                                sensor_name,
                                subnets,
                                discovery_type,
                                protocol,
                                top_ports,
                                dns_resolve,
                                dns_serverip,
                                host_timeout_value,
                                instrumentation,
                                host_username,
                                host_password,
                                ssh_username,
                                ssh_password,
                                wmi_username,
                                wmi_password,
                                snmp_community,
                                snmp_user_name,
                                snmp_context,
                                snmp_authentication_protocol,
                                snmp_authentication_password,
                                snmp_encryption_protocol,
                                snmp_encryption_password,
                                snmp_version,
                                polling_interval,
                                polling_interval_string,
                                schedule          
                        FROM    entity_discovery_v1;`).Find(&disConfList)
	if err != nil {
		ecs.Log.Error("unable to get discovery configurations from table", "getAllDiscoveryConfigs", err)
	}
	return
}

func (ecs *EntityConfigService) getAllUrlConfigsWithCred() (urlConfList []*models.EntityUrlConfig, err error) {
	err = ecs.Engine.SQL(`SELECT * FROM entity_url_config;`).Find(&urlConfList)
	if err != nil {
		ecs.Log.Error("unable to get misc configurations from table", "getAllUrlConfigsWithCred", err)
	}
	return
}

func (ecs *EntityConfigService) ApplySmtpSettings() (err error) {
	if ecs.Engine != nil {
		// var gcSlice []bool
		// err = ecs.Engine.SQL("SELECT status FROM gmail_config LIMIT 1").Find(&gcSlice)
		// if err != nil {
		//     ecs.Log.Error("unable to get gmail_config status from table", "GetGmailConfigStatus", err)
		// }
		// if len(gcSlice) == 0 || (len(gcSlice) == 1 && !gcSlice[0]) {
		var smtpCnonftemp []map[string]interface{}
		err = ecs.Engine.SQL(`SELECT  id,
                                      hostname,
                                      credentials,
                                        alias_name    AS  cert_file,
                                        description   AS  key_file,
                                        has_keyfile   AS  skip_verify,
                                        ncm_platform  AS  ehlo_identity,
                                        ncm_secret_password AS start_tls_policy,
                                      file_name     AS  username
                              FROM    entity_host_config
                              WHERE   name = 'smtp';`).Find(&smtpCnonftemp)
		if err != nil {
			ecs.Log.Error("unable to get SMTP configurations from table", "ApplySmtpSettings", err)
			return
		}
		if len(smtpCnonftemp) > 0 {
			smtpConf := smtpCnonftemp[0]
			decCred, err1 := decryptSmtpCredentials(smtpConf["id"].(string), smtpConf["credentials"].(string))
			if err1 != nil {
				ecs.Log.Error("unable to parse SMTP configurations: decryptSmtpCredentials", "ApplySmtpSettings", err)
				return err1
			}
			smtpConf["credentials"] = decCred
			credentials := make(map[string]interface{})
			err = json.Unmarshal([]byte(decCred), &credentials)
			if err != nil {
				ecs.Log.Error("unable to parse SMTP configurations", "ApplySmtpSettings", err)
			}
			smtpConf["email"] = credentials["email"].(string)
			smtpConf["password"] = credentials["password"].(string)
			// smtpConf["from_name"] = "Thoughtdata Enterprise360"
			if _, ok := credentials["from_name"]; ok {
				smtpConf["from_name"] = credentials["from_name"].(string)
			} else {
				smtpConf["from_name"] = credentials["email"].(string)
			}
			if getProvider(smtpConf["hostname"].(string)) != "Others" {
				if smtpConf["username"] == nil || smtpConf["username"] == "" {
					smtpConf["username"] = smtpConf["email"].(string)
				}
			}
			smtpConf["status"] = credentials["status"].(bool)
			ecs.Cfg.ApplySmtpSettings(smtpConf)
		}
	}
	return
}

func getProvider(host string) string {
	if host == "smtp.gmail.com:587" {
		return "Gmail"
	} else if host == "smtp-mail.outlook.com:587" {
		return "Outlook"
	} else if host == "smtp.mail.yahoo.com:587" {
		return "Yahoo Mail"
	} else {
		return "Others"
	}
}

func decryptSmtpCredentials(id, smtpConfCred string) (decCred string, err error) {
	uuid16 := uuid.Must(uuid.Parse(id))
	iv, _ := uuid16.MarshalBinary()
	decCred, err = DecryptText(smtpConfCred, iv)
	if err != nil {
		return
	}
	return
}

func (ecs *EntityConfigService) createServerConfTablesIfNotExists() {
	ecs.createHostConfigTable()
	ecs.createSnmpConfigTable()
	ecs.createDiscoveryServiceTable()
	// ecs.createGmailConfigTable() //for gmailAPI
	ecs.createURLConfigTable()
	ecs.createConfigBlacklist()
	ecs.createCSVFileTable()
	// ecs.createNCMTable()
}

// func (sc *EntityConfigService) createNCMTable() {
//     var tableName []string
//     // a, err := sc.Engine.Exec("DROP TABLE IF EXISTS entity_ncm")
//     // fmt.Println(1, a, err)
//     var err1 error
//     if postgresFlag {
//         err1 = sc.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_ncm'").Find(&tableName)
//     } else {
//         err1 = sc.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_ncm'").Find(&tableName)
//     }
//     if err1 != nil {
//         sc.Log.Error("error in finding table entity_ncm", "", err1)
//     }

//     if tableName == nil {
//         _, err := sc.Engine.Exec(`CREATE TABLE entity_ncm
//                 (
//                     id                     TEXT      PRIMARY KEY,
//                     device_ip              TEXT      NULL,
//                     device_username        TEXT      NULL,
//                     device_password        TEXT      NULL,
//                     device_secret_password TEXT      NULL,
//                     device_protocol        TEXT      NULL,
//                     device_group           TEXT      NULL,
//                     device_port            INTEGER   NULL,
//                     platform               TEXT      NULL
//                 );
//             `)
//         if err != nil {
//             sc.Log.Error("unable to create entity_url_config table", "", err)
//             return
//         }
//     } else {
//         // addContentTypeForUrlConfig(sc.Engine, sc.Log)
//     }
// }

func (sc *EntityConfigService) createURLConfigTable() {
	var tableName []string
	// a, err := sc.Engine.Exec("DROP TABLE IF EXISTS entity_url_config")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = sc.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_url_config'").Find(&tableName)
	} else {
		err1 = sc.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_url_config'").Find(&tableName)
	}
	if err1 != nil {
		sc.Log.Error("error in finding table entity_url_config", "", err1)
	}

	if tableName == nil {
		_, err := sc.Engine.Exec(`CREATE TABLE entity_url_config
                (
                    id                   TEXT     PRIMARY KEY,
                    sensor_name          TEXT     NOT NULL,
                    profile              TEXT     NOT NULL,
                    url                  TEXT     NOT NULL,
                    is_tls_verified      BOOLEAN  NULL,
                    frequency            INTEGER  NULL,
                    username             TEXT     NULL,
                    password             TEXT     NULL,
                    web_whitelist_status TEXT     NULL,
                    service_name         TEXT      NULL,
                    http_method          TEXT      NULL,
                    request_body         TEXT      NULL,
                    content_type         TEXT      NULL,
                    frequency_string     TEXT      NULL,
					connection_timeout   INTEGER   NULL
                );
            `)
		if err != nil {
			sc.Log.Error("unable to create entity_url_config table", "", err)
			return
		}
	} else {
		addCredetialsForUrlConfig(sc.Engine, sc.Log)
		addWhitelistStatusCodeForUrlConfig(sc.Engine, sc.Log)
		addServiceNameForUrlConfig(sc.Engine, sc.Log)
		addTypeAndBodyForUrlConfig(sc.Engine, sc.Log)
		addContentTypeForUrlConfig(sc.Engine, sc.Log)
		addFrequencyStringForUrlConfig(sc.Engine, sc.Log)
		addTimeoutForUrlConfig(sc.Engine, sc.Log)
	}
}

func (sc *EntityConfigService) createHostConfigTable() {
	var tableName []string
	// a, err := sc.Engine.Exec("DROP TABLE IF EXISTS entity_host_config")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = sc.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_host_config';").Find(&tableName)
	} else {
		err1 = sc.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_host_config'").Find(&tableName)
	}
	if err1 != nil {
		sc.Log.Error("error in finding table entity_host_config", "", err1)
	}

	if tableName == nil {
		_, err := sc.Engine.Exec(`CREATE TABLE entity_host_config
        (
                id                      TEXT     PRIMARY KEY,
                name                    TEXT     NOT NULL,
                protocol                TEXT     NOT NULL,
                hostname                TEXT     NOT NULL,
                accessport              TEXT     NOT NULL,
                credentials             TEXT     NOT NULL,
                host_username           TEXT     NOT NULL,
                host_domain             TEXT     NOT NULL,
                host_sensor_name        TEXT     NOT NULL,
                date_created            TEXT     NOT NULL,
                date_modified           TEXT     NOT NULL,
                version                 INTEGER  NOT NULL,
                polling_interval        INTEGER  NOT NULL,
                polling_interval_string TEXT     NULL,
                has_keyfile             BOOLEAN  NULL,
                file_name               TEXT     NULL,
                alias_name              TEXT     NULL,
                description             TEXT     NULL,
                file_id                 INTEGER  NULL,
                ncm_secret_password     TEXT     NULL,
                ncm_platform            TEXT     NULL
        );
        `)
		if err != nil {
			sc.Log.Error("unable to create entity_host_config table", "", err)
			return
		}
		// }

	} else {
		addPollingIntervalForHostTable(sc.Engine, sc.Log)
		addPollingIntervalStringForHostTable(sc.Engine, sc.Log)
		addHasKeyFileForHostTable(sc.Engine, sc.Log)
		addCSVFileIDColumnForHost(sc.Engine, sc.Log)
		addDescForHost(sc.Engine, sc.Log)
		addNCMForHost(sc.Engine, sc.Log)
	}
}

func (sc *EntityConfigService) createConfigBlacklist() {
	var tableName []string
	// a, err := sc.Engine.Exec("DROP TABLE IF EXISTS entity_blacklist")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = sc.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_blacklist'").Find(&tableName)
	} else {
		err1 = sc.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_blacklist'").Find(&tableName)
	}
	if err1 != nil {
		sc.Log.Error("error in finding table entity_blacklist", "", err1)
	}

	if tableName == nil {
		if postgresFlag {
			_, err := sc.Engine.Exec(`CREATE TABLE IF NOT EXISTS entity_blacklist
                (
                    id               SERIAL   PRIMARY KEY,
                    status           TEXT     NOT NULL,
                    entity           TEXT     NOT NULL,
                    csv_filename     TEXT     NOT NULL,
                    csv_file_id      INTEGER  NOT NULL,
                    line_no          INTEGER  NOT NULL,
                    hostname         TEXT     NOT NULL,
                    domain           TEXT         NULL,
                    sensor_name      TEXT     NOT NULL,
                    date_uploaded    TEXT     NOT NULL,
                    version          TEXT     NOT NULL,
                    description      TEXT         NULL
                );
            `)
			if err != nil {
				sc.Log.Error("unable to create entity_blacklist table", "", err)
				return
			}
		} else {
			_, err := sc.Engine.Exec(`CREATE TABLE entity_blacklist
                (
                        id               INTEGER  PRIMARY KEY AUTOINCREMENT,
                        status           TEXT     NOT NULL,
                        entity           TEXT     NOT NULL,
                        csv_filename     TEXT     NOT NULL,
                        csv_file_id      INTEGER  NOT NULL,
                        line_no          INTEGER  NOT NULL,
                        hostname         TEXT     NOT NULL,
                        domain           TEXT         NULL,
                        sensor_name      TEXT     NOT NULL,
                        date_uploaded    TEXT     NOT NULL,
                        version          TEXT     NOT NULL,
                        description      TEXT         NULL
                );
            `)
			if err != nil {
				sc.Log.Error("unable to create entity_blacklist table", "", err)
				return
			}
		}
	} else {
		addDescForEntityBlacklist(sc.Engine, sc.Log)
		// addHasKeyFileForHostTable(sc.Engine, sc.Log)
	}
}

func (sc *EntityConfigService) createCSVFileTable() {
	var tableName []string
	// a, err := sc.Engine.Exec("DROP TABLE IF EXISTS entity_file_details")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = sc.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_file_details';").Find(&tableName)
	} else {
		err1 = sc.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_file_details'").Find(&tableName)
	}
	if err1 != nil {
		sc.Log.Error("error in finding table entity_file_details", "", err1)
	}

	if tableName == nil {
		if postgresFlag {
			_, err := sc.Engine.Exec(`CREATE TABLE IF NOT EXISTS entity_file_details
                (
                    id               SERIAL   PRIMARY KEY,
                    filename         TEXT     NOT NULL,
                    filetype         TEXT     NOT NULL,
                    entity           TEXT     NOT NULL,
                    count            INTEGER  NULL,
                    success          INTEGER  NULL,
                    invalid          INTEGER  NULL,
                    date_uploaded    TEXT     NOT NULL
                );
            `)
			if err != nil {
				sc.Log.Error("unable to create entity_file_details table", "", err)
				return
			}
		} else {
			_, err := sc.Engine.Exec(`CREATE TABLE entity_file_details
        (
                id               INTEGER  PRIMARY KEY AUTOINCREMENT,
                filename         TEXT     NOT NULL,
                filetype         TEXT     NOT NULL,
                entity           TEXT     NOT NULL,
                count            INTEGER  NULL,
                success          INTEGER  NULL,
                invalid          INTEGER  NULL,
                date_uploaded    TEXT     NOT NULL
        );
`)
			if err != nil {
				sc.Log.Error("unable to create entity_file_details table", "", err)
				return
			}
		}
	} else {
		// addHasKeyFileForHostTable(sc.Engine, sc.Log)
	}
}

func (ecs *EntityConfigService) createSnmpConfigTable() {
	var tableName []string
	// a, err := ecs.Engine.Exec("DROP TABLE IF EXISTS entity_snmp_config")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = ecs.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_snmp_config'").Find(&tableName)
	} else {
		err1 = ecs.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_snmp_config'").Find(&tableName)
	}
	if err1 != nil {
		ecs.Log.Error("error in finding table entity_snmp_config", "", err1)
	}

	if tableName == nil {
		_, err := ecs.Engine.Exec(`CREATE TABLE entity_snmp_config
                                    (
                                        id                TEXT     PRIMARY KEY,
                                        version           TEXT     NOT NULL,
                                        hostname          TEXT     NOT NULL,
                                        alias_name        TEXT     NULL,
                                        accessport        TEXT     NOT NULL,
                                        trap_port         INTEGER  NOT NULL,
                                        credentials       TEXT     NOT NULL,
                                        sensor_name       TEXT     NOT NULL,
                                        sensor_id         INTEGER  NOT NULL,
                                        community         TEXT     NULL,
                                        timeout           INTEGER  NULL,
                                        retries           INTEGER  NULL,
                                        date_created      TEXT     NOT NULL,
                                        date_modified     TEXT     NOT NULL,
                                        polling_interval  INTEGER  NOT NULL,
                                        profile           TEXT     NULL,
                                        description       TEXT     NULL,
                                        polling_interval_string TEXT NULL
                                    );
        `)
		if err != nil {
			ecs.Log.Error("unable to create entity_snmp_config table", "", err)
			return
		}
	} else {
		addProfileForSNMPTable(ecs.Engine, ecs.Log)
		addCoulumnsIfNotExists(ecs.Engine, ecs.Log)
		addPollingIntervalForSNMPTable(ecs.Engine, ecs.Log)
		addPollingIntervalStringForSNMPTable(ecs.Engine, ecs.Log)
		addAliasNameForSNMPTable(ecs.Engine, ecs.Log)
		addDescForSNMPTable(ecs.Engine, ecs.Log)
		modifyDiscForSNMPIfExist(ecs.Engine, ecs.Log)
	}
}

func (ecs *EntityConfigService) createDiscoveryServiceTable() {
	var tableName []string
	// check if old table exists
	var err1 error
	if postgresFlag {
		err1 = ecs.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_discovery'").Find(&tableName)
	} else {
		err1 = ecs.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_discovery'").Find(&tableName)
	}
	if err1 != nil {
		ecs.Log.Error("error in finding table entity_discovery", "", err1)
	}
	if tableName != nil {
		var tableName_v1 []string
		if postgresFlag {
			err1 = ecs.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_discovery_v1'").Find(&tableName_v1)
		} else {
			err1 = ecs.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_discovery_v1'").Find(&tableName_v1)
		}
		if err1 != nil {
			ecs.Log.Error("error in finding table entity_discovery_v1", "", err1)
		}
		if len(tableName_v1) == 0 {
			// creating and inserting old records to new table
			// if postgresFlag {
			//     _, err := ecs.Engine.Exec(`
			//                                 BEGIN TRANSACTION;
			//                                 CREATE TABLE IF NOT EXISTS entity_discovery_v1
			//                                 (
			//                                         id                  TEXT     PRIMARY KEY,
			//                                         sensor_name         TEXT     NOT NULL,
			//                                         subnets             TEXT     NOT NULL,
			//                                         discovery_type      TEXT     NOT NULL,
			//                                         protocol            BOOLEAN  NULL,
			//                                         top_ports           INTEGER  NULL,
			//                                         dns_resolve         BOOLEAN  NOT NULL,
			//                                         dns_serverip        TEXT     NULL,
			//                                         host_timeout_value  INTEGER  NOT NULL,
			//                                         instrumentation     TEXT     NULL,
			//                                         host_username       TEXT     NULL,
			//                                         host_password       TEXT     NULL,
			//                                         ssh_username        TEXT     NULL,
			//                                         ssh_password        TEXT     NULL,
			//                                         wmi_username        TEXT     NULL,
			//                                         wmi_password        TEXT     NULL,
			//                                         snmp_community      TEXT     NULL,
			//                                         polling_interval    INTEGER  NULL,
			//                                         schedule            TEXT     NOT NULL
			//                                 );

			//                                 INSERT INTO  entity_discovery_v1(id, sensor_name, subnets, discovery_type, protocol, top_ports, dns_resolve, host_timeout_value, schedule)
			//                                      SELECT  id, sensor_name, subnets, discovery_type, false, top_ports, dns_resolve, host_timeout_value, schedule
			//                                        FROM  entity_discovery;

			//                                 DROP TABLE IF EXISTS entity_discovery;
			//                                 COMMIT;
			//                                 `)
			//     if err != nil {
			//         ecs.Log.Error("unable to drop and create new entity_discovery table", "", err)
			//         return
			//     }
			// } else {
			_, err := ecs.Engine.Exec(`
                    BEGIN TRANSACTION;
                    CREATE TABLE entity_discovery_v1
                    (
                        id                            TEXT     PRIMARY KEY,
                        sensor_name                   TEXT     NOT NULL,
                        subnets                       TEXT     NOT NULL,
                        discovery_type                TEXT     NOT NULL,
                        protocol                      BOOLEAN  NULL,
                        top_ports                     INTEGER  NULL,
                        dns_resolve                   BOOLEAN  NOT NULL,
                        dns_serverip                  TEXT     NULL,
                        host_timeout_value            INTEGER  NOT NULL,
                        instrumentation               TEXT     NULL,
                        host_username                 TEXT     NULL,
                        host_password                 TEXT     NULL,
                        ssh_username                  TEXT     NULL,
                        ssh_password                  TEXT     NULL,
                        wmi_username                  TEXT     NULL,
                        wmi_password                  TEXT     NULL,
                        snmp_community                TEXT     NULL,
                        polling_interval              INTEGER  NULL,
                        polling_interval_string       TEXT     NULL,
                        schedule                      TEXT     NOT NULL,
                        snmp_version                  TEXT     NULL,
                        snmp_user_name                TEXT     NULL,
                        snmp_context                  TEXT     NULL,
                        snmp_authentication_protocol  TEXT     NULL,
                        snmp_authentication_password  TEXT     NULL,
                        snmp_encryption_protocol      TEXT     NULL,
                        snmp_encryption_password      TEXT     NULL
                    );

                    INSERT INTO  entity_discovery_v1(id, sensor_name, subnets, discovery_type, protocol, top_ports, dns_resolve, host_timeout_value, schedule)
                         SELECT  id, sensor_name, subnets, discovery_type, false, top_ports, dns_resolve, host_timeout_value, schedule
                          FROM   entity_discovery;

                    DROP TABLE IF EXISTS entity_discovery;
                    COMMIT;
                    `)
			if err != nil {
				ecs.Log.Error("unable to drop and create new entity_discovery table", "", err)
				return
			}
			// }
		} else {
			createSSHandWMIcredentials(ecs.Engine, ecs.Log)
			addSNMPV3Values(ecs.Engine, ecs.Log)
			addPollingIntervalString(ecs.Engine, ecs.Log)
		}
	} else {
		tableName = nil
		// a, err := ecs.Engine.Exec("DROP TABLE IF EXISTS entity_discovery_v1")
		// fmt.Println(1, a, err)
		var err1 error
		if postgresFlag {
			err1 = ecs.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'entity_discovery_v1'").Find(&tableName)
		} else {
			err1 = ecs.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'entity_discovery_v1'").Find(&tableName)
		}
		if err1 != nil {
			panic(err1)
		}

		if tableName == nil {
			_, err := ecs.Engine.Exec(`CREATE TABLE entity_discovery_v1
                                    (
                                        id                            TEXT     PRIMARY KEY,
                                        sensor_name                   TEXT     NOT NULL,
                                        subnets                       TEXT     NOT NULL,
                                        discovery_type                TEXT     NOT NULL,
                                        protocol                      BOOLEAN  NULL,
                                        top_ports                     INTEGER  NULL,
                                        dns_resolve                   BOOLEAN  NOT NULL,
                                        dns_serverip                  TEXT     NULL,
                                        host_timeout_value            INTEGER  NOT NULL,
                                        instrumentation               TEXT     NULL,
                                        host_username                 TEXT     NULL,
                                        host_password                 TEXT     NULL,
                                        ssh_username                  TEXT     NULL,
                                        ssh_password                  TEXT     NULL,
                                        wmi_username                  TEXT     NULL,
                                        wmi_password                  TEXT     NULL,
                                        snmp_community                TEXT     NULL,
                                        polling_interval              INTEGER  NULL,
                                        polling_interval_string       TEXT     NULL,
                                        schedule                      TEXT     NOT NULL,
                                        snmp_version                  TEXT     NULL,
                                        snmp_user_name                TEXT     NULL,
                                        snmp_context                  TEXT     NULL,
                                        snmp_authentication_protocol  TEXT     NULL,
                                        snmp_authentication_password  TEXT     NULL,
                                        snmp_encryption_protocol      TEXT     NULL,
                                        snmp_encryption_password      TEXT     NULL
                                    );
            `)
			if err != nil {
				ecs.Log.Error("unable to create entity_discovery_v1 table", "", err)
				return
			}
			// }
		} else {
			createSSHandWMIcredentials(ecs.Engine, ecs.Log)
			addSNMPV3Values(ecs.Engine, ecs.Log)
			addPollingIntervalString(ecs.Engine, ecs.Log)
		}

	}
}
func createSSHandWMIcredentials(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_discovery_v1' AND column_name='ssh_username';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_discovery_v1') WHERE name='ssh_username';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('ssh_username') from  entity_discovery_v1", "createSSHandWMIcredentials", err)
	} else {
		if columnName == nil {
			_, err = engine.Exec(`  ALTER TABLE entity_discovery_v1 ADD COLUMN ssh_username TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN ssh_password TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN wmi_username TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN wmi_password TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_discovery_v1 to add column wmi/ssh credentials", "createSSHandWMIcredentials", err)
				return
			}
		}
	}
}

func addSNMPV3Values(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_discovery_v1' AND column_name='snmp_user_name';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_discovery_v1') WHERE name='snmp_user_name';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('snmp_user_name') from  entity_discovery_v1", "addSNMPV3Values", err)
	} else {
		if columnName == nil {
			_, err = engine.Exec(`  ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_version TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_user_name TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_context TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_authentication_protocol TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_authentication_password TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_encryption_protocol TEXT NULL;
                                    ALTER TABLE entity_discovery_v1 ADD COLUMN snmp_encryption_password TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_discovery_v1 to add snmp v3 fields", "addSNMPV3Values", err)
				return
			}
		}
	}
}

func addPollingIntervalString(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_discovery_v1' AND column_name='polling_interval_string';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_discovery_v1') WHERE name='polling_interval_string';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('polling_interval_string') from  entity_discovery_v1", "addPollingIntervalString", err)
	} else {
		if columnName == nil {
			_, err = engine.Exec(`ALTER TABLE entity_discovery_v1 ADD COLUMN polling_interval_string TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_discovery_v1 to add polling_interval_string", "addPollingIntervalString", err)
				return
			}
			if postgresFlag {
				_, err = engine.Exec(`UPDATE entity_discovery_v1 SET polling_interval_string = polling_interval::text;`)
				if err != nil {
					log.Error("unable to UPDATE table entity_discovery_v1 to set polling_interval_string1", "addPollingIntervalString", err)
					return
				}
			} else {
				_, err = engine.Exec(`UPDATE entity_discovery_v1 SET polling_interval_string = polling_interval || '';`)
				if err != nil {
					log.Error("unable to UPDATE table entity_discovery_v1 to set polling_interval_string2", "addPollingIntervalString", err)
					return
				}
			}

		}
	}
}

// func (ecs *EntityConfigService) createGmailConfigTable() {
//     var gmailTable []string
//     // a, err := sc.Engine.Exec("DROP TABLE IF EXISTS gmail_config")
//     // fmt.Println(1, a, err)
//     var err1 error
//     if postgresFlag {
//         err1 = ecs.Engine.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'gmail_config'").Find(&gmailTable)
//     } else {
//         err1 = ecs.Engine.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'gmail_config'").Find(&gmailTable)
//     }
//     if err1 != nil {
//         ecs.Log.Error("error in finding table gmail_config", "", err1)
//     }

//     if len(gmailTable) > 0 && gmailTable[0] == "0" {
//         if postgresFlag {
//             _, err := ecs.Engine.Exec(`CREATE TABLE IF NOT EXISTS gmail_config
//                 (
//                     gmail_id       TEXT    PRIMARY KEY NOT NULL ,
//                     credentials    TEXT    NOT NULL ,
//                     authcode       TEXT    NULL ,
//                     token          TEXT    NULL ,
//                     status         BOOLEAN NULL
//                 );
//             `)
//             if err != nil {
//                 ecs.Log.Error("unable to create gmail_config table", "", err)
//                 return
//             }
//         } else {
//             _, err := ecs.Engine.Exec(`CREATE TABLE gmail_config
//                     (
//                     gmail_id       TEXT    PRIMARY KEY NOT NULL ,
//                     credentials    TEXT    NOT NULL ,
//                     authcode       TEXT    NULL ,
//                     token          TEXT    NULL ,
//                     status         BOOLEAN NULL
//                     );
//                 `)
//             if err != nil {
//                 ecs.Log.Error("unable to create gmail_config table", "", err)
//                 return
//             }
//         }
//     } else {
//         addExtraColumnForGmailConfig(ecs.Engine, ecs.Log)
//     }
// }

func addCoulumnsIfNotExists(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_snmp_config' AND column_name='sensor_name';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='sensor_name';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('sensor_name') from  entity_snmp_config", "addCoulumnsIfNotExists", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN sensor_name text NOT NULL DEFAULT '';`)
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add column sensor_name", "addCoulumnsIfNotExists", err)
				return
			}
		}
		// if columnName == nil {
		//     _, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN sensor_name text NOT NULL DEFAULT '';`)
		//     if err != nil {
		//         log.Error("unable to alter table entity_snmp_config to add column sensor_name", "addCoulumnsIfNotExists", err)
		//         return
		//     }
		// }
	}
	columnName = nil
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_snmp_config' AND column_name='sensor_id';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='sensor_id';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('sensor_id') from  entity_snmp_config", "addCoulumnsIfNotExists", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN sensor_id INTEGER NOT NULL DEFAULT 0;`)
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add column sensor_id", "addCoulumnsIfNotExists", err)
				return
			}
		}
		// if columnName == nil || columnName[0] == "0" {
		//     _, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN sensor_id INTEGER NOT NULL DEFAULT 0;`)
		//     if err != nil {
		//         log.Error("unable to alter table entity_snmp_config to add column sensor_id", "addCoulumnsIfNotExists", err)
		//         return
		//     }
		// }
	}
}

// note: drop column doesnt work
// func addInstrumentationFieldsInDiscoveryTable(engine *xorm.Engine, log log.Logger) {
//     var columnName []string
//     err := engine.SQL("SELECT name FROM pragma_table_info('entity_discovery') WHERE name='instrumentation';").Find(&columnName)
//     if err != nil {
//         log.Error("unable get column name('instrumentation') from  entity_discovery", "addInstrumentationFields", err)
//     } else {
//         if columnName[0] == "0" {
//             _, err := engine.Exec(` ALTER TABLE entity_discovery ADD COLUMN instrumentation TEXT NULL;
//                                     ALTER TABLE entity_discovery ADD COLUMN host_username TEXT NULL;
//                                     ALTER TABLE entity_discovery ADD COLUMN host_password TEXT NULL;
//                                     ALTER TABLE entity_discovery ADD COLUMN snmp_community TEXT NULL;
//                                     ALTER TABLE entity_discovery ADD COLUMN dns_serverip TEXT NULL;
//                                     ALTER TABLE entity_discovery ADD COLUMN polling_interval INTEGER NULL;
//                                     ALTER TABLE entity_discovery DROP COLUMN protocol;
//                                     ALTER TABLE entity_discovery ADD COLUMN protocol BOOLEAN NULL;`)
//             if err != nil {
//                 log.Error("unable to alter table entity_discovery to add columns for instrumentation", "addInstrumentationFields", err)
//                 return
//             }
//         }
//     }
// }

func addPollingIntervalForHostTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_host_config' AND column_name='polling_interval';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='polling_interval';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('polling_interval') from  entity_host_config", "addPollingIntervalForHostTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN polling_interval INTEGER NOT NULL DEFAULT 5;`)
			if err != nil {
				log.Error("unable to alter table entity_host_config to add polling_interval", "addPollingIntervalForHostTable", err)
				return
			}
		}
	}
}

func addPollingIntervalStringForHostTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_host_config' AND column_name='polling_interval_string';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='polling_interval_string';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('polling_interval_string') from  entity_host_config", "addPollingIntervalStringForHostTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN polling_interval_string TEXT;`)
			if err != nil {
				log.Error("unable to alter table entity_host_config to add polling_interval_string", "addPollingIntervalStringForHostTable", err)
				return
			}
			if postgresFlag {
				_, err = engine.Exec(`UPDATE entity_host_config SET polling_interval_string = polling_interval::text;`)
				if err != nil {
					log.Error("unable to UPDATE table entity_host_config to set polling_interval_string1", "addPollingIntervalStringForHostTable", err)
					return
				}
			} else {
				_, err = engine.Exec(`UPDATE entity_host_config SET polling_interval_string = polling_interval || '';`)
				if err != nil {
					log.Error("unable to UPDATE table entity_host_config to set polling_interval_string2", "addPollingIntervalStringForHostTable", err)
					return
				}
			}
		}
	}
}

func addHasKeyFileForHostTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_host_config' AND column_name='alias_name';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='alias_name';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('has_keyfile') from  entity_host_config", "addHasKeyFileForHostTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN has_keyfile BOOLEAN NULL DEFAULT FALSE;
                                   ALTER TABLE entity_host_config ADD COLUMN file_name TEXT NULL;
                                   ALTER TABLE entity_host_config ADD COLUMN alias_name TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_host_config to add has_keyfile", "addHasKeyFileForHostTable", err)
				return
			}
		}
	}
}

func addCSVFileIDColumnForHost(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_host_config' AND column_name='file_id';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='file_id';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('file_id') from  entity_host_config", "addCSVFileIDColumn", err)
	} else {
		if columnName == nil {
			_, err1 := engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN file_id INTEGER NULL;`)
			if err1 != nil {
				log.Error("unable to alter table entity_host_config to add file_id", "addCSVFileIDColumn", err)
				return
			}
		}
	}
}

func addDescForEntityBlacklist(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_blacklist' AND column_name='description';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_blacklist') WHERE name='description';").Find(&columnName)

	}
	if err != nil {
		log.Error("unable get column name('description') from  entity_blacklist", "addDescForEntityBlacklist", err)
	} else {
		if columnName == nil {
			var err1 error
			if postgresFlag {
				_, err1 = engine.Exec(`ALTER TABLE entity_blacklist ADD COLUMN description TEXT NULL;`)
			} else {
				_, err1 = engine.Exec(`ALTER TABLE entity_blacklist ADD COLUMN description string NULL;`)
			}
			if err1 != nil {
				log.Error("unable to alter table entity_blacklist to add description", "addDescForEntityBlacklist", err)
				return
			}
		}
	}
}

func addNCMForHost(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_host_config' AND column_name='ncm_platform';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='ncm_platform';").Find(&columnName)
	}
	// fmt.Println("addNCMForHost columnName", columnName)
	if err != nil {
		log.Error("unable get column name('ncm_platform') from  entity_host_config", "addNCMForHost", err)
	} else {
		if columnName == nil {
			var err1 error
			_, err1 = engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN ncm_platform TEXT NULL;
                                   ALTER TABLE entity_host_config ADD COLUMN ncm_secret_password TEXT NULL;`)
			if err1 != nil {
				log.Error("unable to alter table entity_host_config to add ncm_platform", "addNCMForHost", err)
				return
			}
		}
	}
}

func addDescForHost(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_host_config' AND column_name='description';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_host_config') WHERE name='description';").Find(&columnName)

	}
	if err != nil {
		log.Error("unable get column name('description') from  entity_host_config", "addDescForHost", err)
	} else {
		if columnName == nil {
			var err1 error
			if postgresFlag {
				_, err1 = engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN description TEXT NULL;`)
			} else {
				_, err1 = engine.Exec(`ALTER TABLE entity_host_config ADD COLUMN description string NULL;`)
			}
			if err1 != nil {
				log.Error("unable to alter table entity_host_config to add description", "addDescForHost", err)
				return
			}
		}
	}
}

func addPollingIntervalForSNMPTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_snmp_config' AND column_name='polling_interval';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='polling_interval';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('polling_interval') from  entity_snmp_config", "addPollingIntervalForSNMPTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN polling_interval INTEGER NOT NULL DEFAULT 5;`)
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add polling_interval", "addPollingIntervalForSNMPTable", err)
				return
			}
		}
	}
}

func addPollingIntervalStringForSNMPTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_snmp_config' AND column_name='polling_interval_string';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='polling_interval_string';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('polling_interval_string') from  entity_snmp_config", "addPollingIntervalStringForSNMPTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN polling_interval_string TEXT;`)
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add polling_interval_string", "addPollingIntervalStringForSNMPTable", err)
				return
			}
			if postgresFlag {
				_, err = engine.Exec(`UPDATE entity_snmp_config SET polling_interval_string = polling_interval::TEXT;`)
				if err != nil {
					log.Error("unable to UPDATE table entity_snmp_config to set polling_interval_string1", "addPollingIntervalStringForSNMPTable", err)
					return
				}
			} else {
				_, err = engine.Exec(`UPDATE entity_snmp_config SET polling_interval_string = polling_interval || '';`)
				if err != nil {
					log.Error("unable to UPDATE table entity_snmp_config to set polling_interval_string2", "addPollingIntervalStringForSNMPTable", err)
					return
				}
			}

		}
	}
}

func addProfileForSNMPTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	if postgresFlag {
		err := engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_snmp_config' AND column_name='profile';").Find(&columnName)
		if err != nil {
			log.Error("unable get column name('profile') from  entity_snmp_config", "addProfileForSNMPTable", err)
		} else {
			if columnName == nil {
				_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN profile TEXT DEFAULT "default" NULL;`)
				if err != nil {
					log.Error("unable to alter table entity_snmp_config to add profile", "addProfileForSNMPTable", err)
					return
				}
			}
		}
	} else {
		err := engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='profile';").Find(&columnName)
		if err != nil {
			log.Error("unable get column name('profile') from  entity_snmp_config", "addProfileForSNMPTable", err)
		} else {
			if columnName == nil {
				_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN profile STRING NULL DEFAULT "default";`)
				if err != nil {
					log.Error("unable to alter table entity_snmp_config to add profile", "addProfileForSNMPTable", err)
					return
				}
			}
		}
	}
}

func addDescForSNMPTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name='entity_snmp_config' AND column_name='description';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='description';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('description') from  entity_snmp_config", "addDescForSNMPTable", err)
	} else {
		if columnName == nil {
			var err error
			// if postgresFlag {
			_, err = engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN description TEXT NULL;`)
			// } else {
			//     _, err = engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN description STRING NULL;`)
			// }
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add description", "addDescForSNMPTable", err)
				return
			}
		}
	}
}

func modifyDiscForSNMPIfExist(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_snmp_config' AND column_name='description';").Find(&columnName)
		if err != nil {
			log.Error("unable get column name('description') from  entity_snmp_config", "modifyDiscForSNMPIfExist", err)
		} else {
			if columnName == nil {
				session := engine.NewSession()
				_, err := session.Exec(`
                        BEGIN TRANSACTION;
                        ALTER TABLE entity_snmp_config ADD COLUMN description TEXT NULL;
                        UPDATE entity_snmp_config
                           SET description = v_description;
                        ALTER TABLE entity_snmp_config DROP COLUMN v_description;
                        COMMIT;
                `)
				session.Commit()
				if err != nil {
					log.Error("unable ALTER entity_snmp_config", "modifyDiscForSNMPIfExist", err)
				}
			}
		}
	}

}

func addAliasNameForSNMPTable(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_snmp_config' AND column_name='alias_name';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_snmp_config') WHERE name='alias_name';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('alias_name') from  entity_snmp_config", "addAliasNameForSNMPTable", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_snmp_config ADD COLUMN alias_name TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_snmp_config to add alias_name,password,profile", "addAliasNameForSNMPTable", err)
				return
			}
		}
	}
}

// func addExtraColumnForGmailConfig(engine *xorm.Engine, log log.Logger) {
//     var columnName []string
//     var err error
//     var sqlStatement string

//     if postgresFlag {
//         err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'gmail_config' AND column_name='status';").Find(&columnName)
//     } else {
//         err = engine.SQL("SELECT name FROM pragma_table_info('gmail_config') WHERE name='status';").Find(&columnName)
//     }

//     if err != nil {
//         log.Error("unable get column name('status') from  gmail_config", "addExtraColumnForGmailConfig", err)
//         log.Info("Failed SQL Statement:", "addExtraColumnForGmailConfig", sqlStatement)
//     } else {
//         if postgresFlag {
//             if columnName == nil {
//                 sqlStatement = `ALTER TABLE gmail_config ADD COLUMN status BOOLEAN;`
//                 if _, err = engine.Exec(sqlStatement); err != nil {
//                     log.Error("unable to alter table gmail_config to add status", "addExtraColumnForGmailConfig", err)
//                     log.Info("Failed SQL Statement:", "addExtraColumnForGmailConfig", sqlStatement)
//                     return
//                 }
//             }
//         } else {
//             if columnName == nil {
//                 _, err := engine.Exec(`ALTER TABLE gmail_config ADD COLUMN status BOOLEAN NULL;`)
//                 if err != nil {
//                     log.Error("unable to alter table gmail_config to add status", "addExtraColumnForGmailConfig", err)
//                     return
//                 }
//             }
//         }
//     }
// }

func addCredetialsForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'entity_url_config' AND column_name='username';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='username';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('username') from  entity_url_config", "addCredetialsForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN username TEXT NULL;
                                   ALTER TABLE entity_url_config ADD COLUMN password TEXT NULL;
                                   ALTER TABLE entity_url_config ADD COLUMN profile  TEXT NOT NULL DEFAULT '';`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add username,password,profile", "addCredetialsForUrlConfig", err)
				return
			}
		}
	}
}

func addWhitelistStatusCodeForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='web_whitelist_status';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='web_whitelist_status';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('web_whitelist_status') from  entity_url_config", "addWhitelistStatusCodeForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN web_whitelist_status TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add web_whitelist_status", "addWhitelistStatusCodeForUrlConfig", err)
				return
			}
		}
	}
}

func addServiceNameForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error
	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='service_name';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='service_name';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('service_name') from  entity_url_config", "addServiceNameForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN service_name TEXT NOT NULL DEFAULT '';`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add service_name", "addServiceNameForUrlConfig", err)
				return
			}
		}
	}
}

func addTypeAndBodyForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error

	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='http_method';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='http_method';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('http_method') from  entity_url_config", "addTypeAndBodyForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN http_method  TEXT NULL;
                                   ALTER TABLE entity_url_config ADD COLUMN request_body TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add http_method, request_body", "addTypeAndBodyForUrlConfig", err)
				return
			}
		}
	}
}

func addContentTypeForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error

	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='content_type';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='content_type';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('content_type') from  entity_url_config", "addContentTypeForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN content_type  TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add content_type", "addContentTypeForUrlConfig", err)
				return
			}
		}
	}
}

func addFrequencyStringForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error

	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='frequency_string';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='frequency_string';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('frequency_string') from  entity_url_config", "addFrequencyStringForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN frequency_string TEXT NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add frequency_string", "addFrequencyStringForUrlConfig", err)
				return
			}
			if postgresFlag {
				_, err = engine.Exec(`UPDATE entity_url_config SET frequency_string = frequency::text;`)
				if err != nil {
					log.Error("unable to UPDATE table entity_url_config to set frequency_string", "addFrequencyStringForUrlConfig", err)
					return
				}
			} else {
				_, err = engine.Exec(`UPDATE entity_url_config SET frequency_string = frequency || '';`)
				if err != nil {
					log.Error("unable to UPDATE table entity_url_config to set frequency_string", "addFrequencyStringForUrlConfig", err)
					return
				}
			}
		}
	}
}

func addTimeoutForUrlConfig(engine *xorm.Engine, log log.Logger) {
	var columnName []string
	var err error

	if postgresFlag {
		err = engine.SQL("SELECT column_name FROM information_schema.columns where table_name='entity_url_config' AND column_name='connection_timeout';").Find(&columnName)
	} else {
		err = engine.SQL("SELECT name FROM pragma_table_info('entity_url_config') WHERE name='connection_timeout';").Find(&columnName)
	}
	if err != nil {
		log.Error("unable get column name('connection_timeout') from  entity_url_config", "addTimeoutForUrlConfig", err)
	} else {
		if columnName == nil {
			_, err := engine.Exec(`ALTER TABLE entity_url_config ADD COLUMN connection_timeout INTEGER NULL;`)
			if err != nil {
				log.Error("unable to alter table entity_url_config to add connection_timeout", "addTimeoutForUrlConfig", err)
				return
			}
		}
	}
}
