package entityDao

import (
	"errors"

	"github.com/grafana/grafana/pkg/models"
)

func (ec *EntityConfigDAO) GetAllDiscoveryConfigs() (disConfList []*models.EntityDiscoveryConfig, err error) {
	err = ec.engine.SQL(`SELECT id,
                                sensor_name,
                                subnets,
                                discovery_type,
                                protocol,
                                top_ports,
                                dns_resolve,
                                dns_serverip,
                                host_timeout_value,
                                instrumentation,
                                snmp_version,
                                polling_interval,
                                polling_interval_string,
                                schedule  
                        FROM    entity_discovery_v1;`).Find(&disConfList)
	if err != nil {
		ec.log.Error("unable to get discovery configurations from table", "GetAllDiscoveryConfigs", err)
	}
	return
}

func (ec *EntityConfigDAO) GetAllDiscoveryConfigsWithCred() (disConfList []*models.EntityDiscoveryConfig, err error) {
	err = ec.engine.SQL(`SELECT id,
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
                                snmp_user_name,
                                snmp_context,
                                snmp_authentication_protocol,
                                snmp_authentication_password,
                                snmp_encryption_protocol,
                                snmp_encryption_password,
                                snmp_version,
                                snmp_community,
                                polling_interval,
                                polling_interval_string,
                                schedule
                        FROM    entity_discovery_v1;`).Find(&disConfList)
	if err != nil {
		ec.log.Error("unable to get discovery configurations from table", "GetAllDiscoveryConfigs", err)
	}
	return
}

