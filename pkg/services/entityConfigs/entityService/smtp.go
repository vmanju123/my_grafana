package entityService

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	entityConfigs "github.com/grafana/grafana/pkg/services/entityConfigs"
	"github.com/grafana/grafana/pkg/services/entityConfigs/entityDao"
	"github.com/grafana/grafana/pkg/setting"
	// "golang.org/x/oauth2"
	// "golang.org/x/oauth2/google"
	// "google.golang.org/api/gmail/v1"
)

type SmtpConfigProv interface {
	GetSmtpConfig() (smtpConf models.EntitySmtpConfig, err error)
	AddSmtpConfig(smtpConf *models.EntitySmtpConfig) (newSmtpConf models.EntitySmtpConfig, err error)
	EditSmtpConfig(smtpConf *models.EntitySmtpConfig) (newSmtpConf models.EntitySmtpConfig, err error)
	// GetGmailAPICompletionStatus() (status interface{}, err error)
	// GetUrlForGmailAuth(emailId, credentials string) (authUrl string, err error)
	// SetupGaAuthTokenFromAuthCode(emailId, authCode string) (res int, err error)
	// RemoveGAuth() (res int, err error)
}

type smtpConfImpl struct {
	log log.Logger
}

var NewSmtpConfig = func() SmtpConfigProv {
	return &smtpConfImpl{
		log: log.New("entityConfig_smtp"),
	}
}

func (sc *smtpConfImpl) GetSmtpConfig() (smtpConf models.EntitySmtpConfig, err error) {
	smtpConfDao, err := entityDao.NewSmtpDao().GetSmtpConfig()
	if err != nil {
		return
	}
	if smtpConfDao != nil {
		decryptSmtpCredentials(smtpConfDao)
		smtpConf, err = getSmtpConfFromDAO(smtpConfDao)
		if err != nil {
			sc.log.Error("Unable to parse SMTP fields", "GetSmtpConfig", err)
		}
	}
	return
}

func (sc *smtpConfImpl) AddSmtpConfig(smtpConf *models.EntitySmtpConfig) (newSmtpConf models.EntitySmtpConfig, err error) {
	oldSmtpConfDao, err := entityDao.NewSmtpDao().GetSmtpConfig()
	if oldSmtpConfDao != nil && err == nil {
		err = errors.New("SMTP config already exists")
		sc.log.Error("SMTP config already exists", "AddSmtpConfig", err)
		return
	}
	smtpConf.Id = uuid.New().String()
	// isvalid, err := validateSMTPConfig(smtpConf)
	// if !isvalid {
	// 	sc.log.Error("Invalid STMP configuration : validateSMTPConfig", "AddSmtpConfig", err)
	// 	return
	// }

	smtpDAO, err := getSmtpDAOFromConfig(smtpConf, true, true)
	if err != nil {
		sc.log.Error("Unable to parse SMTP fields: getSmtpDAOFromConfig", "AddSmtpConfig", err)
		return
	}
	encryptSmtpCredentials(&smtpDAO)
	newSmtpConfDao, err := entityDao.NewSmtpDao().InsertSmtpConfig(&smtpDAO)
	if err != nil {
		return
	}
	decryptSmtpCredentials(newSmtpConfDao)
	newSmtpConf, err = getSmtpConfFromDAO(newSmtpConfDao)
	if err != nil {
		sc.log.Error("Unable to parse SMTP fields: getSmtpConfFromDAO", "AddSmtpConfig", err)
		return
	}
	err = entityConfigs.Ecs.ApplySmtpSettings()
	if err != nil {
		sc.log.Error("Unable to apply SMTP fields: ApplySmtpSettings", "AddSmtpConfig", err)
	}
	// entityDao.NewSmtpDao().PurgeGmailConfig()
	return
}

