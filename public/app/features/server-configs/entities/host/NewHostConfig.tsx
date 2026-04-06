import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import { HostConfigEdit } from './components/HostConfigEdit';
import Page from 'app/core/components/Page/Page';
import { addServerConfigHost, loadAllMenuItems } from '../../state/actions';
import { ServerConfig, EntityList } from '../../serverConfigTypes';
import { getallMenuItems } from '../../state/selectors';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  addServerConfigHost: typeof addServerConfigHost;
  loadAllMenuItems: typeof loadAllMenuItems;
}

export interface State {
  // showConfig: boolean;
}

export class NewHostConfig extends PureComponent<Props, State> {
  async componentDidMount() {
    await this.props.loadAllMenuItems();
  }

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length >= 1) {
        let sensorNames: string[] = this.props.entityList.entities[0].sensornames;
        return sensorNames;
      }
    }
    return [] as string[];
  };

  validateHostConfig = (newServerConfig: ServerConfig): boolean => {
    const { polling_interval_string } = newServerConfig;
    if (polling_interval_string.trim().endsWith('s')) {
      const prefix = polling_interval_string.trim().slice(0, -1);
      return /^\d+$/.test(prefix);
    }
    return /^\d+$/.test(polling_interval_string);
  };

  onSubmit = async (form: any, protocol: any, sensorName: any, fileData: any, serverConfig: ServerConfig) => {
    var newServerConfig: ServerConfig = {} as ServerConfig;
    if (serverConfig.name === 'host') {
      newServerConfig.hostname = form.hostname;
      newServerConfig.accessport = form.accessport;
      newServerConfig.host_username = form.username;
      newServerConfig.host_domain = form.domain;
      newServerConfig.alias_name = form.alias_name;
      newServerConfig.id = '';
      newServerConfig.name = 'host';
      // newServerConfig.polling_interval = parseInt(form.polling_interval, 10);
      newServerConfig.polling_interval_string = form.polling_interval_string;
      newServerConfig.file_name = serverConfig.file_name;
      newServerConfig.has_keyfile = serverConfig.has_keyfile;

      newServerConfig.protocol = protocol.value;
      if (protocol.value === undefined) {
        newServerConfig.protocol = protocol;
      }
      newServerConfig.host_sensor_name = sensorName.value;
      if (sensorName.value === undefined) {
        newServerConfig.host_sensor_name = sensorName;
      }

      if (serverConfig.has_keyfile) {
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
        this.props.addServerConfigHost(newServerConfig);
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
      newServerConfig.name = serverConfig.name;

      newServerConfig.protocol = protocol.value;
      if (protocol.value === undefined) {
        newServerConfig.protocol = protocol;
      }

      newServerConfig.credentials = form.password;
      newServerConfig.description = form.description;
      newServerConfig.ncm_secret_password = form.ncm_secret_password;
      newServerConfig.ncm_platform = serverConfig.ncm_platform;
      this.props.addServerConfigHost(newServerConfig);
    }
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            <HostConfigEdit
              serverConfig={{} as any}
              newPage={true}
              selectedProtocol={{} as any}
              selectedSensor={{} as any}
              onSubmit={this.onSubmit}
              sensorList={this.getSensorList()}
              has_KeyOnStart={false}
            />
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
  };
}

const mapDispatchToProps = {
  addServerConfigHost,
  loadAllMenuItems,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(NewHostConfig));
