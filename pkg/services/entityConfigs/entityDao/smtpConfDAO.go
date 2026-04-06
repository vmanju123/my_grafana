package entityDao

import (
	"time"
)

type SmtpConfDAO struct {
	Id             string
	Hostname       string
	Username       string
	Credentials    string
	CertFile       string
	KeyFile        string
	SkipVerify     *bool
	EhloIdentity   string
	StartTlsPolicy string
}

type GmailConfig struct {
	GmailId     string
	Credentials string
	Authcode    string
	Token       string
	Status      bool
}

// func (ec *EntityConfigDAO) GetGmailConfigStatus() (GmailConfig, error) {
// 	var gcSlice []GmailConfig
// 	err := ec.engine.SQL("SELECT status, gmail_id FROM gmail_config LIMIT 1").Find(&gcSlice)
// 	if err != nil {
// 		ec.log.Error("unable to get gmail_config status from table", "GetGmailConfigStatus", err)
// 		return GmailConfig{}, err
// 	}
// 	if len(gcSlice) == 1 {
// 		return gcSlice[0], nil
// 	}
// 	return GmailConfig{}, nil
// }

// // func (ec *EntityConfigDAO) AddGmailConfig(emailId string, credentials string) bool {
// // 	ec.PurgeGmailConfig()
// // 	gmail_config := GmailConfig{
// // 		GmailId:     emailId,
// // 		Credentials: credentials,
// // 	}
// // 	_, err := ec.engine.Insert(gmail_config)
// // 	if err != nil {
// // 		ec.log.Error("unable to Add Gmail configurations", "AddGmailConfig", err)
// // 	}
// // 	return err == nil
// // }

// func (ec *EntityConfigDAO) GetGmailConfig(emailId string) (gc GmailConfig) {
// 	var gcSlice []GmailConfig
// 	err := ec.engine.SQL("SELECT * FROM gmail_config WHERE gmail_id = ?", emailId).Find(&gcSlice)
// 	if err != nil {
// 		ec.log.Error("unable to get Gmail configurations from table", err)
// 		return
// 	}
// 	if len(gcSlice) > 0 {
// 		return gcSlice[0]
// 	}
// 	return
// }

// func (ec *EntityConfigDAO) PurgeGmailConfig() bool {
// 	var gc1 []GmailConfig
// 	err := ec.engine.SQL("DELETE FROM gmail_config").Find(&gc1)
// 	if err != nil {
// 		ec.log.Error("unable to purge Gmail configuration from gmail_config table", err)
// 		return false
// 	}
// 	return true
// }

// func (ec *EntityConfigDAO) SetGmailAuthToken(emailId string, token string, authCode string) bool {
// 	_, err := ec.engine.Exec(`UPDATE  gmail_config
// 								 SET  authcode     = ? ,
// 									  token        = ? ,
// 									  status       = true
// 							   WHERE  gmail_id     = ?`,
// 		authCode,
// 		token,
// 		emailId,
// 	)
// 	if err != nil {
// 		ec.log.Error("unable to Update Gmail configuration from gmail_config table", "SetGmailAuthToken", err)
// 		return false
// 	}
// 	return err == nil
// }

func (ec *EntityConfigDAO) GetSmtpConfig() (smtpConf *SmtpConfDAO, err error) {
	var smtpCnonftemp []*SmtpConfDAO
	err = ec.engine.SQL(`SELECT id,
                                hostname,
                                credentials,
								alias_name   AS cert_file,
								description  AS key_file,
								has_keyfile  AS skip_verify,
								ncm_platform AS ehlo_identity,
								ncm_secret_password AS start_tls_policy,
								file_name    AS username
                        FROM    entity_host_config
                        WHERE   name = 'smtp';`).Find(&smtpCnonftemp)
	if err != nil {
		ec.log.Error("unable to get SMTP configurations from table", "GetSmtpConfig", err)
		return
	}
	if len(smtpCnonftemp) > 0 {
		smtpConf = smtpCnonftemp[0]
	}
	return
}

func (ec *EntityConfigDAO) InsertSmtpConfig(smtpCnonf *SmtpConfDAO) (addedSmtpCnonf *SmtpConfDAO, err error) {

	// storing smtp in host table
	//  cert_file  = alias_name
	//  key_file  = description
	//  skip_verify  =  has_keyfile
	//  ehlo_identity  = ncm_platform
	//  start_tls_policy  = ncm_secret_password
	_, err = ec.engine.Exec(`INSERT INTO entity_host_config
                            (
                                id,
                                name,
                                protocol,
                                hostname,
                                accessport,
                                credentials,
                                host_username,
                                host_domain,
                                host_sensor_name,
                                date_created,
                                date_modified,
                                version,
								polling_interval,
								alias_name,
								description,
								has_keyfile,
								ncm_platform,
								ncm_secret_password,
								file_name
                            )
                            VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		smtpCnonf.Id,
		"smtp",
		"",
		smtpCnonf.Hostname,
		"",
		smtpCnonf.Credentials,
		"",
		"",
		"",
		time.Now().Unix(),
		"",
		1,
		5,
		smtpCnonf.CertFile,
		smtpCnonf.KeyFile,
		smtpCnonf.SkipVerify,
		smtpCnonf.EhloIdentity,
		smtpCnonf.StartTlsPolicy,
		smtpCnonf.Username,
	)
	if err != nil {
		ec.log.Error("unable to insert SMTP configuration", "InsertSmtpConfig", err)
		return
	}
	addedSmtpCnonf, err = ec.GetSmtpConfig()
	return
}

func (ec *EntityConfigDAO) UpdateSmtpConfig(smtpCnonf *SmtpConfDAO) (updatedSmtpConf *SmtpConfDAO, err error) {
	// fmt.Println("UpdateSmtpConfig", smtpCnonf)
	_, err = ec.engine.Exec(`UPDATE entity_host_config
                                SET hostname         = ?,
                                    credentials      = ?,
                                    date_modified    = ?,
									alias_name       = ?,
							        description      = ?,
							        has_keyfile      = ?,
							        ncm_platform     = ?,
							        ncm_secret_password = ?,
									file_name        = ?
                              WHERE name = 'smtp';`,
		smtpCnonf.Hostname,
		smtpCnonf.Credentials,
		time.Now().Unix(),
		smtpCnonf.CertFile,
		smtpCnonf.KeyFile,
		smtpCnonf.SkipVerify,
		smtpCnonf.EhloIdentity,
		smtpCnonf.StartTlsPolicy,
		smtpCnonf.Username,
	)
	if err != nil {
		ec.log.Error("unable to update SMTP configuration in table", "UpdateSmtpConfig", err)
		return
	}
	updatedSmtpConf, err = ec.GetSmtpConfig()
	return
}

func (ec *EntityConfigDAO) RemoveSMTPConfigs() bool {
	var gc1 []GmailConfig
	err := ec.engine.SQL("DELETE FROM entity_host_config where name = 'smtp';").Find(&gc1)
	if err != nil {
		ec.log.Error("unable to delete SMTP configuration from entity_host_config table", "RemoveSMTPConfig", err)
		return false
	}
	return true
}