func (sc *smtpConfImpl) EditSmtpConfig(smtpConf *models.EntitySmtpConfig) (newSmtpConf models.EntitySmtpConfig, err error) {
	var isCertChanged bool
	var isKeyChanged bool
	isvalid, err := validateSMTPConfig(smtpConf)
	if !isvalid {
		sc.log.Error("Invalid STMP configuration : validateSMTPConfig", "EditSmtpConfig", err)
		return
	}

	oldSmtpConfDao, err := entityDao.NewSmtpDao().GetSmtpConfig()
	if err != nil {
		return
	}
	if oldSmtpConfDao == nil {
		return
	}
	smtpConf.Id = oldSmtpConfDao.Id
	decryptSmtpCredentials(oldSmtpConfDao)
	oldSmtpConfig, err := getSmtpConfFromDAO(oldSmtpConfDao)
	if err != nil {
		sc.log.Error("Unable to parse SMTP fields: getSmtpConfFromDAO", "EditSmtpConfig", err)
		return
	}

	if oldSmtpConfig.CertFile != smtpConf.CertFile {
		isCertChanged = true
	}
	if oldSmtpConfig.KeyFile != smtpConf.KeyFile {
		isKeyChanged = true
	}
	// no need : persisting older config if the new value is empty
	// credEnc, err := getNewSmtpCredentials(oldSmtpConfDao, smtpConf)
	// if err != nil {
	// 	sc.log.Error("Unable to parse SMTP fields: getNewSmtpCredentials", "EditSmtpConfig", err)
	// 	return
	// }

	smtpDAO, err := getSmtpDAOFromConfig(smtpConf, isCertChanged, isKeyChanged)
	if err != nil {
		sc.log.Error("Unable to parse SMTP fields: getSmtpDAOFromConfig", "EditSmtpConfig", err)
		return
	}
	// entityConfigs.MergeConfigurations(oldSmtpConfDao, &smtpDAO)
	// smtpDAO.Credentials = credEnc
	encryptSmtpCredentials(&smtpDAO)
	newSmtpDAO, err := entityDao.NewSmtpDao().UpdateSmtpConfig(&smtpDAO)
	if err != nil {
		return
	}
	decryptSmtpCredentials(newSmtpDAO)
	newSmtpConf, err = getSmtpConfFromDAO(newSmtpDAO)
	if err != nil {
		sc.log.Error("Unable to parse SMTP fields: getSmtpConfFromDAO", "EditSmtpConfig", err)
		return
	}
	err = entityConfigs.Ecs.ApplySmtpSettings()
	if err != nil {
		sc.log.Error("Unable to apply SMTP fields: ApplySmtpSettings", "EditSmtpConfig", err)
	}
	return
}

// func (sc *smtpConfImpl) GetGmailAPICompletionStatus() (status interface{}, err error) {
// 	status, err = entityDao.NewSmtpDao().GetGmailConfigStatus()
// 	return
// }

// func (sc *smtpConfImpl) GetUrlForGmailAuth(emailId, credentials string) (authUrl string, err error) {
// 	config, err := google.ConfigFromJSON([]byte(credentials), gmail.GmailSendScope)
// 	if err != nil {
// 		sc.log.Error("unable to parse client secret credential", "GetUrlForGmailAuth", err)
// 		return "unable to parse client secret credential", err
// 	}
// 	entityDao.NewSmtpDao().AddGmailConfig(emailId, credentials)
// 	authUrl = config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
// 	return
// }

// func (sc *smtpConfImpl) SetupGaAuthTokenFromAuthCode(emailId, authCode string) (res int, err error) {
// 	gc := entityDao.NewSmtpDao().GetGmailConfig(emailId)
// 	config, err := google.ConfigFromJSON([]byte(gc.Credentials), gmail.GmailSendScope)
// 	if err != nil {
// 		sc.log.Error("unable to parse client secret config", "SetupGauthTokenFromAuthCode", err)
// 		return 400, err
// 	}
// 	tok, err := config.Exchange(context.TODO(), authCode)
// 	if err != nil {
// 		sc.log.Error("unable to retrieve token", "SetupGauthTokenFromAuthCode", err)
// 		return 500, err
// 	}
// 	b, _ := json.Marshal(tok)
// 	if tok != nil {
// 		res := entityDao.NewSmtpDao().SetGmailAuthToken(emailId, string(b), authCode)
// 		if res {
// 			_ = entityDao.NewSmtpDao().RemoveSMTPConfigs()
// 		}
// 	}
// 	return 200, nil
// }

