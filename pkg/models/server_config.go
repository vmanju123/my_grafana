package models

import (
	"time"
)

type EntityHostConfig struct {
	Id                    string `json:"id"`
	Name                  string `json:"name"`
	Protocol              string `json:"protocol"`
	Hostname              string `json:"hostname"`
	AliasName             string `json:"alias_name"` // Groupname for NCM
	Accessport            string `json:"accessport"`
	Credentials           string `json:"credentials"`
	HasKeyfile            bool   `json:"has_keyfile"`
	FileName              string `json:"file_name"`
	FileId                int    `json:"file_id"`
	HostUsername          string `json:"host_username"`
	HostDomain            string `json:"host_domain"`
	HostSensorName        string `json:"host_sensor_name"`
	DateCreated           string `json:"date_created"`
	DateModified          string `json:"date_modified"`
	Version               string `json:"version"`
	PollingInterval       int    `json:"polling_interval"`
	PollingIntervalString string `json:"polling_interval_string"`
	Description           string `json:"description"`
	NcmSecretPassword     string `json:"ncm_secret_password"`
	NcmPlatform           string `json:"ncm_platform"`
}

type HostConfigCsv struct {
	Protocol              string `csv:"protocol"`
	Hostname              string `csv:"ip"`
	AliasName             string `csv:"alias_name"`
	SensorName            string `csv:"sensor_id"`
	Accessport            string `csv:"accessport"`
	Username              string `csv:"username"`
	Password              string `csv:"password"`
	Domain                string `csv:"domain(opt)"`
	HasKeyfile            bool   `csv:"has_keyfile"`
	KeyfilePath           string `csv:"keyfile_path"`
	Description           string `csv:"description"`
	PollingIntervalString string `csv:"polling_interval(minutes)"`
	// PollingInterval       int    `csv:"polling_interval(minutes)"`
}

