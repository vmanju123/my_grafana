package entityDao

import (
	"errors"
	"time"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
)

type hostConfigBin struct {
	Version               string `json:"version"`
	Name                  string `json:"name"`
	Protocol              string `json:"protocol"`
	Hostname              string `json:"hostname"`
	Accessport            string `json:"accessport"`
	Credentials           string `json:"credentials"`
	Id                    string `json:"id"`
	HostSensorName        string `json:"host_sensor_name"`
	PollingInterval       int    `json:"polling_interval"`
	HasKeyfile            bool   `json:"has_keyfile"`
	FileName              string `json:"file_name"`
	AliasName             string `json:"alias_name"`
	Description           string `json:"description"`
	PollingIntervalString string `json:"polling_interval_string`
}

type NcmConfigBin struct {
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
	// PollingIntervalString string `json:"polling_interval_string`
}

type EntityBlacklist struct {
	Status       string    `json:"status"`
	Entity       string    `json:"entity"`
	CsvFilename  string    `json:"csv_filename"`
	CsvFileId    int       `json:"csv_file_id"`
	LineNo       int       `json:"line_no"`
	Hostname     string    `json:"hostname"`
	Domain       string    `json:"domain"`
	SensorName   string    `json:"sensor_name"`
	DateUploaded time.Time `json:"date_uploaded"`
	Version      string    `json:"version"`
	Description  string    `json:"description"`
}

// todo: remove separate DQL postgres if not needed
func (ec *EntityConfigDAO) GetHostConfig() (serverConf []*models.EntityHostConfig, err error) {
	err = ec.engine.SQL(`     SELECT    id,
                                        name,
                                        protocol,
                                        hostname,
                                        accessport,
                                        host_username,
                                        host_domain,
                                        host_sensor_name,
                                        polling_interval,
                                        has_keyfile,
                                        file_name,
                                        alias_name,
                                        description,
                                        ncm_platform,
										polling_interval_string
                                FROM    entity_host_config
                               WHERE    name = 'host' 
                                  OR    name = 'ncm-device';`).Find(&serverConf)
	if err != nil {
		ec.log.Error("unable to get server configurations from table", "getHostConfig", err)
		return
	}
	return
}