// func (sc *smtpConfImpl) RemoveGAuth() (res int, err error) {
// 	success := entityDao.NewSmtpDao().PurgeGmailConfig()
// 	if !success {
// 		err = errors.New("unable to remove GAuth configuration")
// 		sc.log.Error("unable to retrieve token", "RemoveGAuth", err)
// 		return 500, err
// 	}
// 	return 200, nil
// }

func validateSMTPConfig(smtpConf *models.EntitySmtpConfig) (isvalid bool, err error) {

	if smtpConf.Id == "" {
		err = errors.New("empty Id")
		return
	}
	// email validation
	// _, err = mail.ParseAddress(smtpConf.Email)
	// if err != nil {
	// 	return
	// }
	// // host validation
	// if smtpConf.Hostname == "" {
	// 	err = errors.New("empty host")
	// 	return
	// }
	// if smtpConf.Password == "" {
	// 	err = errors.New("empty password")
	// 	return
	// }
	return true, nil
}

// func getNewSmtpCredentials(oldSmtpConfDao *entityDao.SmtpConfDAO, smtpConf *models.EntitySmtpConfig) (cred string, err error) {
// 	err = decryptSmtpCredentials(oldSmtpConfDao)
// 	if err != nil {
// 		return
// 	}
// 	credJson := make(map[string]interface{})
// 	err = json.Unmarshal([]byte(oldSmtpConfDao.Credentials), &credJson)
// 	if err != nil {
// 		return
// 	}
// 	if smtpConf.Hostname != "" {
// 		credJson["hostname"] = smtpConf.Hostname
// 	}
// 	if smtpConf.Email != "" {
// 		credJson["email"] = smtpConf.Email
// 	}
// 	if smtpConf.Password != "" {
// 		credJson["password"] = smtpConf.Password
// 	}
// 	if smtpConf.FromName != "" {
// 		credJson["from_name"] = smtpConf.FromName
// 	}
// 	if &smtpConf.Status != nil {
// 		credJson["status"] = smtpConf.Status
// 	}
// 	credJsonstr, err := json.Marshal(credJson)
// 	if err != nil {
// 		return
// 	}
// 	oldSmtpConfDao.Credentials = string(credJsonstr)
// 	err = encryptSmtpCredentials(oldSmtpConfDao)
// 	if err != nil {
// 		return
// 	}
// 	cred = oldSmtpConfDao.Credentials
// 	return
// }

func getSmtpCredFileNameFromPath(path string) (filename string) {
	if path == "" {
		return
	}
	pathSlice := strings.Split(path, "/")
	return pathSlice[len(pathSlice)-1]
}

func createAndGetSmtpCredFilePath(fileContent string, filename string) (updatedfileName string, err error) {
	if fileContent == "" || filename == "" {
		return
	}
	updatedfileName = setting.DataPath + "/smtp/" + filename

	err = os.MkdirAll(setting.DataPath+"/smtp/", 0777)
	if err != nil {
		return
	}

	fileCr, err := os.Create(updatedfileName)
	if err != nil {
		return
	}
	defer fileCr.Close()

	decodedBytes, err := base64.StdEncoding.DecodeString(fileContent)
	if err != nil {
		return
	}
	_, err = fileCr.WriteString(string(decodedBytes))
	return
}

