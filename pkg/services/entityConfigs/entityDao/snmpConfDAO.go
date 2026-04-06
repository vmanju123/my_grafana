package entityDao

import (
	"errors"
	"strconv"
	"time"
)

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

type EntitySnmpConfig struct {
	Id              string
	Version         string
	Hostname        string
	AliasName       string
	Accessport      string
	TrapPort        int
	Credentials     string
	SensorName      string
	SensorId        int
	Community       string
	PollingInterval int
	Profile         string
	// UserName               string
	// Context string
	// AuthenticationProtocol string
	// AuthenticationPassword string
	// EncryptionProtocol     string
	// EncryptionPassword     string
	Timeout               int
	Retries               int
	DateCreated           string
	DateModified          string
	Description           string
	PollingIntervalString string
}

// todo: remove v_ for description as it is compatble and add function to modify existing tables
func (ec *EntityConfigDAO) GetSnmpConfig() (snmpCnfs []*SnmpConfDao, err error) {
	// if setting.DbType == "postgres" {
	// 	err = ec.engine.SQL(`SELECT     id,
	// 									version,
	// 									hostname,
	// 									alias_name,
	// 									accessport,
	// 									trap_port,
	// 									credentials,
	// 									sensor_name,
	// 									sensor_id,
	// 									community,
	// 									timeout,
	// 									retries,
	// 									polling_interval,
	// 									profile,
	// 									description AS description
	// 							FROM    entity_snmp_config`).Find(&snmpCnfs)
	// } else {
	err = ec.engine.SQL(`SELECT     id,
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
	// }
	if err != nil {
		ec.log.Error("unable to get snmp configurations from table", "GetSnmpConfig", err)
		return
	}
	return
}

func (ec *EntityConfigDAO) GetSnmpConfigById(id string) (snmpCnf *SnmpConfDao, err error) {
	var snmpCnfList []*SnmpConfDao
	// if setting.DbType == "postgres" {
	// 	err = ec.engine.SQL(`SELECT     id,
	// 									version,
	// 									hostname,
	// 									alias_name,
	// 									accessport,
	// 									trap_port,
	// 									credentials,
	// 									sensor_name,
	// 									sensor_id,
	// 									community,
	// 									timeout,
	// 									retries,
	// 									polling_interval,
	// 									profile,
	// 									description AS description
	// 							FROM    entity_snmp_config
	// 							WHERE   id = ?;`, id).Find(&snmpCnfList)
	// } else {
	err = ec.engine.SQL(`SELECT     id,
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
                            FROM    entity_snmp_config
                            WHERE   id = ?;`, id).Find(&snmpCnfList)
	// }
	if err != nil {
		ec.log.Error("unable to get snmp configuration from table", "GetSnmpConfigById", err)
		return
	}
	if len(snmpCnfList) > 0 {
		return snmpCnfList[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) InsertSnmpConfig(snmpCnf *SnmpConfDao) (newSnmpConfList []*SnmpConfDao, err error) {
	// if setting.DbType == "postgres" {
	// 	_, err = ec.engine.Exec(`INSERT INTO entity_snmp_config
	//                         (
	//                             id,
	//                             version,
	//                             hostname,
	//                             alias_name,
	//                             accessport,
	//                             trap_port,
	//                             credentials,
	//                             sensor_name,
	//                             sensor_id,
	//                             community,
	//                             date_created,
	//                             date_modified,
	// 							polling_interval,
	// 							profile,
	// 							description
	//                         )
	//                         VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
	// 		snmpCnf.Id,
	// 		snmpCnf.Version,
	// 		snmpCnf.Hostname,
	// 		snmpCnf.AliasName,
	// 		snmpCnf.Accessport,
	// 		snmpCnf.TrapPort,
	// 		snmpCnf.Credentials,
	// 		snmpCnf.SensorName,
	// 		snmpCnf.SensorId,
	// 		snmpCnf.Community,
	// 		// snmpCnf.Timeout,
	// 		// snmpCnf.Retries,
	// 		time.Now().Unix(),
	// 		"",
	// 		snmpCnf.PollingInterval,
	// 		snmpCnf.Profile,
	// 		snmpCnf.Description,
	// 	)
	// } else {
	_, err = ec.engine.Exec(`INSERT INTO entity_snmp_config
                            (
                                id,
                                version,
                                hostname,
                                alias_name,
                                accessport,
                                trap_port,
                                credentials,
                                sensor_name,
                                sensor_id,
                                community,
                                date_created,
                                date_modified,
                                polling_interval,
                                profile,
                                description,
								polling_interval_string
                            )
                            VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		snmpCnf.Id,
		snmpCnf.Version,
		snmpCnf.Hostname,
		snmpCnf.AliasName,
		snmpCnf.Accessport,
		snmpCnf.TrapPort,
		snmpCnf.Credentials,
		snmpCnf.SensorName,
		snmpCnf.SensorId,
		snmpCnf.Community,
		// snmpCnf.Timeout,
		// snmpCnf.Retries,
		time.Now().Unix(),
		"",
		snmpCnf.PollingInterval,
		snmpCnf.Profile,
		snmpCnf.Description,
		snmpCnf.PollingIntervalString,
	)
	// }
	if err != nil {
		ec.log.Error("unable to insert Snmp configuration", "InsertSnmpConfig", err)
		return
	}
	newSnmpConfList, err = ec.GetSnmpConfig()
	return
}
func (ec *EntityConfigDAO) UpdateSnmpConfig(snmpCnf *SnmpConfDao) (newSnmpCnf *SnmpConfDao, err error) {
	// if setting.DbType == "postgres" {
	// 	_, err = ec.engine.Exec(`UPDATE entity_snmp_config
	//                             SET version          = ?,
	//                                 hostname         = ?,
	//                                 alias_name       = ?,
	//                                 accessport       = ?,
	//                                 trap_port        = ?,
	//                                 credentials      = ?,
	//                                 sensor_name      = ?,
	//                                 sensor_id        = ?,
	//                                 community        = ?,
	//                                 date_modified    = ?,
	// 								polling_interval = ?,
	// 								profile 		 = ?,
	// 								description	 = ?
	//                           WHERE id            = ?;`,
	// 		snmpCnf.Version,
	// 		snmpCnf.Hostname,
	// 		snmpCnf.AliasName,
	// 		snmpCnf.Accessport,
	// 		snmpCnf.TrapPort,
	// 		snmpCnf.Credentials,
	// 		snmpCnf.SensorName,
	// 		snmpCnf.SensorId,
	// 		snmpCnf.Community,
	// 		// snmpCnf.Timeout,
	// 		// snmpCnf.Retries,
	// 		time.Now().Unix(),
	// 		snmpCnf.PollingInterval,
	// 		snmpCnf.Profile,
	// 		snmpCnf.Description,
	// 		snmpCnf.Id,
	// 	)
	// } else {
	_, err = ec.engine.Exec(`UPDATE entity_snmp_config
                                SET version          = ?,
                                    hostname         = ?,
                                    alias_name       = ?,
                                    accessport       = ?,
                                    trap_port        = ?,
                                    credentials      = ?,
                                    sensor_name      = ?,
                                    sensor_id        = ?,
                                    community        = ?,
                                    date_modified    = ?,
                                    polling_interval = ?,
                                    profile          = ?,
                                    description      = ?,
									polling_interval_string = ?
                              WHERE id               = ?;`,
		snmpCnf.Version,
		snmpCnf.Hostname,
		snmpCnf.AliasName,
		snmpCnf.Accessport,
		snmpCnf.TrapPort,
		snmpCnf.Credentials,
		snmpCnf.SensorName,
		snmpCnf.SensorId,
		snmpCnf.Community,
		// snmpCnf.Timeout,
		// snmpCnf.Retries,
		time.Now().Unix(),
		snmpCnf.PollingInterval,
		snmpCnf.Profile,
		snmpCnf.Description,
		snmpCnf.PollingIntervalString,
		snmpCnf.Id,
	)
	// }
	if err != nil {
		ec.log.Error("unable to update snmp configuration table", "UpdateSnmpConfig", err)
		return
	}
	newSnmpCnf, err = ec.GetSnmpConfigById(snmpCnf.Id)
	return
}

func (ec *EntityConfigDAO) UpdateSnmpCredentials(id string, credential string) (err error) {
	_, err = ec.engine.Exec(`UPDATE entity_snmp_config
                                SET credentials  = ?
                              WHERE         id   = ?;`,
		credential,
		id,
	)
	if err != nil {
		ec.log.Error("unable to update host password", "", err)
	}
	return
}

func (ec *EntityConfigDAO) DeleteSnmpConfig(id string) error {
	_, err1 := ec.engine.Exec("DELETE FROM entity_snmp_config WHERE id = ?;", id)
	if err1 != nil {
		ec.log.Error("unable to delete snmp configuration", "DeleteSnmpConfig", err1)
	}
	return err1
}

func (ec *EntityConfigDAO) ImportSnmpConfig(snmpCnf []*SnmpConfDao) (err error) {
	var snmpCnfArr []*EntitySnmpConfig
	// todo: check description when merging batch insert
	// if setting.DbType == "postgres" {
	// 	for _, sConf := range snmpCnf {
	// 		_, err = ec.engine.Exec(`INSERT INTO entity_snmp_config
	// 		(
	// 			id,
	// 			version,
	// 			hostname,
	// 			alias_name,
	// 			accessport,
	// 			trap_port,
	// 			credentials,
	// 			sensor_name,
	// 			sensor_id,
	// 			community,
	// 			timeout,
	// 			retries,
	// 			date_created,
	// 			date_modified,
	// 			polling_interval,
	// 			profile,
	// 			description
	// 		)
	// 		VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
	// 			sConf.Id,
	// 			sConf.Version,
	// 			sConf.Hostname,
	// 			sConf.AliasName,
	// 			sConf.Accessport,
	// 			sConf.TrapPort,
	// 			sConf.Credentials,
	// 			sConf.SensorName,
	// 			sConf.SensorId,
	// 			sConf.Community,
	// 			sConf.Timeout,
	// 			sConf.Retries,
	// 			time.Now().Unix(),
	// 			"",
	// 			sConf.PollingInterval,
	// 			sConf.Profile,
	// 			sConf.Description,
	// 		)
	// 	}

	// } else {
	for _, v := range snmpCnf {
		temp := strconv.Itoa(int(time.Now().Unix()))
		snmpCnfArr = append(snmpCnfArr, &EntitySnmpConfig{
			Id:                    v.Id,
			Version:               v.Version,
			Hostname:              v.Hostname,
			AliasName:             v.AliasName,
			Accessport:            v.Accessport,
			TrapPort:              v.TrapPort,
			Credentials:           v.Credentials,
			SensorName:            v.SensorName,
			SensorId:              v.SensorId,
			Community:             v.Community,
			PollingInterval:       v.PollingInterval,
			PollingIntervalString: v.PollingIntervalString,
			Profile:               v.Profile,
			Timeout:               v.Timeout,
			Retries:               v.Retries,
			DateCreated:           temp,
			DateModified:          "",
			Description:           v.Description,
		})
	}
	// _, err = ec.engine.Insert(snmpCnfArr)
	batchSize := 50

	for i := 0; i < len(snmpCnfArr); i += batchSize {
		end := i + batchSize
		if end > len(snmpCnfArr) {
			end = len(snmpCnfArr)
		}

		batch := snmpCnfArr[i:end]
		_, err := ec.engine.Insert(&batch)
		if err != nil {
			ec.log.Error("unable to insert into snmp configuration table", "ImportSnmpConfig", err)
			return err
		}
		// fmt.Printf("%d hosts inserted\n", affected)
	}
	// _, err = ec.engine.Insert(snmpCnfArr)
	// if err != nil {
	//     ec.log.Error("unable to insert server configuration table", "error", err)
	//     return err
	// }
	if err != nil {
		ec.log.Error("unable to insert  into snmp configuration table", "error", err)
		return err
	}
	return
}
