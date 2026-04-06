package api

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/gocarina/gocsv"
	"github.com/grafana/grafana/pkg/models"
	entityConfigs "github.com/grafana/grafana/pkg/services/entityConfigs"
	entityService "github.com/grafana/grafana/pkg/services/entityConfigs/entityService"
	"github.com/grafana/grafana/pkg/setting"
	gomail "gopkg.in/mail.v2"
)

func GetEntities(c *models.ReqContext) Response {
	// entities := [11]string{"Switch/Router", "Host", "Azure", "Aws", "SMTP", "NSX", "vCenter", "TAXII", "Decryption", "RUM", "APM"}
	// entities := [1]string{"Host"}
	entities := entityConfigs.GetAllEntities(GetReportDataSource())
	return Respond(200, entities)
}

func GetLicenseLimit(c *models.ReqContext) Response {
	_, res := verifyLicenseLimit()
	return res
}

func verifyLicenseLimit() (validB bool, res Response) {
	stat, err := os.ReadFile(setting.LicenseStatPath)
	if err != nil {
		return false, Respond(403, "unable to get licensed device limit")
	}
	if string(stat) == "" {
		return false, Respond(403, "unable to get licensed device limit")
	}
	fields := strings.Split(string(stat), ",")
	valid, device_limit, devices := fields[0], fields[1], fields[2]
	if valid == "false" {
		return false, Respond(403, "Failed: Device limit exceeded, limit:"+device_limit+", devices:"+devices)
	}
	if valid == "true" {
		return true, Respond(200, true)
	}
	// strconv.ParseInt(device_limit) < strconv.ParseInt(devices)
	return false, Respond(200, false)
}

func getRemainingLicensedDevicesLimit() (remainingLimit int64, err error) {
	stat, err := os.ReadFile(setting.LicenseStatPath)
	if err != nil {
		return
	}
	if string(stat) == "" {
		return
	}
	fields := strings.Split(string(stat), ",")
	valid, device_limit, devices := fields[0], fields[1], fields[2]
	if valid == "true" {
		limit, err := strconv.ParseInt(device_limit, 10, 0)
		if err != nil {
			return 0, err
		}
		dev, err := strconv.ParseInt(devices, 10, 0)
		if err != nil {
			return 0, err
		}
		return limit - dev, nil
	}
	return
}

func GetHostConfig(c *models.ReqContext) Response {
	hostConfig, err := entityService.NewHostConfig().GetHostConfig()
	if err != nil {
		return Respond(500, "Unable to get host configurations")
	}
	return Respond(200, hostConfig)
}

func GetHostConfigById(c *models.ReqContext) Response {
	id := c.Params("id")
	hostConfig, err := entityService.NewHostConfig().GetHostConfigById(id)
	if err != nil {
		return Respond(500, "Unable to get host configuration")
	}
	return Respond(200, hostConfig)
}

func AddHostConfig(c *models.ReqContext, newServerConfig models.EntityHostConfig) Response {
	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	if ok, res := verifyLicenseLimit(); !ok {
		return res
	}
	hostConfigList, err := entityService.NewHostConfig().AddHostConfig(&newServerConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, "Unable to add host configuration")
	}
	return Respond(200, hostConfigList)
}

func EditHostConfig(c *models.ReqContext, newServerConfig models.EntityHostConfig) Response {
	id := c.Params("id")
	if id != newServerConfig.Id {
		return Respond(500, "Invalid Request")
	}
	newhostConfig, err := entityService.NewHostConfig().EditHostConfig(&newServerConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, "Unable to edit host configuration")
	}
	return Respond(200, newhostConfig)
}

// deprecated
func ChangePassword(c *models.ReqContext, pwds models.ChangePassword) Response {
	id := c.Params("id")
	Invalid, err := entityService.NewHostConfig().UpdatePassword(&pwds, id)
	if Invalid || err != nil {
		// 	return Respond(500, "Invalid password")
		// } else if err != nil {
		return Respond(500, "Unable to update password")
	}
	return Respond(200, "Password Updated")
}

func DeleteHostConfigById(c *models.ReqContext) Response {
	id := c.Params("id")
	err := entityService.NewHostConfig().DeleteHostConfigById(id)
	if err != nil {
		return Respond(500, "Unable to Delete Host")
	}
	return Respond(200, "Host deleted successfully")
}

