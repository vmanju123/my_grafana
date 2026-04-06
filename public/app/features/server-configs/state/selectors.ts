import {
  ServerConfigState,
  ServerConfigListState,
  ServerMenuState,
  RouterConfigListState,
  RouterConfigState,
  SelectedEntityState,
  DiscoveryConfigListState,
  DiscoveryConfigState,
  UrlConfigListState,
  UrlConfigState,
} from '../serverConfigTypes';

export const getallMenuItems = (state: ServerMenuState) => {
  return state.entities;
};

export const getServerConfigHostList = (state: ServerConfigListState) => {
  // return state.serverConfigList;
  const regex = new RegExp(state.searchQuery, 'i');

  return state.serverConfigList.filter(host => {
    return (
      regex.test(host.hostname) ||
      regex.test(host.protocol) ||
      // regex.test(host.host_username) ||
      regex.test(host.host_domain) ||
      regex.test(host.name)
    );
  });
};

export const getServerConfigHost = (state: ServerConfigState) => {
  return state.serverConfig;
};

export const getRouterConfigList = (state: RouterConfigListState) => {
  // return state.routerConfigList;
  const regex = new RegExp(state.searchQuery, 'i');

  return state.routerConfigList.filter(snmp => {
    return (
      regex.test(snmp.hostname) || regex.test(snmp.version) || regex.test(snmp.profile) || regex.test(snmp.alias_name)
    );
  });
};

export const getRouterConfig = (state: RouterConfigState) => {
  return state.routerConfig;
};

export const getSelectedEntity = (state: SelectedEntityState) => {
  return state.entity;
};

export const getDiscoveryConfigList = (state: DiscoveryConfigListState) => {
  // return state.discoveryConfigList;
  const regex = new RegExp(state.searchQuery, 'i');

  return state.discoveryConfigList.filter(conf => {
    return (
      regex.test(conf.subnets) || regex.test(conf.sensor_name) || regex.test(conf.schedule)
      // regex.test(conf.discovery_type) ||
      // regex.test(conf.instrumentation)
    );
  });
};

export const getDiscoveryConfig = (state: DiscoveryConfigState) => {
  return state.discoveryConfig;
};

export const getUrlConfigList = (state: UrlConfigListState) => {
  const regex = new RegExp(state.searchQuery, 'i');
  return state.urlConfigList.filter(conf => {
    return regex.test(conf.url) || regex.test(conf.sensorName) || regex.test(conf.profile);
  });
};

export const getUrlConfig = (state: UrlConfigState) => {
  return state.urlConfig;
};

export const getHostSearchQuery = (state: ServerConfigListState) => state.searchQuery;
export const getSnmpSearchQuery = (state: RouterConfigListState) => state.searchQuery;
export const getDiscoverySearchQuery = (state: DiscoveryConfigListState) => state.searchQuery;
export const getUrlSearchQuery = (state: UrlConfigListState) => state.searchQuery;
