import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
// import { AppContainer } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { Select, Icon } from '@grafana/ui';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { EntityList, ServerConfig, RouterConfig, DiscoveryConfig, UrlConfig } from './serverConfigTypes';
import {
  loadAllMenuItems,
  loadServerConfigHostList,
  deleteServerConfigHostById,
  loadRouterConfigList,
  deleteRouterConfigById,
  loadSelectedEntity,
  loadDiscoveryConfigList,
  deleteDiscoveryConfig,
  loadUrlConfigList,
  deleteUrlConfig,
  setHostSearchQuery,
  setSnmpSearchQuery,
  setDiscoverySearchQuery,
  setUrlSearchQuery,
} from './state/actions';
import {
  getallMenuItems,
  getServerConfigHostList,
  getRouterConfigList,
  getSelectedEntity,
  getDiscoveryConfigList,
  getUrlConfigList,
  getHostSearchQuery,
  getSnmpSearchQuery,
  getDiscoverySearchQuery,
  getUrlSearchQuery,
} from './state/selectors';
import { HostConfig } from './entities/host/components/HostConfig';
import { RouterConf } from './entities/router/components/RouterConfig';
import { EmailConfigPage } from './entities/email/EmailConfigPage';
import { DiscoveryConf } from './entities/discovery/components/DiscoveryConfig';
import { UrlConf } from './entities/url/components/UrlConfigList';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  serverConfigList: ServerConfig[];
  routerConfigList: RouterConfig[];
  discoveryConfigList: DiscoveryConfig[];
  urlConfigList: UrlConfig[];
  selectedEntity: any;
  searchQueryHost: string;
  searchQuerySnmp: string;
  searchQueryDisConf: string;
  searchQueryURLConf: string;
  loadAllMenuItems: typeof loadAllMenuItems;
  loadServerConfigHostList: typeof loadServerConfigHostList;
  deleteServerConfigHostById: typeof deleteServerConfigHostById;
  loadRouterConfigList: typeof loadRouterConfigList;
  deleteRouterConfigById: typeof deleteRouterConfigById;
  loadSelectedEntity: typeof loadSelectedEntity;
  loadDiscoveryConfigList: typeof loadDiscoveryConfigList;
  deleteDiscoveryConfig: typeof deleteDiscoveryConfig;
  loadUrlConfigList: typeof loadUrlConfigList;
  deleteUrlConfig: typeof deleteUrlConfig;
  setHostSearchQuery: typeof setHostSearchQuery;
  setSnmpSearchQuery: typeof setSnmpSearchQuery;
  setDiscoverySearchQuery: typeof setDiscoverySearchQuery;
  setUrlSearchQuery: typeof setUrlSearchQuery;
}

export interface State {
  entities: any;
}

export class EntityConfigPage extends PureComponent<Props, State> {
  state: State = {
    entities: [],
  };
  async componentDidMount() {
    await this.props.loadAllMenuItems();
    if (this.props.entityList !== null) {
      for (var entity of this.props.entityList.entities) {
        this.state.entities.push({ value: entity.displayname });
      }
      this.setState({ entities: this.state.entities });
      this.forceUpdate();
      if (this.props.selectedEntity === '') {
        await this.props.loadSelectedEntity(this.state.entities[0]);
      }
    }
  }

