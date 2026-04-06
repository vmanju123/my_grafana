import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import AppDefsActionBar from './AppDefActionBar';
import AppDefsTable from './AppDefsTable';
import { AppDef } from './AppDefTypes';
import appEvents from 'app/core/app_events';
import { loadAppDefs, setAppDefsSearchQuery, removeAppDef } from './state/actions';
import { getNavModel } from 'app/core/selectors/navModel';
import { getAppDefs, getAppDefsSearchQuery } from './state/selectors';
import { NavModel } from '@grafana/data';
import { CoreEvents } from 'app/types';

export interface Props {
  navModel: NavModel;
  appDefs: AppDef[];
  searchQuery: string;
  hasFetched: boolean;
  loadAppDefs: typeof loadAppDefs;
  setAppDefsSearchQuery: typeof setAppDefsSearchQuery;
  removeAppDef: typeof removeAppDef;
}

export class AppDefsListPage extends PureComponent<Props> {
  constructor(props: Props) {
    super(props);
  }

  componentDidMount() {
    this.fetchAppDefs();
  }

  async fetchAppDefs() {
    return await this.props.loadAppDefs();
  }

  onRemoveAppDef = (appDef: AppDef) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + appDef.appDescription + '?',
      yesText: 'Delete',
      icon: 'exclamation-triangle',
      onConfirm: () => {
        this.props.removeAppDef(appDef.appId);
      },
    });
  };

  renderTable() {
    const { appDefs } = this.props;

    return <AppDefsTable appDefs={appDefs} onRemoveAppDef={appDef => this.onRemoveAppDef(appDef)} />;
  }

  render() {
    const { navModel, hasFetched } = this.props;

    return (
      <Page navModel={navModel}>
        <Page.Contents isLoading={!hasFetched}>
          <>
            <AppDefsActionBar />
            {hasFetched && this.renderTable()}
          </>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'appdefs'),
    appDefs: getAppDefs(state.appDefs),
    searchQuery: getAppDefsSearchQuery(state.appDefs),
    hasFetched: state.appDefs.hasFetched,
  };
}

const mapDispatchToProps = {
  loadAppDefs,
  setAppDefsSearchQuery,
  removeAppDef,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(AppDefsListPage));