func HostBulkUpload(c *models.ReqContext) Response {
	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	if ok, res := verifyLicenseLimit(); !ok {
		return res
	}
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, err)
	}

	fileDetails := make(map[string]string)
	err = json.Unmarshal(body, &fileDetails)
	if err != nil {
		return Respond(400, err)
	}

	fileData, err := base64.StdEncoding.DecodeString(fileDetails["fileData"])
	if err != nil {
		return Respond(400, err)
	}

	file := strings.NewReader(string(fileData))
	fileName := fileDetails["fileName"]
	hostConfigCsv := []models.HostConfigCsv{}

	if err := gocsv.Unmarshal(file, &hostConfigCsv); err != nil { // Load clients from file
		return Respond(400, err)
	}
	if len(hostConfigCsv) < 1 {
		return Respond(400, "no data")
	}

	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	limit, err := getRemainingLicensedDevicesLimit()
	if err != nil {
		fmt.Println(err)
		return Respond(403, "unable to get licensed device limit")
	}
	if int(limit) < len(hostConfigCsv) {
		return Respond(403, "Failed: Device limit exceeded, remaining_devices:"+fmt.Sprint(limit)+", imported:"+fmt.Sprint(len(hostConfigCsv)))
	}

	status, invalidData, err := entityService.NewHostConfig().BulkUploadHosts(hostConfigCsv, fileName, GetReportDataSource())
	if err != nil {
		return Respond(status, err.Error())
	}
	if invalidData {
		return Respond(200, false)
	}
	return Respond(200, true)
}

func GetHostCsvFileDetails(c *models.ReqContext) Response {
	GetHostCsvFileDetails, err := entityService.NewHostConfig().GetHostCsvFileDetails()
	if err != nil {
		return Respond(400, "Unable to get file details")
	}
	return Respond(200, GetHostCsvFileDetails)
}

func GetBlacklistedHosts(c *models.ReqContext) Response {
	hostConfigs, err := entityService.NewHostConfig().GetBlacklistedHosts()
	if err != nil {
		return Respond(400, "Unable to get blacklisted host configurations")
	}
	return Respond(200, hostConfigs)
}

func DeleteBlacklistedRecord(c *models.ReqContext) Response {
	err := entityService.NewHostConfig().DeleteBlacklistedHostConfig(c.Params("id"))
	if err != nil {
		return Respond(400, "Unable to delete blacklisted host")
	}
	return Respond(200, nil)
}

func GetSnmpConfig(c *models.ReqContext) Response {
	snmpConfigList, err := entityService.NewSnmpConfService().GetSnmpConfig()
	if err != nil {
		return Respond(500, "Unable to get configurations")
	}
	return Respond(200, snmpConfigList)
}

func GetSnmpConfigById(c *models.ReqContext) Response {
	id := c.Params("id")
	hostConfig, err := entityService.NewSnmpConfService().GetSnmpConfigById(id)
	if err != nil {
		return Respond(500, "Unable to get configuration")
	}
	return Respond(200, hostConfig)
}

func AddSnmpConfig(c *models.ReqContext, snmpConfig models.EntitySnmpConfig) Response {
	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	if ok, res := verifyLicenseLimit(); !ok {
		return res
	}
	snmpConfigList, err := entityService.NewSnmpConfService().AddSnmpConfig(&snmpConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, "Unable to Add configuration")
	}
	return Respond(200, snmpConfigList)
}

func EditSnmpConfig(c *models.ReqContext, snmpConfig models.EntitySnmpConfig) Response {
	id := c.Params("id")
	if id != snmpConfig.Id {
		return Respond(500, "Invalid Request")
	}
	updatedsnmpConfig, err := entityService.NewSnmpConfService().EditSnmpConfig(&snmpConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, updatedsnmpConfig)
}

func ChangeAuthPassword(c *models.ReqContext, pwds models.SnmpPasswordConfig) Response {
	id := c.Params("id")
	Invalid, err := entityService.NewSnmpConfService().UpdateAuthPassword(id, pwds)
	if Invalid || err != nil {
		// 	return Respond(500, "Invalid password")
		// } else if err != nil {
		return Respond(500, "Unable to update password")
	}
	return Respond(200, "Password Updated")
}

