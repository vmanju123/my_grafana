import { NavModel } from '@grafana/data';
import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { EntityList } from '../../serverConfigTypes';
import { loadAllMenuItems, addDiscoveryConfig } from '../../state/actions';
import { getallMenuItems } from '../../state/selectors';
import { DiscoveryConfEdit } from './components/DiscoveryConfigEdit';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  loadAllMenuItems: typeof loadAllMenuItems;
  addDiscoveryConfig: typeof addDiscoveryConfig;
}

export interface State {}

export class NewDiscoveryConfigPage extends PureComponent<Props, State> {
  async componentDidMount() {
    await this.props.loadAllMenuItems();
  }

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length > 3) {
        let sensorNames: string[] = this.props.entityList.entities[3].sensornames;
        return sensorNames;
      }
    }
    return [] as string[];
  };
  validatePollingInterval = (pollingIntv: string): boolean => {
    if (pollingIntv.trim().endsWith('s')) {
      const prefix = pollingIntv.trim().slice(0, -1);
      return /^\d+$/.test(prefix);
    }
    if (parseInt(pollingIntv, 10) > 60) {
      appEvents.emit(AppEvents.alertError, ['polling interval should not exceed 60 minutes']);
    }
    return /^\d+$/.test(pollingIntv);
  };

  onSubmit = async (discoveryConfig: any, id: string) => {
    discoveryConfig.top_ports = parseInt(discoveryConfig.top_ports, 10);
    // discoveryConfig.polling_interval = parseInt(discoveryConfig.polling_interval, 10);
    discoveryConfig.host_timeout_value = parseInt(discoveryConfig.host_timeout_value, 10);
    if (!this.validatePollingInterval(discoveryConfig.polling_interval_string)) {
      appEvents.emit(AppEvents.alertError, ['Invalid Polling Interval']);
      return;
    }
    this.props.addDiscoveryConfig(discoveryConfig);
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            <DiscoveryConfEdit
              discoveryConfig={{} as any}
              newPage={true}
              onSubmit={this.onSubmit}
              sensorList={this.getSensorList()}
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
  loadAllMenuItems,
  addDiscoveryConfig,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(NewDiscoveryConfigPage));