func (ec *EntityConfigDAO) InsertDiscoveryConfig(disConf *models.EntityDiscoveryConfig) (disConfList []*models.EntityDiscoveryConfig, err error) {
	_, err = ec.engine.Exec(`INSERT INTO entity_discovery_v1
                            (
                                id,
                                sensor_name,
                                subnets,
                                discovery_type,
                                protocol,
                                top_ports,
                                dns_resolve,
                                dns_serverip,
                                host_timeout_value,
                                instrumentation,
                                ssh_username,
                                ssh_password,
                                wmi_username,
                                wmi_password,
                                snmp_community,
                                polling_interval,
                                polling_interval_string,
                                schedule,
                                snmp_version,              
                                snmp_user_name,
                                snmp_context,
                                snmp_authentication_protocol,
                                snmp_authentication_password,
                                snmp_encryption_protocol,
                                snmp_encryption_password
                            )
                            VALUES  (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		disConf.Id,
		disConf.SensorName,
		disConf.Subnets,
		disConf.DiscoveryType,
		disConf.Protocol,
		disConf.TopPorts,
		disConf.DnsResolve,
		disConf.DnsServerip,
		disConf.HostTimeoutValue,
		disConf.Instrumentation,
		disConf.SshUsername,
		disConf.SshPassword,
		disConf.WmiUsername,
		disConf.WmiPassword,
		disConf.SnmpCommunity,
		disConf.PollingInterval,
		disConf.PollingIntervalString,
		disConf.Schedule,
		disConf.SnmpVersion,
		disConf.SnmpUserName,
		disConf.SnmpContext,
		disConf.SnmpAuthenticationProtocol,
		disConf.SnmpAuthenticationPassword,
		disConf.SnmpEncryptionProtocol,
		disConf.SnmpEncryptionPassword,
	)
	if err != nil {
		ec.log.Error("unable to insert discovery configuration", "InsertDiscoveryConfig", err)
		return
	}
	disConfList, err = ec.GetAllDiscoveryConfigs()
	return
}

func (ec *EntityConfigDAO) UpdateDiscoveryConfig(disConf *models.EntityDiscoveryConfig) (newDisConf *models.EntityDiscoveryConfig, err error) {
	// fmt.Println("UpdateSnmpConfig", snmpCnf)
	_, err = ec.engine.Exec(`UPDATE entity_discovery_v1
                                SET sensor_name                  = ?,
                                    subnets                      = ?,
                                    discovery_type               = ?,
                                    protocol                     = ?,
                                    top_ports                    = ?,
                                    dns_resolve                  = ?,
                                    dns_serverip                 = ?,
                                    host_timeout_value           = ?,
                                    instrumentation              = ?,
									ssh_username                 = ?,
                                    ssh_password                 = ?,
                                    wmi_username                 = ?,
                                    wmi_password                 = ?,
                                    snmp_community               = ?,
                                    polling_interval             = ?,
                                    polling_interval_string      = ?,
                                    schedule                     = ?,
                                    snmp_version                 = ?,     
                                    snmp_user_name               = ?,     
                                    snmp_context                 = ?, 
                                    snmp_authentication_protocol = ?,
                                    snmp_authentication_password = ?,
                                    snmp_encryption_protocol     = ?,
                                    snmp_encryption_password     = ?
                              WHERE id                           = ?;`,
		disConf.SensorName,
		disConf.Subnets,
		disConf.DiscoveryType,
		disConf.Protocol,
		disConf.TopPorts,
		disConf.DnsResolve,
		disConf.DnsServerip,
		disConf.HostTimeoutValue,
		disConf.Instrumentation,
		disConf.SshUsername,
		disConf.SshPassword,
		disConf.WmiUsername,
		disConf.WmiPassword,
		disConf.SnmpCommunity,
		disConf.PollingInterval,
		disConf.PollingIntervalString,
		disConf.Schedule,
		disConf.SnmpVersion,
		disConf.SnmpUserName,
		disConf.SnmpContext,
		disConf.SnmpAuthenticationProtocol,
		disConf.SnmpAuthenticationPassword,
		disConf.SnmpEncryptionProtocol,
		disConf.SnmpEncryptionPassword,
		disConf.Id,
	)
	if err != nil {
		ec.log.Error("unable to update discovery configuration table", "UpdateDiscoveryConfig", err)
		return
	}
	newDisConf, err = ec.GetDiscoveryConfigById(disConf.Id)
	return
}

func (ec *EntityConfigDAO) GetDiscoveryConfigById(id string) (newDisConf *models.EntityDiscoveryConfig, err error) {
	var disCnfList []*models.EntityDiscoveryConfig
	err = ec.engine.SQL(`SELECT     id,
                                    sensor_name,
                                    subnets,
                                    discovery_type,
                                    protocol,
                                    top_ports,
                                    dns_resolve,
                                    dns_serverip,
                                    host_timeout_value,
                                    instrumentation,
                                    ssh_username,
                                    wmi_username,
                                    snmp_community,
                                    polling_interval,
                                    polling_interval_string,
                                    schedule,
									snmp_version,
									snmp_user_name,
									snmp_context,
									snmp_authentication_protocol,
									snmp_encryption_protocol
                            FROM    entity_discovery_v1
                            WHERE   id = ?;`, id).Find(&disCnfList)
	if err != nil {
		ec.log.Error("unable to get discovery configuration from table", "GetDiscoveryConfigById", err)
		return
	}
	if len(disCnfList) > 0 {
		return disCnfList[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) GetDiscoveryCredentialsById(id string) (DisCred *models.EntityDiscoveryCredential, err error) {
	var disCnfList []*models.EntityDiscoveryCredential
	err = ec.engine.SQL(`SELECT instrumentation,
                                host_username,
                                host_password,
                                wmi_username,
                                wmi_password,
                                ssh_username,
                                ssh_password
                          FROM  entity_discovery_v1
                          WHERE  id = ?;`, id).Find(&disCnfList)
	if err != nil {
		ec.log.Error("unable to get discovery configurations from table", "GetDiscoveryCredentialsById", err)
	}
	if len(disCnfList) > 0 {
		return disCnfList[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

// func (ec *EntityConfigDAO) UpdateDiscoveryCredentials(disConf models.EntityDiscoveryCredential) (newDisConf *models.EntityDiscoveryConfig, err error) {
// 	// fmt.Println("UpdateSnmpConfig", snmpCnf)
// 	_, err = ec.engine.Exec(`UPDATE entity_discovery_v1
//                                 SET instrumentation  = ?,
//                                     host_username    = ?,
//                                     host_password    = ?,
//                                     ssh_username     = ?,
//                                     ssh_password     = ?,
//                                     wmi_username     = ?,
//                                     wmi_password     = ?,
//                                     snmp_community   = ?
//                               WHERE id               = ?;`,

// 		disConf.Instrumentation,
// 		disConf.HostUsername,
// 		disConf.HostPassword,
// 		disConf.SshUsername,
// 		disConf.SshPassword,
// 		disConf.WmiUsername,
// 		disConf.WmiPassword,
// 		disConf.SnmpCommunity,
// 		disConf.Id,
// 	)
// 	if err != nil {
// 		ec.log.Error("unable to update discovery configuration table", "UpdateDiscoveryConfig", err)
// 		return
// 	}
// 	newDisConf, err = ec.GetDiscoveryConfigById(disConf.Id)
// 	return
// }

func (ec *EntityConfigDAO) DeleteDiscoveryConfig(id string) error {
	_, err1 := ec.engine.Exec("DELETE FROM entity_discovery_v1 WHERE id = ?;", id)
	if err1 != nil {
		ec.log.Error("unable to delete discovery configuration", "DeleteDiscoveryConfig", err1)
	}
	return err1
}