func ChangeEncPassword(c *models.ReqContext, pwds models.SnmpPasswordConfig) Response {
	id := c.Params("id")
	Invalid, err := entityService.NewSnmpConfService().UpdateEncPassword(id, pwds)
	if Invalid || err != nil {
		// 	return Respond(500, "Invalid password")
		// } else if err != nil {
		return Respond(500, "Unable to update password")
	}
	return Respond(200, "Password Updated")
}

func DeleteSnmpConfig(c *models.ReqContext) Response {
	id := c.Params("id")
	err := entityService.NewSnmpConfService().DeleteSnmpConfig(id)
	if err != nil {
		return Respond(500, "Unable to Delete Configuration")
	}
	return Respond(200, "Deleted successfully")
}

func AddSmtpConfig(c *models.ReqContext, smtpConfig models.EntitySmtpConfig) Response {
	addedSmtpConfig, err1 := entityService.NewSmtpConfig().AddSmtpConfig(&smtpConfig)
	if err1 != nil {
		return JSON(500, "Unable to Add configuration")
	}
	return JSON(200, addedSmtpConfig)
}

func GetSmtpConfig(c *models.ReqContext) Response {
	smtpConfig, err := entityService.NewSmtpConfig().GetSmtpConfig()
	if err != nil {
		return JSON(500, "Unable to get smtp configuration")
	}
	return JSON(200, smtpConfig)
}

func EditSmtpConfig(c *models.ReqContext, smtpConfig models.EntitySmtpConfig) Response {
	updatedsmtpConfig, err := entityService.NewSmtpConfig().EditSmtpConfig(&smtpConfig)
	if err != nil {
		return JSON(500, "Unable to edit configuration")
	}
	return JSON(200, updatedsmtpConfig)
}

func DialSmtpConfig(c *models.ReqContext, smtpConfig models.EntitySmtpConfig) Response {
	parts := strings.Split(smtpConfig.Hostname, ":")
	if len(parts) != 2 {
		return Respond(400, "Invalid host format")
	}

	host := parts[0]
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return Respond(400, "Invalid host format")
	}
	if strings.TrimSpace(smtpConfig.Username) == "" && getProvider(smtpConfig.Hostname) != "Others" {
		smtpConfig.Username = smtpConfig.Email
	}
	// new Dialer instance for the SMTP server
	d := gomail.NewDialer(host, port, smtpConfig.Username, smtpConfig.Password)

	if smtpConfig.SkipVerify == nil {
		vfalse := false
		smtpConfig.SkipVerify = &vfalse
	}

	d.TLSConfig = &tls.Config{
		InsecureSkipVerify: *smtpConfig.SkipVerify,
		ServerName:         host,
	}
	// todo: move dial into smtp service
	// if smtpConfig.CertFile != "" {
	// 	certTemp, err := os.CreateTemp("", "smtp-*.txt")
	// 	if err != nil {
	// 		fmt.Println("Error creating temp file:", err)
	// 		return Respond(500, "Unable to parse file")
	// 	}
	// 	defer os.Remove(certTemp.Name())

	// 	// Write data to the temp file
	// 	if _, err := certTemp.Write([]byte(smtpConfig.CertFile)); err != nil {
	// 		fmt.Println("Error writing to temp file:", err)
	// 		return Respond(500, "Unable to parse file")
	// 	}

	// 	keyTemp, err := os.CreateTemp("", "smtpKey-*.txt")
	// 	if err != nil {
	// 		fmt.Println("Error creating temp file:", err)
	// 		return Respond(500, "Unable to parse file")
	// 	}
	// 	defer os.Remove(keyTemp.Name())

	// 	// Write data to the temp file
	// 	if _, err := keyTemp.Write([]byte(smtpConfig.KeyFile)); err != nil {
	// 		fmt.Println("Error writing to temp file:", err)
	// 		return Respond(500, "Unable to parse file")
	// 	}

	// 	cert, err := tls.LoadX509KeyPair(certTemp.Name(), keyTemp.Name())
	// 	if err != nil {
	// 		return Respond(500, "Unable to parse file")
	// 		// panic(err)
	// 	} else {
	// 		d.TLSConfig.Certificates = []tls.Certificate{cert}
	// 	}
	// }

	if smtpConfig.EhloIdentity != "" {
		d.LocalName = smtpConfig.EhloIdentity
	} else {
		d.LocalName = setting.InstanceName
	}
	d.StartTLSPolicy = getStartTLSPolicy(smtpConfig.StartTlsPolicy)

	// Attempt to establish a connection to the SMTP server
	closer, err := d.Dial()
	if err != nil {
		// log.Fatal("Authentication failed:", err)
		fmt.Println("Error: DialSmtpConfig ", err.Error())
		return Respond(400, "Authentication failed")
	}
	defer closer.Close()
	return Respond(200, "Validated Successfully")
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

