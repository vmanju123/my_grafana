import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { NavModel, AppEvents } from '@grafana/data';
// import ReportingActionBar from './ReportingActionBar';
import { ReportDef } from './ReportTypes';
import { loadReportDefs, removeReportDef, updateReportState } from './state/actions';
import { getReportDefs, getReportSearchQuery } from './state/selectors';
import { LinkButton } from '@grafana/ui';
import { DashboardModel, PanelModel } from 'app/features/dashboard/state';
import { DashboardInitError, DashboardRouteInfo, DashboardDTO } from 'app/types';
import { initDashboard } from 'app/features/dashboard/state/initDashboard';
import { DashboardLoaderSrv } from 'app/features/dashboard/services/DashboardLoaderSrv';
// import ReportPanel from './components/ReportPanel';
import { ReportListTable } from './components/ReportListTable';
import './style/PopUpPanels.css';
import { getBackendSrv } from '@grafana/runtime';
// import { GmailInitialComp } from './components/GmailInitialComp';
import { appEvents } from 'app/core/core';
import { CoreEvents } from 'app/types';

export interface Props {
  navModel: NavModel;
  reportDefs: ReportDef[];
  searchQuery: string;
  hasFetched: boolean;
  loadReportDefs: typeof loadReportDefs;
  removeReportDef: typeof removeReportDef;
  $scope: any;
  $injector: any;
  routeInfo: DashboardRouteInfo;
  urlUid?: string;
  urlSlug?: string;
  initError?: DashboardInitError;
  initDashboard: typeof initDashboard;
  updateReportState: typeof updateReportState;
}

export interface State {
  panels: PanelModel[] | any;
  dashboard: DashboardModel | any;
  rstate: boolean;
  isGconfig: boolean | null;
  authUrl: string | null;
  // showPanels: boolean;
}

export class ReportListPage extends PureComponent<Props, State> {
  state: State = {
    panels: null,
    dashboard: null,
    rstate: false,
    isGconfig: null,
    authUrl: null,
    // showPanels: false,
  };

  async componentDidMount() {
    let isGconfig = await getBackendSrv().get(`api/report/checkconfig`);
    let rstate = await getBackendSrv().get(`api/status/report`);
    this.setState({ rstate: rstate, isGconfig: isGconfig });
    if (rstate) {
      await this.fetchReportDefs();
      // .then(() => {
      //   this.setState({ showPanels: true });
      // });
    }
  }

  submitCredentials = async (cred: any) => {
    this.setState({ isGconfig: null });
    await getBackendSrv()
      .post(`api/report/gauthurl`, cred)
      .then(authUrl => {
        this.setState({ authUrl: authUrl, isGconfig: true });
      })
      .catch(error => {
        this.setState({ isGconfig: true });
      });
  };

  submitAuthCode = async (auth: any) => {
    this.setState({ isGconfig: null });
    await getBackendSrv()
      .post(`api/report/setgauthcode`, auth)
      .then(res => {
        if (res === true) {
          this.setState({ isGconfig: false });
        } else {
          this.setState({ isGconfig: true });
        }
      })
      .catch(error => {
        this.setState({ isGconfig: true });
      });
  };

  alert(msg: any) {
    appEvents.emit(AppEvents.alertWarning, [msg]);
  }

  async fetchReportDefs() {
    await new Promise(f =>
      setTimeout(() => {
        return this.props.loadReportDefs();
      }, 1000)
    );
  }
  async renderpanels(reportDef: ReportDef) {
    let dashboard: DashboardModel;
    const loaderSrv: DashboardLoaderSrv = this.props.$injector.get('dashboardLoaderSrv');
    const dashDTO: DashboardDTO = await loaderSrv.loadDashboard(
      undefined,
      reportDef.DashboardID,
      reportDef.DashboardID
    );

    try {
      dashboard = new DashboardModel(dashDTO.dashboard, dashDTO.meta);
      let fetchPanels: PanelModel[] = [];
      for (var i = 0; i <= dashboard.panels.length - 1; i++) {
        if (reportDef.rconfig.PanelList.includes(String(dashboard.panels[i].id))) {
          dashboard.panels[i].timeFrom = dashboard.time.from;
          dashboard.panels[i].gridPos = { h: 12, w: 23, x: 0.5, y: 0.5 };
          fetchPanels.push(dashboard.panels[i]);
        }
      }
      dashboard.panels = fetchPanels;

      this.setState({ panels: fetchPanels, dashboard: dashboard });
    } catch (err) {
      console.error(err);
      return;
    }
  }

  changeReportState = async (reportId: string, state: boolean) => {
    let select = state ? 'enable' : 'disable';
    await this.props.updateReportState(reportId, select);
  };

  deleteReport = async (reportId: string, reportName: string) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + reportName + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: async () => {
        await this.props.removeReportDef(reportId);
      },
    });
  };

  renderTable() {
    const { reportDefs } = this.props;
    if (reportDefs === null || reportDefs.length === 0) {
      return <p className="text-center">Click Add New to Create New Reports</p>;
    } else {
      return (
        <div>
          <ReportListTable
            changeReportState={this.changeReportState}
            deleteReport={this.deleteReport}
            reportdefs={reportDefs}
          />
        </div>
      );
    }
  }

  render() {
    const { navModel, hasFetched } = this.props;
    // const { isGconfig, authUrl, rstate } = this.state;
    return (
      <div>
        <Page navModel={navModel}>
          <Page.Contents isLoading={!hasFetched}>
            {/* {isGconfig && rstate && (
              <GmailInitialComp
                submitCredentials={this.submitCredentials}
                submitAuthCode={this.submitAuthCode}
                authUrl={authUrl}
              />
            )}
            {!isGconfig && ( */}
            <div>
              {this.state.rstate && (
                <div>
                  <>
                    <div className="gf-form-inline">
                      {/* <ReportingActionBar /> */}
                      {/* <span className="width-3"></span> */}
                      {/* <div className="page-action-bar__spacer" /> */}
                      <h2>Report Configuration</h2>
                      <LinkButton style={{ marginLeft: '55%' }} size="xs" icon="plus" href="/report/new">
                        Add New Report
                      </LinkButton>
                    </div>
                    <div style={{ marginTop: '2%' }}></div>
                    {/* </div> */}
                    {/* <div> */}
                    {hasFetched && this.renderTable()}
                    {/* </div> */}
                  </>
                </div>
              )}
              {/* {!this.state.rstate && <p className="text-center">Reporting Service Not Available</p>} */}
            </div>
            {/* )} */}
          </Page.Contents>
        </Page>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'reportcnf'),
    reportDefs: getReportDefs(state.reportDefs),
    searchQuery: getReportSearchQuery(state.reportDefs),
    hasFetched: state.reportDefs.hasFetched,
    dashboard: state.dashboard.getModel() as DashboardModel,
  };
}

const mapDispatchToProps = {
  loadReportDefs,
  removeReportDef,
  initDashboard,
  updateReportState,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(ReportListPage));