  selectEntity = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: this.state.entities,
    disabled: false,
    width: 20,
  };

  onEntityChange = (entity: any) => {
    this.props.loadSelectedEntity(entity);
  };

  getEntity = () => {
    if (this.props.selectedEntity) {
      return (
        <div>
          {this.props.selectedEntity.value === 'Host' && (
            <HostConfig
              serverConfigList={this.props.serverConfigList}
              loadServerConfigHostList={this.props.loadServerConfigHostList}
              deleteServerConfigHostById={this.props.deleteServerConfigHostById}
            />
          )}
          {this.props.selectedEntity.value === 'SNMP' && (
            <RouterConf
              routerConfigList={this.props.routerConfigList}
              loadRouterConfigList={this.props.loadRouterConfigList}
              deleteRouterConfigById={this.props.deleteRouterConfigById}
            />
          )}
          {this.props.selectedEntity.value === 'SMTP' && <EmailConfigPage />}
          {this.props.selectedEntity.value === 'Discovery' && (
            <DiscoveryConf
              discoveryConfList={this.props.discoveryConfigList}
              loadDiscoveryConfigList={this.props.loadDiscoveryConfigList}
              deleteDiscoveryConfig={this.props.deleteDiscoveryConfig}
            />
          )}
          {this.props.selectedEntity.value === 'Misc' && (
            <UrlConf
              urlConfList={this.props.urlConfigList}
              loadUrlConfigList={this.props.loadUrlConfigList}
              deleteUrlConfig={this.props.deleteUrlConfig}
            />
          )}
        </div>
      );
    }
    return;
  };

  onChangeSearchQuery = (value: string) => {
    if (this.props.selectedEntity.value === 'Host') this.props.setHostSearchQuery(value);
    if (this.props.selectedEntity.value === 'SNMP') this.props.setSnmpSearchQuery(value);
    if (this.props.selectedEntity.value === 'Discovery') this.props.setDiscoverySearchQuery(value);
    if (this.props.selectedEntity.value === 'Misc') this.props.setUrlSearchQuery(value);
  };

  searchPlaceHolder = () => {
    if (this.props.selectedEntity.value === 'Host') return 'Filter by Hostname, Config Type, Protocol, Domain';
    if (this.props.selectedEntity.value === 'SNMP') return 'Filter by Device IP, Version, Profile, Alias Name'; // profile
    if (this.props.selectedEntity.value === 'Discovery') return 'Filter by Sensor Name, Subnets, Schedule';
    if (this.props.selectedEntity.value === 'Misc') return 'Filter by Sensor Name, Profile, URL'; // profile
    return;
  };

  searchvalue = () => {
    if (this.props.selectedEntity.value === 'Host') return this.props.searchQueryHost;
    if (this.props.selectedEntity.value === 'SNMP') return this.props.searchQuerySnmp;
    if (this.props.selectedEntity.value === 'Discovery') return this.props.searchQueryDisConf;
    if (this.props.selectedEntity.value === 'Misc') return this.props.searchQueryURLConf;
    return;
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            <div className="gf-form-inline">
              {this.props.selectedEntity.value !== 'SMTP' && (
                <FilterInput
                  labelClassName="gf-form--has-input-icon"
                  inputClassName="gf-form-input"
                  width={50}
                  value={this.searchvalue()}
                  onChange={e => this.onChangeSearchQuery(e)}
                  placeholder={this.searchPlaceHolder()}
                />
              )}
              <div className="page-action-bar__spacer" />
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-6">Entity Type</span>
                <span className="width-1"></span>
                <Select
                  {...this.selectEntity}
                  value={this.props.selectedEntity}
                  onChange={e => this.onEntityChange(e)}
                  prefix={<Icon name="object-ungroup" />}
                />
              </div>
            </div>
            <br></br>
            {this.getEntity()}
          </div>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'entitycnf'),
    entityList: getallMenuItems(state.entities),
    serverConfigList: getServerConfigHostList(state.serverConfigList),
    routerConfigList: getRouterConfigList(state.routerConfigList),
    selectedEntity: getSelectedEntity(state.selectedEntity),
    discoveryConfigList: getDiscoveryConfigList(state.discoveryConfigList),
    urlConfigList: getUrlConfigList(state.urlConfigList),
    searchQueryHost: getHostSearchQuery(state.serverConfigList),
    searchQuerySnmp: getSnmpSearchQuery(state.routerConfigList),
    searchQueryDisConf: getDiscoverySearchQuery(state.discoveryConfigList),
    searchQueryURLConf: getUrlSearchQuery(state.urlConfigList),
  };
}

const mapDispatchToProps = {
  loadAllMenuItems,
  loadServerConfigHostList,
  deleteServerConfigHostById,
  loadRouterConfigList,
  deleteRouterConfigById,
  loadSelectedEntity,
  loadDiscoveryConfigList,
  deleteDiscoveryConfig,
  loadUrlConfigList,
  deleteUrlConfig,
  setHostSearchQuery,
  setSnmpSearchQuery,
  setDiscoverySearchQuery,
  setUrlSearchQuery,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(EntityConfigPage));