func getSmtpConfFromDAO(smtpConfDao *entityDao.SmtpConfDAO) (smtpConf models.EntitySmtpConfig, err error) {
	if smtpConfDao.SkipVerify == nil {
		vfalse := false
		smtpConfDao.SkipVerify = &vfalse
	}
	smtpConf.Id = smtpConfDao.Id
	smtpConf.Hostname = smtpConfDao.Hostname
	smtpConf.Username = smtpConfDao.Username
	// smtpConf.CertFileName = smtpConfDao.CertFile
	// smtpConf.KeyFileName = smtpConfDao.KeyFile
	smtpConf.SkipVerify = smtpConfDao.SkipVerify
	smtpConf.StartTlsPolicy = smtpConfDao.StartTlsPolicy
	smtpConf.EhloIdentity = smtpConfDao.EhloIdentity

	smtpConf.CertFileName = getSmtpCredFileNameFromPath(smtpConfDao.CertFile)
	smtpConf.KeyFileName = getSmtpCredFileNameFromPath(smtpConfDao.KeyFile)
	smtpConf.CertFile = smtpConf.CertFileName
	smtpConf.KeyFile = smtpConf.KeyFileName

	credentials := make(map[string]interface{})
	err = json.Unmarshal([]byte(smtpConfDao.Credentials), &credentials)
	if err != nil {
		return
	}
	smtpConf.Status = credentials["status"].(bool)
	smtpConf.Email = credentials["email"].(string)
	if credentials["from_name"] != nil {
		smtpConf.FromName = credentials["from_name"].(string)
	}
	return
}

func getSmtpDAOFromConfig(smtpConf *models.EntitySmtpConfig, isCertChanged bool, isKeyChanged bool) (smtpConfDAO entityDao.SmtpConfDAO, err error) {
	if smtpConf.SkipVerify == nil {
		tmpFalse := false
		smtpConf.SkipVerify = &tmpFalse
	}
	smtpConfDAO.Id = smtpConf.Id
	smtpConfDAO.Hostname = smtpConf.Hostname
	smtpConfDAO.SkipVerify = smtpConf.SkipVerify
	smtpConfDAO.StartTlsPolicy = smtpConf.StartTlsPolicy
	smtpConfDAO.EhloIdentity = smtpConf.EhloIdentity
	smtpConfDAO.Username = smtpConf.Username

	if isCertChanged {
		smtpConfDAO.CertFile, err = createAndGetSmtpCredFilePath(smtpConf.CertFile, smtpConf.CertFileName)
		if err != nil {
			return
		}
	} else if smtpConf.CertFileName != "" {
		smtpConfDAO.CertFile = setting.DataPath + "/smtp/" + smtpConf.CertFileName
	}

	if isKeyChanged {
		smtpConfDAO.KeyFile, err = createAndGetSmtpCredFilePath(smtpConf.KeyFile, smtpConf.KeyFileName)
		if err != nil {
			return
		}
	} else if smtpConf.KeyFileName != "" {
		smtpConfDAO.KeyFile = setting.DataPath + "/smtp/" + smtpConf.KeyFileName
	}

	credentials, err := json.Marshal(map[string]interface{}{
		"status":    smtpConf.Status,
		"email":     smtpConf.Email,
		"password":  smtpConf.Password,
		"from_name": smtpConf.FromName,
	})
	if err != nil {
		return
	}
	smtpConfDAO.Credentials = string(credentials)
	return
}

func encryptSmtpCredentials(smtpConfDao *entityDao.SmtpConfDAO) (err error) {
	uuid16 := uuid.Must(uuid.Parse(smtpConfDao.Id))
	iv, _ := uuid16.MarshalBinary()
	encCred, err := entityConfigs.EncryptText(smtpConfDao.Credentials, iv)
	if err != nil {
		return
	}
	smtpConfDao.Credentials = encCred
	return
}

func decryptSmtpCredentials(smtpConfDao *entityDao.SmtpConfDAO) (err error) {
	uuid16 := uuid.Must(uuid.Parse(smtpConfDao.Id))
	iv, _ := uuid16.MarshalBinary()
	decCred, err := entityConfigs.DecryptText(smtpConfDao.Credentials, iv)
	if err != nil {
		return
	}
	smtpConfDao.Credentials = decCred
	return
}
