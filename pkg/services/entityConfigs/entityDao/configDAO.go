package entityDao

import (
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/entityConfigs"
	"github.com/grafana/grafana/pkg/setting"
	"xorm.io/xorm"
)

type EntityConfigDAO struct {
	engine *xorm.Engine
	log    log.Logger
	Cfg    *setting.Cfg `inject:""`
}

type HostDAOProv interface {
	GetHostConfig() ([]*models.EntityHostConfig, error)
	GetHostConfigById(id string) (*models.EntityHostConfig, error)
	GetHostWithCredentialsById(id string) (*models.EntityHostConfig, error)
	InsertHostConfig(*models.EntityHostConfig) ([]*models.EntityHostConfig, error)
	UpdateHostConfig(*models.EntityHostConfig) (*models.EntityHostConfig, error)
	DeleteHostConfig(string) error
	UpdatePassword(id string, credential string) error
	GetHostForBin() (hostconf []*hostConfigBin, err error)
	GetNcmForBin() (ncmconf []*NcmConfigBin, err error)
	BulkUploadtHostConfig([]*models.EntityHostConfig) error
	GetBlacklistedHosts() (blacklistedhosts []*models.EntityBlacklist, err error)
	InsertBlacklistedHosts(hosts []*EntityBlacklist) (err error)
	DeleteBlacklistedHostConfig(id string) error
	AddFileDetailsForBulkHost(fileDetails models.EntityFileDetails) (id int64, err error)
	UpdateFileDetailsCountForBulkHost(fileDetails models.EntityFileDetails) error
	GetFileDetailsForBulkHost() (fileDetails []*models.EntityFileDetails, err error)
	GetHostCredById(id string) (credential, secret string, err error)
}

type SnmpDAOProv interface {
	GetSnmpConfig() ([]*SnmpConfDao, error)
	InsertSnmpConfig(*SnmpConfDao) ([]*SnmpConfDao, error)
	DeleteSnmpConfig(string) error
	GetSnmpConfigById(id string) (snmpCnf *SnmpConfDao, err error)
	UpdateSnmpConfig(snmpCnf *SnmpConfDao) (newSnmpCnf *SnmpConfDao, err error)
	UpdateSnmpCredentials(id string, credential string) (err error)
	ImportSnmpConfig(snmpCnf []*SnmpConfDao) (err error)
}

type SmtpDAOProv interface {
	GetSmtpConfig() (smtpCnonf *SmtpConfDAO, err error)
	InsertSmtpConfig(smtpCnonf *SmtpConfDAO) (addedSmtpCnonf *SmtpConfDAO, err error)
	UpdateSmtpConfig(smtpCnonf *SmtpConfDAO) (updatedSmtpConf *SmtpConfDAO, err error)
	RemoveSMTPConfigs() bool
	// GetGmailConfigStatus() (GmailConfig, error)
	// AddGmailConfig(emailId string, credentials string) bool
	// GetGmailConfig(emailId string) (gc GmailConfig)
	// SetGmailAuthToken(emailId string, token string, authCode string) bool
	// PurgeGmailConfig() bool
}

type DiscoveryDAOProv interface {
	GetAllDiscoveryConfigs() (disConfList []*models.EntityDiscoveryConfig, err error)
	GetAllDiscoveryConfigsWithCred() (disConfList []*models.EntityDiscoveryConfig, err error)
	InsertDiscoveryConfig(disConf *models.EntityDiscoveryConfig) (disConfList []*models.EntityDiscoveryConfig, err error)
	UpdateDiscoveryConfig(disConf *models.EntityDiscoveryConfig) (newDisConf *models.EntityDiscoveryConfig, err error)
	GetDiscoveryConfigById(id string) (newDisConf *models.EntityDiscoveryConfig, err error)
	DeleteDiscoveryConfig(id string) error
	GetDiscoveryCredentialsById(id string) (DisCred *models.EntityDiscoveryCredential, err error)
	// UpdateDiscoveryCredentials(disConf models.EntityDiscoveryCredential) (newDisConf *models.EntityDiscoveryConfig, err error)
}

type UrlDAOProv interface {
	GetAllUrlConfigs() (urlConfList []*models.EntityUrlConfig, err error)
	GetAllUrlConfigsWithCred() (urlConfList []*models.EntityUrlConfig, err error)
	GetUrlConfigById(id string) (urlConf *models.EntityUrlConfig, err error)
	GetUrlConfigByIdWithCred(id string) (urlConf *models.EntityUrlConfig, err error)
	InsertConfig(urlConf models.EntityUrlConfig) (err error)
	UpdateUrlConfig(urlConf models.EntityUrlConfig) (err error)
	DeleteUrlConfig(id string) (err error)
	ImportUrlConfig(urlConfigs []models.EntityUrlConfig) (err error)
	GetUrlConfigCountByProfileAndURL(profile, ip string) (count int64, err error)
	GetUrlConfigCountByProfileAndURLwithId(profile, ip, id string) (count int64, err error)
	GetAllUrlConfigsURLForProfile(profile string) (urlConfList []string, err error)
}

var NewHostDao = func() HostDAOProv {
	return &EntityConfigDAO{
		engine: entityConfigs.Ecs.Engine,
		log:    log.New("Host Config DAO"),
	}
}

var NewSnmpDao = func() SnmpDAOProv {
	return &EntityConfigDAO{
		engine: entityConfigs.Ecs.Engine,
		log:    log.New("SNMP Config DAO"),
	}
}

var NewSmtpDao = func() SmtpDAOProv {
	return &EntityConfigDAO{
		engine: entityConfigs.Ecs.Engine,
		log:    log.New("SMTP Config DAO"),
	}
}

var NewDiscoveryDao = func() DiscoveryDAOProv {
	return &EntityConfigDAO{
		engine: entityConfigs.Ecs.Engine,
		log:    log.New("Discovery Config DAO"),
	}
}

var NewUrlDao = func() UrlDAOProv {
	return &EntityConfigDAO{
		engine: entityConfigs.Ecs.Engine,
		log:    log.New("Url Config DAO"),
	}
}
