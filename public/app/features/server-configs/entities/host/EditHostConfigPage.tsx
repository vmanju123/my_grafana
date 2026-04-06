import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import { HostConfigEdit } from './components/HostConfigEdit';
import Page from 'app/core/components/Page/Page';
import { ServerConfig, EntityList } from '../../serverConfigTypes';
import { getServerConfigHost, getallMenuItems } from '../../state/selectors';
import { loadServerConfigHost, updateServerConfigHost, loadAllMenuItems } from '../../state/actions';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export interface Props {
  navModel: NavModel;
  serverConfig: ServerConfig;
  entityList: EntityList;
  serverconfigId: string;
  has_KeyOnStart: boolean;
  loadServerConfigHost: typeof loadServerConfigHost;
  updateServerConfigHost: typeof updateServerConfigHost;
  loadAllMenuItems: typeof loadAllMenuItems;
}

export interface State {
  // showConfig: boolean;
}

export class EditHostConfigPage extends PureComponent<Props, State> {
  async componentDidMount() {
    await this.props.loadServerConfigHost(this.props.serverconfigId);
    await this.props.loadAllMenuItems();
  }

  componentWillUnmount() {
    this.props.serverConfig.id = '';
  }

  validateHostConfig = (newServerConfig: ServerConfig): boolean => {
    const { polling_interval_string } = newServerConfig;
    if (polling_interval_string.trim().endsWith('s')) {
      const prefix = polling_interval_string.trim().slice(0, -1);
      return /^\d+$/.test(prefix);
    }
    return /^\d+$/.test(polling_interval_string);
  };

  onSubmit = (form: any, protocol: any, sensorName: any, fileData: any, serverConfig: ServerConfig) => {
    var newServerConfig: ServerConfig = {} as ServerConfig;
    if (serverConfig.name === 'host') {
      newServerConfig.hostname = form.hostname;
      newServerConfig.accessport = form.accessport;
      newServerConfig.host_username = form.username;
      newServerConfig.host_domain = form.domain;
      newServerConfig.alias_name = form.alias_name;
      newServerConfig.id = this.props.serverconfigId;
      // newServerConfig.polling_interval = parseInt(form.polling_interval, 10);
      newServerConfig.polling_interval_string = form.polling_interval_string;
      newServerConfig.file_name = serverConfig.file_name;
      newServerConfig.has_keyfile = serverConfig.has_keyfile;
      newServerConfig.name = serverConfig.name;

      newServerConfig.protocol = protocol.value;
      if (protocol.value === undefined) {
        newServerConfig.protocol = protocol;
      }
      newServerConfig.host_sensor_name = sensorName.value;
      if (sensorName.value === undefined) {
        newServerConfig.host_sensor_name = sensorName;
      }

      if (this.props.serverConfig.has_keyfile) {
        newServerConfig.credentials = JSON.stringify({
          username: form.username,
          domain: form.domain,
          keyfile: fileData,
        });
      } else {
        newServerConfig.credentials = JSON.stringify({
          username: form.username,
          domain: form.domain,
          password: form.password,
        });
      }
      newServerConfig.description = form.description;
      if (this.validateHostConfig(newServerConfig)) {
        this.props.updateServerConfigHost(newServerConfig);
      } else {
        appEvents.emit(AppEvents.alertError, ['Invalid Polling Interval']);
      }
    } else if (serverConfig.name === 'ncm-device') {
      if (serverConfig.ncm_platform === undefined) {
        appEvents.emit(AppEvents.alertError, ['Please select Platform']);
        return;
      }
      newServerConfig.hostname = form.hostname;
      newServerConfig.accessport = form.accessport;
      newServerConfig.host_username = form.username;
      newServerConfig.alias_name = form.alias_name;
      newServerConfig.id = this.props.serverconfigId;
      newServerConfig.name = serverConfig.name;

      newServerConfig.protocol = protocol.value;
      if (protocol.value === undefined) {
        newServerConfig.protocol = protocol;
      }

      newServerConfig.credentials = form.password;
      newServerConfig.description = form.description;
      newServerConfig.ncm_secret_password = form.ncm_secret_password;
      newServerConfig.ncm_platform = serverConfig.ncm_platform;
      this.props.updateServerConfigHost(newServerConfig);
    }
  };

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length >= 1) {
        let sensorNames: string[] = this.props.entityList.entities[0].sensornames;
        return sensorNames;
      }
    }
    return [] as string[];
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            {this.props.serverConfig.id && (
              <HostConfigEdit
                serverConfig={this.props.serverConfig}
                newPage={false}
                selectedProtocol={this.props.serverConfig.protocol}
                selectedSensor={this.props.serverConfig.host_sensor_name}
                onSubmit={this.onSubmit}
                sensorList={this.getSensorList()}
                has_KeyOnStart={this.props.has_KeyOnStart}
              />
            )}
          </div>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'entitycnf'),
    serverconfigId: state.location.routeParams.id,
    serverConfig: getServerConfigHost(state.serverConfig),
    entityList: getallMenuItems(state.entities),
    has_KeyOnStart: getServerConfigHost(state.serverConfig).has_keyfile,
  };
}

const mapDispatchToProps = {
  loadServerConfigHost,
  updateServerConfigHost,
  loadAllMenuItems,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(EditHostConfigPage));
