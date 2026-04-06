import { DateTime } from '@grafana/data';

export interface Entity {
  displayname: string;
  sensornames: string[];
}

export interface EntityList {
  entities: Entity[];
}

export interface ServerConfig {
  id: string;
  name: string;
  protocol: string;
  hostname: string;
  alias_name: string;
  accessport: string;
  credentials: string;
  has_keyfile: boolean;
  file_name: string;
  host_username: string;
  host_domain: string;
  host_sensor_name: string;
  version: number;
  // polling_interval: number;
  polling_interval_string: string;
  description: string;
  ncm_secret_password: string;
  ncm_platform: string;
}

// export interface HostConfigCsv {
//   protocol: string;
//   ip: string;
//   alias_name: string;
//   sensor_id: string;
//   accessport: string;
//   username: string;
//   password: string;
//   domain: string;
//   has_keyfile: boolean;
//   file_path: string;
//   polling_interval: number;
// }

export interface HostConfigCsvFile {
  id: number;
  filename: string;
  filetype: string;
  entity: string;
  count: number;
  success: number;
  invalid: number;
  date_uploaded: Date;
}

export interface EntityBlacklist {
  id: number;
  status: string;
  entity: string;
  csv_filename: string;
  csvF_file_id: number;
  line_no: number;
  hostname: string;
  domain: string;
  sensor_name: string;
  date_uploaded: DateTime;
  version: string;
}

export interface HostConfig {
  username: string;
  password: string;
  domain: string;
  keyfile: string;
}

export interface RouterConfig {
  id: string;
  version: string;
  hostname: string;
  alias_name: string;
  accessport: string;
  trap_port: number;
  community: string;
  user_name: string;
  context: string;
  sensor_name: string;
  authentication_protocol: string;
  authentication_password: string;
  encryption_protocol: string;
  encryption_password: string;
  timeout: number;
  retries: number;
  polling_interval: number;
  polling_interval_string: string;
  profile: string;
  description: string;
}

export interface SmtpConfig {
  id: string;
  hostname: string;
  status: boolean;
  email: string;
  password: string;
  cert_file: string;
  key_file: string;
  skip_verify: boolean;
  from_name: string;
  ehlo_identity: string;
  start_tls_policy: string;
  gmailAPI: boolean;
  cert_file_name: string;
  key_file_name: string;
  username: string;
}

export interface GmailSmtpConfig {
  provider: string;
  gmailId: string;
}

export interface DiscoveryConfig {
  id: string;
  sensor_name: string;
  subnets: string;
  discovery_type: string;
  protocol: boolean;
  top_ports: number;
  dns_resolve: boolean;
  dns_serverip: string;
  instrumentation: string;
  host_username: string;
  host_password: string;
  ssh_username: string;
  ssh_password: string;
  wmi_username: string;
  wmi_password: string;
  snmp_community: string;
  polling_interval: number;
  polling_interval_string: string;
  host_timeout_value: number;
  schedule: string;
  snmp_version: string;
  snmp_user_name: string;
  snmp_context: string;
  snmp_authentication_protocol: string;
  snmp_authentication_password: string;
  snmp_encryption_protocol: string;
  snmp_encryption_password: string;
}

export interface UrlConfig {
  id: string;
  sensorName: string;
  profile: string;
  url: string;
  isTlsVerified: boolean;
  frequency: number;
  username: string;
  password: string;
  webWhitelistStatus: string;
  service_name: string;
  http_method: string;
  request_body: string;
  content_type: string;
  frequency_string: string;
  connection_timeout: number;
  // dnsServer: string;
}

export interface ServerMenuState {
  entities: EntityList;
  hasFetched: boolean;
}

export interface SelectedEntityState {
  entity: string;
}

export interface ServerConfigListState {
  serverConfigList: ServerConfig[];
  searchQuery: string;
  hasFetched: boolean;
}

export interface ServerConfigState {
  serverConfig: ServerConfig;
  hasFetched: boolean;
}

export interface RouterConfigListState {
  routerConfigList: RouterConfig[];
  searchQuery: string;
  hasFetched: boolean;
}

export interface RouterConfigState {
  routerConfig: RouterConfig;
  hasFetched: boolean;
}

export interface DiscoveryConfigListState {
  discoveryConfigList: DiscoveryConfig[];
  searchQuery: string;
  hasFetched: boolean;
}

export interface DiscoveryConfigState {
  discoveryConfig: DiscoveryConfig;
  hasFetched: boolean;
}

export interface UrlConfigListState {
  urlConfigList: UrlConfig[];
  searchQuery: string;
  hasFetched: boolean;
}

export interface UrlConfigState {
  urlConfig: UrlConfig;
  hasFetched: boolean;
}