func getStartTLSPolicy(policy string) gomail.StartTLSPolicy {
	switch policy {
	case "NoStartTLS":
		return -1
	case "MandatoryStartTLS":
		return 1
	case "OpportunisticStartTLS":
		return 0
	default:
		return 0
	}
}

func GetGmailAPIStatus(c *models.ReqContext) Response {
	return Respond(200, false)
	// return Respond(200, setting.GmailAPI)
}

// func GetGmailAPICompletionStatus(c *models.ReqContext) Response {
// 	status, err := entityService.NewSmtpConfig().GetGmailAPICompletionStatus()
// 	if err != nil {
// 		return Respond(500, nil)
// 	}
// 	return Respond(200, status)
// }

// func GetGAuthUrl(c *models.ReqContext) Response {
// 	gmailId := c.Params("id")
// 	credentials, err := c.Req.Body().String()
// 	if err != nil {
// 		return Respond(400, "invalid credentials")
// 	}
// 	authUrl, err := entityService.NewSmtpConfig().GetUrlForGmailAuth(gmailId, credentials)
// 	if err != nil {
// 		return Respond(500, authUrl)
// 	}
// 	return Respond(200, authUrl)
// }

// func SetupGAuthTokenFromAuthCode(c *models.ReqContext) Response {
// 	gmailId := c.Params("id")
// 	authCode, err := c.Req.Body().String()
// 	if err != nil {
// 		return Respond(400, "invalid authendication code")
// 	}
// 	res, err := entityService.NewSmtpConfig().SetupGaAuthTokenFromAuthCode(gmailId, authCode)
// 	if err != nil {
// 		return Respond(res, nil)
// 	}
// 	return Respond(200, true)
// }

// func RemoveGAuth(c *models.ReqContext) Response {
// 	res, err := entityService.NewSmtpConfig().RemoveGAuth()
// 	if err != nil {
// 		return Respond(res, nil)
// 	}
// 	return Respond(200, true)
// }

func GetAllDiscoveryConfigs(c *models.ReqContext) Response {
	discoveryConfigList, err := entityService.NewDiscoveryConf().GetAllDiscoveryConfigs()
	if err != nil {
		return Respond(500, "Unable to get configurations")
	}
	return Respond(200, discoveryConfigList)
}

func GetDiscoveryConfigById(c *models.ReqContext) Response {
	id := c.Params("id")
	discoveryConfig, err := entityService.NewDiscoveryConf().GetDiscoveryConfigById(id)
	if err != nil {
		return Respond(406, "Unable to get configuration")
	}
	return Respond(200, discoveryConfig)
}

func AddDiscoveryConfig(c *models.ReqContext, disConfig models.EntityDiscoveryConfig) Response {
	disConfigList, err := entityService.NewDiscoveryConf().AddDiscoveryConfig(&disConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, "Unable to Add configuration")
	}
	return Respond(200, disConfigList)
}

func EditDiscoveryConfig(c *models.ReqContext, disConfig models.EntityDiscoveryConfig) Response {
	id := c.Params("id")
	if id != disConfig.Id {
		return Respond(406, "Invalid Request")
	}
	updatedDiscoveryConfig, err := entityService.NewDiscoveryConf().EditDiscoveryConfig(&disConfig, GetReportDataSource())
	if err != nil {
		return Respond(500, "Unable to edit configuration")
	}
	return Respond(200, updatedDiscoveryConfig)
}

// func EditDiscoveryCredentials(c *models.ReqContext, disConfig models.EntityDiscoveryCredential) Response {
// 	id := c.Params("id")
// 	if id != disConfig.Id {
// 		return Respond(406, "Invalid Request")
// 	}
// 	invalid, err := entityService.NewDiscoveryConf().EditDiscoveryCredentials(&disConfig, GetReportDataSource())
// 	if invalid {
// 		return Respond(400, "")
// 	}
// 	if err != nil {
// 		return Respond(500, "Unable to edit configuration")
// 	}
// 	return Respond(200, "Credentials Updated")
// }

