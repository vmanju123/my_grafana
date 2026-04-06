import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import SensorInfosActionBar from './SensorInfoActionBar';
import SensorInfosTable from './SensorInfoTable';
import { SensorInfo } from './SensorInfoTypes';
import { loadSensorInfos, setSensorInfosSearchQuery, removeSensorInfo } from './state/actions';
import { getNavModel } from 'app/core/selectors/navModel';
import { getSensorInfos, getSensorInfosSearchQuery } from './state/selectors';
import { NavModel } from '@grafana/data';

export interface Props {
  navModel: NavModel;
  sensorInfos: SensorInfo[];
  searchQuery: string;
  hasFetched: boolean;
  loadSensorInfos: typeof loadSensorInfos;
  setSensorInfosSearchQuery: typeof setSensorInfosSearchQuery;
  removeSensorInfo: typeof removeSensorInfo;
}

export class SensorInfosListPage extends PureComponent<Props> {
  constructor(props: Props) {
    super(props);
  }

  componentDidMount() {
    this.fetchSensorInfos();
  }

  async fetchSensorInfos() {
    return await this.props.loadSensorInfos();
  }

  renderTable() {
    const { sensorInfos } = this.props;

    return <SensorInfosTable sensorInfos={sensorInfos} />;
  }

  render() {
    const { navModel, hasFetched } = this.props;

    return (
      <Page navModel={navModel}>
        <Page.Contents isLoading={!hasFetched}>
          <>
            <SensorInfosActionBar />
            {hasFetched && this.renderTable()}
          </>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'sensorinfo'),
    sensorInfos: getSensorInfos(state.sensorInfos),
    searchQuery: getSensorInfosSearchQuery(state.sensorInfos),
    hasFetched: state.sensorInfos.hasFetched,
  };
}

const mapDispatchToProps = {
  loadSensorInfos,
  setSensorInfosSearchQuery,
  removeSensorInfo,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(SensorInfosListPage));
