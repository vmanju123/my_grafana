import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import { RouterConfigEdit } from './components/RouterConfigEdit';
import Page from 'app/core/components/Page/Page';
import { RouterConfig, EntityList } from '../../serverConfigTypes';
import { getRouterConfig, getallMenuItems } from '../../state/selectors';
import { loadRouterConfig, updateRouterConfig, loadAllMenuItems } from '../../state/actions';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  routerConfig: RouterConfig;
  routerconfigId: string;
  loadRouterConfig: typeof loadRouterConfig;
  updateRouterConfig: typeof updateRouterConfig;
  loadAllMenuItems: typeof loadAllMenuItems;
}

export interface State {
  // showConfig: boolean;
}

export class EditRouterConfigPage extends PureComponent<Props, State> {
  async componentDidMount() {
    await this.props.loadRouterConfig(this.props.routerconfigId);
    await this.props.loadAllMenuItems();
  }

  // async componentDidUpdate() {
  //   if (this.props.routerconfigId !== this.props.routerConfig.id) {
  //     await this.props.loadRouterConfig(this.props.routerconfigId);
  //   }
  // }

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length >= 2) {
        let sensorNames: string[] = this.props.entityList.entities[1].sensornames;
        return sensorNames;
      }
    }
    return [] as string[];
  };

  updateConfigurations = () => {
    this.props.loadRouterConfig(this.props.routerconfigId);
  };

  async componentWillUnmount() {
    await this.props.loadRouterConfig(this.props.routerconfigId);
  }

  validateSNMPConfig = (newServerConfig: RouterConfig): boolean => {
    const { polling_interval_string } = newServerConfig;
    if (polling_interval_string.trim().endsWith('s')) {
      const prefix = polling_interval_string.trim().slice(0, -1);
      return /^\d+$/.test(prefix);
    }
    return /^\d+$/.test(polling_interval_string);
  };

  onSubmit = (
    routerConfig: any,
    selectedVersion: string,
    authProtocol: string,
    encProtocol: string,
    sensorName: string,
    selectedProfile: string
  ) => {
    var newRouterConfig: RouterConfig = {} as RouterConfig;
    newRouterConfig.hostname = routerConfig.hostname;
    newRouterConfig.accessport = routerConfig.accessport;
    newRouterConfig.alias_name = routerConfig.alias_name;
    newRouterConfig.sensor_name = sensorName;
    newRouterConfig.polling_interval = parseInt(routerConfig.polling_interval, 10);
    newRouterConfig.polling_interval_string = routerConfig.polling_interval_string;
    newRouterConfig.profile = selectedProfile;
    newRouterConfig.description = routerConfig.description;

    if (selectedVersion === 'v1' || selectedVersion === 'v2c') {
      newRouterConfig.community = routerConfig.community;
      if (routerConfig.trapport !== '') {
        newRouterConfig.trap_port = Number(routerConfig.trapport);
      }
      newRouterConfig.version = selectedVersion;
      newRouterConfig.id = this.props.routerconfigId;
    } else if (selectedVersion === 'v3') {
      newRouterConfig.community = '';
      newRouterConfig.user_name = routerConfig.user_name;
      newRouterConfig.context = routerConfig.context;
      newRouterConfig.trap_port = Number(routerConfig.trapport);
      newRouterConfig.authentication_protocol = authProtocol;
      newRouterConfig.encryption_protocol = encProtocol;
      newRouterConfig.authentication_password = routerConfig.authentication_password;
      newRouterConfig.encryption_password = routerConfig.encryption_password;
      newRouterConfig.id = this.props.routerconfigId;
      newRouterConfig.version = selectedVersion;
    }
    if (this.validateSNMPConfig(newRouterConfig)) {
      this.props.updateRouterConfig(newRouterConfig);
    } else {
      appEvents.emit(AppEvents.alertError, ['Invalid Polling Interval']);
    }
    // this.props.updateRouterConfig(newRouterConfig);
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            {this.props.routerConfig.id && (
              <RouterConfigEdit
                routerConfig={this.props.routerConfig}
                newPage={false}
                onSubmit={this.onSubmit}
                update={this.updateConfigurations}
                sensorList={this.getSensorList()}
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
    routerconfigId: state.location.routeParams.id,
    routerConfig: getRouterConfig(state.routerConfig),
    entityList: getallMenuItems(state.entities),
  };
}

const mapDispatchToProps = {
  loadRouterConfig,
  updateRouterConfig,
  loadAllMenuItems,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(EditRouterConfigPage));