func DeleteDiscoveryConfig(c *models.ReqContext) Response {
	id := c.Params("id")
	err := entityService.NewDiscoveryConf().DeleteDiscoveryConfigById(id)
	if err != nil {
		return Respond(406, "Unable to Delete Configuration")
	}
	return Respond(200, "Deleted successfully")
}

func GetAllUrlConfigs(c *models.ReqContext) Response {
	urlConfigList, err := entityService.NewUrlConfig().GetAllUrlConfigs()
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, urlConfigList)
}

func GetUrlConfigById(c *models.ReqContext) Response {
	id := c.Params("id")
	urlConfig, err := entityService.NewUrlConfig().GetUrlConfigById(id)
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, urlConfig)
}

func InsertUrlConfig(c *models.ReqContext, urlConfig models.EntityUrlConfig) Response {
	err := entityService.NewUrlConfig().InsertConfig(urlConfig)
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, nil)
}

func ImportUrlConfig(c *models.ReqContext) Response {
	err := c.Req.ParseMultipartForm(32 << 20) // Specify the maximum size for the form data
	if err != nil {
		return Respond(400, err)
	}

	file, _, err := c.Req.FormFile("file")
	if err != nil {
		return Respond(400, err)
	}
	defer file.Close()

	tempFile, err := os.CreateTemp("", "temp-*.csv")
	if err != nil {
		return Respond(400, "Error")
	}
	defer os.Remove(tempFile.Name())

	_, err = io.Copy(tempFile, file)
	if err != nil {
		return Respond(400, "Error0")
	}
	_, err = tempFile.Seek(0, 0)
	if err != nil {
		return Respond(400, "Error1")
	}

	var csvConfig []models.EntityUrlConfig
	err1 := gocsv.UnmarshalFile(tempFile, &csvConfig)
	if err1 != nil {
		return Respond(400, err1.Error())
	}

	err1 = entityService.NewUrlConfig().ImportUrlConfig(csvConfig)
	if err1 != nil {
		return Respond(400, err1.Error())
	}

	return Respond(200, true)
}

func UpdateUrlConfig(c *models.ReqContext, urlConfig models.EntityUrlConfig) Response {
	id := c.Params("id")
	if urlConfig.Id != id {
		return Respond(406, "invalid request")
	}
	err := entityService.NewUrlConfig().UpdateUrlConfig(urlConfig)
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, nil)
}

func DeleteUrlConfig(c *models.ReqContext) Response {
	id := c.Params("id")
	err := entityService.NewUrlConfig().DeleteUrlConfig(id)
	if err != nil {
		return Respond(500, err.Error())
	}
	return Respond(200, nil)
}

func ImportSnmpConfig(c *models.ReqContext) Response {
	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	if ok, res := verifyLicenseLimit(); !ok {
		return res
	}
	err := c.Req.ParseMultipartForm(32 << 20) // Specify the maximum size for the form data
	if err != nil {
		return Respond(400, err)
	}

	file, _, err := c.Req.FormFile("file")
	if err != nil {
		return Respond(400, err)
	}
	defer file.Close()

	tempFile, err := os.CreateTemp("", "temp-*.csv")
	if err != nil {
		return Respond(400, "Error")
	}
	defer os.Remove(tempFile.Name())

	_, err = io.Copy(tempFile, file)
	if err != nil {
		return Respond(400, "Error0")
	}
	_, err = tempFile.Seek(0, 0)
	if err != nil {
		return Respond(400, "Error1")
	}

	var csvConfig []models.EntitySnmpConfigCSV
	err1 := gocsv.UnmarshalFile(tempFile, &csvConfig)
	if err1 != nil {
		return Respond(400, err1.Error())
	}

	// commenting eee504c55f599b4f081d1bcbc88d6e2676454ab5
	limit, err := getRemainingLicensedDevicesLimit()
	if err != nil {
		fmt.Println(err)
		return Respond(403, "unable to get licensed device limit")
	}
	if int(limit) < len(csvConfig) {
		return Respond(403, "Failed: Device limit exceeded, remaining_devices:"+fmt.Sprint(limit)+", imported:"+fmt.Sprint(len(csvConfig)))
	}

	err1 = entityService.NewSnmpConfService().ImportSnmpConfig(csvConfig, GetReportDataSource())
	if err1 != nil {
		return Respond(400, err1.Error())
	}

	return Respond(200, true)
}