func (ec *EntityConfigDAO) GetHostConfigById(id string) (*models.EntityHostConfig, error) {
	var serverConf []*models.EntityHostConfig
	var err error
	err = ec.engine.SQL(`SELECT    id,
                                   name,
                                   protocol,
                                   hostname,
                                   accessport,
                                   host_username,
                                   host_domain,
                                   host_sensor_name,
                                   version,
                                   polling_interval,
                                   has_keyfile,
                                   file_name,
                                   alias_name,
                                   description,
                                   ncm_platform,
								   polling_interval_string
                            FROM   entity_host_config
                           WHERE   (name = 'host' OR name = 'ncm-device')
                             AND   id = ? ;`, id).Find(&serverConf)
	if err != nil {
		ec.log.Error("unable to get server configurations from table", "getHostConfigById:"+id, err)
		return nil, err
	}
	if len(serverConf) > 0 {
		return serverConf[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) GetHostCredById(id string) (credential, secret string, err error) {
	var serverConf []*models.EntityHostConfig
	err = ec.engine.SQL(` SELECT   credentials, 
                                   ncm_secret_password
                            FROM   entity_host_config
                           WHERE   (name = 'host' OR name = 'ncm-device')
                             AND   id = ? ;`, id).Find(&serverConf)
	if err != nil {
		ec.log.Error("unable to get server configurations from table", "GetHostCredById:"+id, err)
		return "", "", err
	}
	if len(serverConf) > 0 {
		return *&serverConf[0].Credentials, *&serverConf[0].NcmSecretPassword, nil
	}
	return
}

func (ec *EntityConfigDAO) GetHostForBin() (hostconf []*hostConfigBin, err error) {
	err = ec.engine.SQL(`SELECT     id,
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
		ec.log.Error("unable to get server configurations from table", "getHostForBin", err)
	}
	return
}
func (ec *EntityConfigDAO) GetNcmForBin() (hostconf []*NcmConfigBin, err error) {
	err = ec.engine.SQL(`SELECT     id,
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
                                    ncm_platform AS Platform,
									polling_interval_string
                            FROM    entity_host_config
                           WHERE    name = 'ncm-device';`).Find(&hostconf)

	if err != nil {
		ec.log.Error("unable to get server configurations from table", "GetNcmForBin", err)
	}
	return
}

func (ec *EntityConfigDAO) GetHostWithCredentialsById(id string) (*models.EntityHostConfig, error) {
	var err error
	var serverConf []*models.EntityHostConfig
	err = ec.engine.SQL(`SELECT         id,
                                        name,
                                        protocol,
                                        hostname,
                                        accessport,
                                        host_username,
                                        host_domain,
                                        host_sensor_name,
                                        credentials,
                                        version,
                                        polling_interval,
                                        has_keyfile,
                                        file_name,
                                        alias_name,
                                        description,
                                        ncm_platform,
                                        ncm_secret_password,
										polling_interval_string
                                FROM    entity_host_config
                               WHERE    (name = 'host' OR name = 'ncm-device')
                                 AND    id   = ? ;`, id).Find(&serverConf)
	if err != nil {
		ec.log.Error("unable to get server configurations from table", "getHostWithCredById:"+id, err)
		return nil, err
	}
	if len(serverConf) > 0 {
		return serverConf[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) InsertHostConfig(serverConf *models.EntityHostConfig) (newServerConfList []*models.EntityHostConfig, err error) {
	_, err = ec.engine.Exec(`INSERT INTO   entity_host_config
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
                                has_keyfile,
                                file_name,
                                alias_name,
                                description,
                                ncm_platform,
                                ncm_secret_password,
								polling_interval_string
                            )
                            VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		serverConf.Id,
		serverConf.Name,
		serverConf.Protocol,
		serverConf.Hostname,
		serverConf.Accessport,
		serverConf.Credentials,
		serverConf.HostUsername,
		serverConf.HostDomain,
		serverConf.HostSensorName,
		time.Now().Unix(),
		"",
		1,
		serverConf.PollingInterval,
		serverConf.HasKeyfile,
		serverConf.FileName,
		serverConf.AliasName,
		serverConf.Description,
		serverConf.NcmPlatform,
		serverConf.NcmSecretPassword,
		serverConf.PollingIntervalString,
	)
	if err != nil {
		ec.log.Error("unable to insert server configuration table", "", err)
		return
	}
	newServerConfList, err = ec.GetHostConfig()
	return
}

func (ec *EntityConfigDAO) UpdateHostConfig(serverConfig *models.EntityHostConfig) (newServerConfig *models.EntityHostConfig, err error) {
	_, err = ec.engine.Exec(`    UPDATE entity_host_config
                                    SET protocol            = ?,
                                        hostname            = ?,
                                        accessport          = ?,
                                        credentials         = ?,
                                        host_username       = ?,
                                        host_domain         = ?,
                                        host_sensor_name    = ?,
                                        date_modified       = ?,
                                        polling_interval    = ?,
                                        has_keyfile         = ?,
                                        file_name           = ?,
                                        alias_name          = ?,
                                        description         = ?,
                                        ncm_platform        = ?,
                                        ncm_secret_password = ?,
										polling_interval_string = ?
                                  WHERE (name = 'host' OR name = 'ncm-device')
                                    AND id   = ?;`,
		serverConfig.Protocol,
		serverConfig.Hostname,
		serverConfig.Accessport,
		serverConfig.Credentials,
		serverConfig.HostUsername,
		serverConfig.HostDomain,
		serverConfig.HostSensorName,
		time.Now().Unix(),
		serverConfig.PollingInterval,
		serverConfig.HasKeyfile,
		serverConfig.FileName,
		serverConfig.AliasName,
		serverConfig.Description,
		serverConfig.NcmPlatform,
		serverConfig.NcmSecretPassword,
		serverConfig.PollingIntervalString,
		serverConfig.Id,
	)
	if err != nil {
		ec.log.Error("unable to update host configuration table", "", err)
		return
	}
	newServerConfig, err = ec.GetHostConfigById(serverConfig.Id)
	return
}

func (ec *EntityConfigDAO) UpdatePassword(id string, credential string) (err error) {
	_, err = ec.engine.Exec(`UPDATE entity_host_config
                                SET credentials  = ?
                              WHERE (name = 'host' OR name = 'ncm-device')
                                AND id   = ?;`,
		credential,
		id,
	)
	if err != nil {
		ec.log.Error("unable to update host password", "", err)
	}
	return
}

func (ec *EntityConfigDAO) DeleteHostConfig(id string) error {
	_, err1 := ec.engine.Exec("DELETE FROM entity_host_config WHERE id = ?", id)
	if err1 != nil {
		ec.log.Error("unable to delete host configuration", "", err1)
	}
	return err1
}

func (ec *EntityConfigDAO) BulkUploadtHostConfig(hosts []*models.EntityHostConfig) (err error) {
	batchSize := 50

	for i := 0; i < len(hosts); i += batchSize {
		end := i + batchSize
		if end > len(hosts) {
			end = len(hosts)
		}

		batch := hosts[i:end]
		_, err := ec.engine.Insert(&batch)
		if err != nil {
			ec.log.Error("unable to insert into host configuration table", "BulkUploadtHostConfig", err)
			return err
		}
		// fmt.Printf("%d hosts inserted\n", affected)
	}
	// _, err = ec.engine.Insert(hosts)
	// if err != nil {
	//     ec.log.Error("unable to insert server configuration table", "", err)
	//     return
	// }
	return
}

func (ec *EntityConfigDAO) InsertBlacklistedHosts(hosts []*EntityBlacklist) (err error) {
	batchSize := 50

	for i := 0; i < len(hosts); i += batchSize {
		end := i + batchSize
		if end > len(hosts) {
			end = len(hosts)
		}

		batch := hosts[i:end]
		_, err := ec.engine.Insert(&batch)
		if err != nil {
			ec.log.Error("unable to insert into host configuration table", "BulkUploadtHostConfig", err)
			return err
		}
		// fmt.Printf("%d hosts inserted\n", affected)
	}
	// _, err = ec.engine.Insert(hosts)
	// if err != nil {
	//     ec.log.Error("unable to insert into blacklisted hosts configuration", "", err)
	// }
	return
}

func (ec *EntityConfigDAO) GetBlacklistedHosts() (blacklistedhosts []*models.EntityBlacklist, err error) {
	err = ec.engine.SQL("SELECT * FROM entity_blacklist ORDER BY date_uploaded desc;").Find(&blacklistedhosts)
	if err != nil {
		ec.log.Error("unable to get blacklisted host configurations from table", "GetBlacklistedHosts", err)
	}
	return
}

func (ec *EntityConfigDAO) UpdateBlacklistedHost() (blacklistedhost *models.EntityBlacklist, err error) {
	_, err = ec.engine.Update(blacklistedhost)
	if err != nil {
		ec.log.Error("unable to update blacklisted host configuration", "UpdateBlacklistedHost", err)
	}
	return
}

func (ec *EntityConfigDAO) DeleteBlacklistedHostConfig(id string) error {
	_, err1 := ec.engine.Exec("DELETE FROM entity_blacklist WHERE id = ? AND entity = 'host';", id)
	if err1 != nil {
		ec.log.Error("unable to delete blacklisted host configuration", "", err1)
	}
	return err1
}

func (ec *EntityConfigDAO) AddFileDetailsForBulkHost(fileDetails models.EntityFileDetails) (lastInsertId int64, err error) {
	if setting.DbType == "postgres" {
		var ids []int64
		err := ec.engine.SQL(`INSERT INTO entity_file_details
                                (
                                    filename,
                                    filetype,
                                    entity,
                                    date_uploaded
                                ) 
                                VALUES (?,?,?,?)
                                RETURNING id;
                                `,
			fileDetails.Filename,
			fileDetails.Filetype,
			fileDetails.Entity,
			time.Now().Unix(),
		).Find(&ids)
		if err != nil {
			ec.log.Error("unable to add file details to table:"+fileDetails.Filename, " AddFileDetailsForBulkHostpg", err)
			return 0, err
		}
		if len(ids) > 0 {
			lastInsertId = ids[0]
		} else {
			ec.log.Error("unable get last inserted id :"+fileDetails.Filename, " AddFileDetailsForBulkHostpg")
			return 0, err
		}
	} else {
		result, err := ec.engine.Exec(`INSERT INTO entity_file_details
                                (
                                    filename,
                                    filetype,
                                    entity,
                                    date_uploaded
                                ) 
                                VALUES (?,?,?,?);
                                `,
			fileDetails.Filename,
			fileDetails.Filetype,
			fileDetails.Entity,
			time.Now().Unix(),
		)
		if err != nil {
			ec.log.Error("unable to add file details to table:"+fileDetails.Filename, " AddFileDetailsForBulkHost", err)
			return 0, err
		}
		lastInsertId, err = result.LastInsertId()
		if err != nil {
			ec.log.Error("unable get last inserted id :"+fileDetails.Filename, " AddFileDetailsForBulkHost", err)
			return 0, err
		}
	}
	return
}

func (ec *EntityConfigDAO) UpdateFileDetailsCountForBulkHost(fileDetails models.EntityFileDetails) (err error) {
	_, err = ec.engine.Exec(`UPDATE entity_file_details
                                SET count    = ?,
                                    success  = ?,
                                    invalid  = ?
                              WHERE entity   = 'host'
                                AND id       = ?;`,
		fileDetails.Count,
		fileDetails.Success,
		fileDetails.Invalid,
		fileDetails.Id,
	)
	if err != nil {
		ec.log.Error("unable to update entity_file_details table:"+fileDetails.Filename, " UpdateFileDetailsCountForBulkHost", err)
	}
	return
}

func (ec *EntityConfigDAO) GetFileDetailsForBulkHost() (fileDetails []*models.EntityFileDetails, err error) {
	err = ec.engine.SQL(`SELECT * FROM entity_file_details ORDER BY date_uploaded desc;`).Find(&fileDetails)
	if err != nil {
		ec.log.Error("unable to get host file details from table", "GetFileDetailsForBulkHost", err)
	}
	return
}