type EntityBlacklist struct {
	Id           int       `json:"id"`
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

type EntityFileDetails struct {
	Id           int       `json:"id"`
	Filename     string    `json:"filename"`
	Filetype     string    `json:"filetype"`
	Entity       string    `json:"entity"`
	Count        int       `json:"count"`
	Success      int       `json:"success"`
	Invalid      int       `json:"invalid"`
	DateUploaded time.Time `json:"date_uploaded"`
}

type ChangePassword struct {
	OldPassword string `json:"oldpassword" binding:"Required"`
	NewPassword string `json:"newpassword" binding:"Required"`
}

type EntitySnmpConfig struct {
	Id                     string `json:"id"`
	Version                string `json:"version"`
	Hostname               string `json:"hostname"`
	AliasName              string `json:"alias_name"`
	Accessport             string `json:"accessport"`
	TrapPort               int    `json:"trap_port"`
	Community              string `json:"community"`
	UserName               string `json:"user_name"`
	Context                string `json:"context"`
	AuthenticationProtocol string `json:"authentication_protocol"`
	AuthenticationPassword string `json:"authentication_password"`
	EncryptionProtocol     string `json:"encryption_protocol"`
	EncryptionPassword     string `json:"encryption_password"`
	SensorName             string `json:"sensor_name"`
	Timeout                int    `json:"timeout"`
	Retries                int    `json:"retries"`
	PollingInterval        int    `json:"polling_interval"`
	Profile                string `json:"profile"`
	Description            string `json:"description"`
	PollingIntervalString  string `json:"polling_interval_string"`
}

type EntitySnmpConfigCSV struct {
	// Id                     string `csv:"id"`
	Version                string `csv:"version"`
	Hostname               string `csv:"hostname,device_ip"`
	AliasName              string `csv:"alias_name"`
	Accessport             string `csv:"accessport"`
	TrapPort               int    `csv:"trap_port"`
	Community              string `csv:"community"`
	UserName               string `csv:"user_name"`
	Context                string `csv:"context"`
	AuthenticationProtocol string `csv:"authentication_protocol"`
	AuthenticationPassword string `csv:"authentication_password"`
	EncryptionProtocol     string `csv:"encryption_protocol"`
	EncryptionPassword     string `csv:"encryption_password"`
	SensorName             string `csv:"sensor_name"`
	Timeout                int    `csv:"timeout"`
	Retries                int    `csv:"retries"`
	// PollingInterval        int    `csv:"polling_interval" binding:"Required"`
	Profile               string `csv:"profile"`
	Description           string `csv:"description"`
	PollingIntervalString string `csv:"polling_interval(minutes)"`
}

type SnmpPasswordConfig struct {
	OldPassword string `json:"oldpassword" binding:"Required"`
	NewPassword string `json:"newpassword" binding:"Required"`
	Protocol    string `json:"protocol" binding:"Required"`
}

type EntitySmtpConfig struct {
	Id             string `json:"id"`       //
	Hostname       string `json:"hostname"` //
	Status         bool   `json:"status"`   //
	Email          string `json:"email"`    //
	Password       string `json:"password"` //
	CertFile       string `json:"cert_file"`
	KeyFile        string `json:"key_file"`
	SkipVerify     *bool  `json:"skip_verify"`
	FromName       string `json:"from_name"` //
	EhloIdentity   string `json:"ehlo_identity"`
	StartTlsPolicy string `json:"start_tls_policy"`
	CertFileName   string `json:"cert_file_name"`
	KeyFileName    string `json:"key_file_name"`
	Username       string `json:"username"`
	// ServiceProvider string `json:"service_provider"`
}

type EntityDiscoveryConfig struct {
	Id                         string `json:"id"`
	SensorName                 string `json:"sensor_name" binding:"Required"`
	Subnets                    string `json:"subnets" binding:"Required"`
	DiscoveryType              string `json:"discovery_type" binding:"Required"`
	Protocol                   *bool  `json:"protocol"`
	TopPorts                   int    `json:"top_ports"`
	DnsResolve                 *bool  `json:"dns_resolve" binding:"required"`
	DnsServerip                string `json:"dns_serverip"`
	HostTimeoutValue           int    `json:"host_timeout_value" binding:"Required"`
	Schedule                   string `json:"schedule" binding:"Required"`
	Instrumentation            string `json:"instrumentation"`
	HostUsername               string `json:"host_username"` // deprecated
	HostPassword               string `json:"host_password"` // deprecated
	SnmpCommunity              string `json:"snmp_community"`
	PollingInterval            int    `json:"polling_interval"`
	WmiUsername                string `json:"wmi_username"`
	WmiPassword                string `json:"wmi_password"`
	SshUsername                string `json:"ssh_username"`
	SshPassword                string `json:"ssh_password"`
	SnmpVersion                string `json:"snmp_version"`
	SnmpUserName               string `json:"snmp_user_name"`
	SnmpContext                string `json:"snmp_context"`
	SnmpAuthenticationProtocol string `json:"snmp_authentication_protocol"`
	SnmpAuthenticationPassword string `json:"snmp_authentication_password"`
	SnmpEncryptionProtocol     string `json:"snmp_encryption_protocol"`
	SnmpEncryptionPassword     string `json:"snmp_encryption_password"`
	PollingIntervalString      string `json:"polling_interval_string"`
	// PollingIntervalString      string `json:"polling_interval_string"`
}

type EntityUrlConfig struct {
	Id                 string `csv:"id" json:"id"`
	SensorName         string `csv:"sensor_name" json:"sensorName" binding:"Required"`
	Profile            string `csv:"profile" json:"profile" binding:"Required"`
	Url                string `csv:"url" json:"url" binding:"Required"`
	IsTlsVerified      *bool  `csv:"is_tls_verified" json:"isTlsVerified"`
	Frequency          int    `json:"frequency"`
	Username           string `csv:"username" json:"username"`
	Password           string `csv:"password" json:"password"`
	WebWhitelistStatus string `csv:"web_whitelist_status" json:"webWhitelistStatus"`
	ServiceName        string `csv:"service_name" json:"service_name"`
	HttpMethod         string `csv:"http_method" json:"http_method"`
	RequestBody        string `csv:"request_body" json:"request_body"`
	ContentType        string `csv:"content_type" json:"content_type"`
	// DnsServer     string `json:"dnsServer"`
	FrequencyString   string `csv:"frequency" json:"frequency_string"`
	ConnectionTimeout int    `csv:"connection_timeout" json:"connection_timeout"`
}

type EntityDiscoveryCredential struct {
	Id                         string `json:"id" binding:"Required"`
	Instrumentation            string `json:"instrumentation" binding:"Required"`
	HostUsername               string `json:"host_username"` // deprecated
	HostPassword               string `json:"host_password"` // deprecated
	WmiUsername                string `json:"wmi_username"`
	WmiPassword                string `json:"wmi_password"`
	SshUsername                string `json:"ssh_username"`
	SshPassword                string `json:"ssh_password"`
	OldHostPassword            string `json:"old_host_password"`
	OldWmiPassword             string `json:"old_wmi_password"`
	OldSshPassword             string `json:"old_ssh_password"`
	SnmpCommunity              string `json:"snmp_community"`
	SnmpAuthenticationPassword string `json:"snmp_authentication_password"`
	SnmpEncryptionPassword     string `json:"snmp_encryption_password"`
}

// type EntityNcm struct {
// 	Id                   string `json:"id"`
// 	DeviceIp             string `json:"device_ip"`
// 	DeviceUsername       string `json:"device_username"`
// 	DevicePassword       string `json:"device_password"`
// 	DeviceSecretPassowrd string `json:"device_secret_password"`
// 	DeviceProtocol       string `json:"device_protocol"`
// 	DeviceGroup          string `json:"device_group"`
// 	DevicePort           string `json:"device_port"`
// 	Platform             string `json:"platform"`
// }

type Entity struct {
	DisplayName string   `json:"displayname"`
	SensorNames []string `json:"sensornames"`
}

type EntityList struct {
	Entities []Entity `json:"entities"`
}
