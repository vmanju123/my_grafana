import React, { PureComponent } from 'react';
import { ReportDef } from './ReportTypes';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { getNavModel } from 'app/core/selectors/navModel';
import Page from 'app/core/components/Page/Page';
import { NavModel } from '@grafana/data';
import { EditReport } from './components/EditReport';
import { loadReport, updateReport, getAllDashboards, setDashBoardSearchQuery } from './state/actions';
import { getReport, getDashboards, getDashboardSearchQuery } from './state/selectors';
import { DashboardModel, PanelModel } from 'app/features/dashboard/state';
import { CronExp, ScheduleCustomDuration } from './components/CronComponent';
import './style/PopUpPanels.css';
import { getBackendSrv } from '@grafana/runtime';
import { DashboardLoaderSrv } from 'app/features/dashboard/services/DashboardLoaderSrv';
import { DashboardDTO } from 'app/types';
import { applyPanelTimeOverrides } from 'app/features/dashboard/utils/panel';
import { getTimeSrv } from 'app/features/dashboard/services/TimeSrv';

export interface Props {
  $injector: any;
  reportDef: ReportDef;
  navModel: NavModel;
  dboards: DashboardModel[];
  hasReports: boolean;
  hasFetched: boolean;
  reportId: string;
  searchQuery: string;
  getAllDashboards: typeof getAllDashboards;
  loadReport: typeof loadReport;
  updateReport: typeof updateReport;
  setDashBoardSearchQuery: typeof setDashBoardSearchQuery;
}

export interface State {
  panelInputs: number[];
  panels: PanelModel[];
  // filters: string[];
  dashboard: DashboardModel | null;
  showPage: boolean;
  cronExpression: CronExp;
  scheduleCustomDuration: ScheduleCustomDuration;
  rstate: boolean;
  timezone: string;
  schedule: string;
  panelSearchQuery: string;
  duration: string;
  reportType: string;
  // pdfOption: boolean;
  // mixedPanels: number[];
  templates: Map<string, string>;
}

export interface QstringMap {
  [key: number]: {
    query: string;
    panelName: string;
    panelType: string;
    hasCount: boolean;
    panelConf: string;
    fieldConfig: string;
    transformations: string;
    targets: string;
    // panelMetricType: string;
    description: string;
  };
}

// type Settings = { [key: string]: { [key: string]: string } };

export class EditReportPage extends PureComponent<Props, State, QstringMap> {
  state: State = {
    panels: [],
    // filters: [],
    dashboard: null,
    panelInputs: [],
    // mixedPanels: [],
    showPage: false,
    panelSearchQuery: '',
    schedule: '',
    duration: '',
    reportType: '',
    cronExpression: {
      Seconds: '0',
      Minute: '',
      Hour: '',
      DayMonth: '',
      Month: '',
      DayWeek: '*',
    },
    scheduleCustomDuration: {
      StartMinute: -1,
      StartHour: -1,
      StartDay: -1,
      EndMinute: -1,
      EndHour: -1,
      EndDay: -1,
      DurationType: '',
    },
    rstate: false,
    timezone: '',
    templates: new Map<string, string>(),
    // pdfOption: false,
  };

  qStringMap: QstringMap = {};

  reloadCurrentReport = () => {
    const { reportId } = this.props;
    this.setState({ showPage: false });
    this.fetchReport(reportId).finally(() => {
      this.setState({ showPage: true });
    });
    // this.setState({ showPage: true });
    this.fetchDashboards();
  };

  async componentDidMount() {
    let rstate = await getBackendSrv().get(`api/status/report`);
    // const settings: Settings = await getBackendSrv().get('/api/admin/settings');

    // this.setState({ rstate: rstate, pdfOption: settings['DEFAULT']['reporting_pdf_enabled'] === 'true' });
    this.setState({ rstate: rstate });
    if (rstate) {
      const { reportId } = this.props;
      this.fetchReport(reportId).then(() => {
        this.setState({ showPage: true });
      });
      this.fetchDashboards();
    }
  }

  async fetchDashboards() {
    return await this.props.getAllDashboards();
  }

  resetPanels = () => {
    // this.qStringMap = {};
    this.setState({
      panels: [],
      panelInputs: [],
      dashboard: null,
      cronExpression: {
        Seconds: '0',
        Minute: '0',
        Hour: '',
        DayMonth: '*',
        Month: '*',
        DayWeek: '*',
      },
    });
    this.forceUpdate();
  };

  async fetchReport(reportId: any) {
    return await this.props.loadReport(reportId);
  }

  onSubmit = (reportdef: ReportDef) => {
    this.props.updateReport(this.props.reportId, reportdef);
  };

  setCron = (cron: CronExp) => {
    this.setState({ cronExpression: cron });
    this.forceUpdate();
  };

  setScheduleCustomDuration = (scd: ScheduleCustomDuration) => {
    this.setState({ scheduleCustomDuration: scd });
    this.forceUpdate();
  };

  setTimeZone = (newTimezone: string) => {
    this.setState({ timezone: newTimezone });
    this.forceUpdate();
  };

  setSchedule = (newSchedule: string) => {
    let cron: any;
    let duration: any;
    if (this.state.reportType === 'schedule') {
      if (newSchedule === 'Hourly') {
        cron = {
          Seconds: '0',
          Minute: this.state.cronExpression.Minute,
          Hour: '*',
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '15';
      } else if (newSchedule === 'Daily') {
        cron = {
          Seconds: '0',
          Minute: this.state.cronExpression.Minute,
          Hour: this.state.cronExpression.Hour,
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '24';
      } else if (newSchedule === 'Weekly') {
        cron = {
          Seconds: '0',
          Minute: this.state.cronExpression.Minute,
          Hour: this.state.cronExpression.Hour,
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '7';
      } else if (newSchedule === 'Monthly') {
        cron = {
          Seconds: '0',
          Minute: this.state.cronExpression.Minute,
          Hour: this.state.cronExpression.Hour,
          DayMonth: '1',
          Month: '*',
          DayWeek: '*',
        };
        duration = '12';
      }
      this.setState({
        schedule: newSchedule,
        cronExpression: cron,
        duration: duration,
        scheduleCustomDuration: {
          StartMinute: -1,
          StartHour: -1,
          StartDay: -1,
          EndMinute: -1,
          EndHour: -1,
          EndDay: -1,
          DurationType: '',
        },
      });
    } else {
      this.setState({ schedule: newSchedule });
    }
    this.forceUpdate();
  };

  setDuration = (newDuration: string) => {
    this.setState({ duration: newDuration });
    this.forceUpdate();
  };

  setReportType = (newReportType: string) => {
    this.setState({ reportType: newReportType });
    this.forceUpdate();
  };

  setDashboard = (newdashBoard: DashboardModel) => {
    // console.log('report setDashboard');
    // this.state.filters = [];
    // for (var template of newdashBoard.templating.list) {
    //   if (template.label) {
    //     this.state.filters.push(template.label);
    //   } else {
    //     this.state.filters.push(template.name);
    //   }
    // }
    // let panelsToShow = this.removeMultiDSPanels(newdashBoard.panels);
    let panelsToShow = newdashBoard.panels;
    // console.log('panelsToShow');
    // panelsToShow.forEach(pan => {
    //   console.log('panelsToShow', pan.title);
    // });
    // console.log('report panelsToShow', panelsToShow);

    this.setState({
      dashboard: newdashBoard,
      panels: panelsToShow,
      panelInputs: [],
      templates: this.getTemplatesMap(newdashBoard.templating),
      // filters: this.state.filters,
    });
    this.forceUpdate();
  };

  removeMultiDSPanels = (panels: PanelModel[]): PanelModel[] => {
    for (let i = 0; i < panels.length; i++) {
      // console.log('panels[i]?.datasource', panels[i]?.title, panels[i]?.datasource);
      if (panels[i]?.datasource === '-- Mixed --') {
        // console.log('mixed', panels[i].title);
        panels.splice(i, 1);
      }
    }
    return panels;
  };

  setDashBoardSearchQuerylcl = async (query: string) => {
    await this.props.setDashBoardSearchQuery(query);
  };

  setPanelSearchQuerylcl = (query: string) => {
    this.setState({ panelSearchQuery: query });
  };

  onPanelChange = (index: number, selection: any) => {
    if (!this.state.panelInputs.includes(selection.id)) {
      let currentPanel: PanelModel | null = null;
      if (this.state.dashboard != null) {
        for (let panel of this.state.dashboard?.panels) {
          if (panel.id === selection.id) {
            panel.timeFrom = this.state.dashboard.time.from;
            currentPanel = panel;
            break;
          }
        }
      }
      // console.log('report currentPanel', currentPanel);
      // console.log('currentPanel', JSON.stringify(currentPanel?.fieldConfig));
      // if (currentPanel?.datasource === '-- Mixed --') {
      //   this.setMixedPannel(currentPanel?.id);
      // }
      if (currentPanel !== null) {
        var hasCount = this.hasCountCheck(currentPanel);
        const timeData = applyPanelTimeOverrides(currentPanel, getTimeSrv().timeRange());
        currentPanel
          ?.getQueryRunner()
          .getQString({
            datasource: currentPanel?.datasource,
            queries: currentPanel?.targets,
            panelId: currentPanel?.id,
            dashboardId: this.state.dashboard?.id,
            timezone: this.state.dashboard?.getTimezone() || 'utc',
            timeRange: timeData.timeRange,
            timeInfo: timeData.timeInfo,
            maxDataPoints: currentPanel?.maxDataPoints || 10,
            minInterval: currentPanel?.interval,
            scopedVars: currentPanel?.scopedVars,
            cacheTimeout: currentPanel?.cacheTimeout,
            transformations: currentPanel?.transformations,
          })
          .then((value: any) => {
            let fieldConfig = JSON.stringify(currentPanel?.fieldConfig);
            let transformations = JSON.stringify(currentPanel?.transformations);
            let targets = JSON.stringify(currentPanel?.targets);
            let description = JSON.stringify(currentPanel?.description);
            // value = JSON.stringify(value);
            // let type = '';
            // try {
            //   let panelObj = JSON.parse(JSON.stringify(currentPanel?.targets[0]));
            //   type = panelObj['metrics'][0].type;
            // } catch (err) {
            //   // unable to find metric type
            // }
            if (currentPanel?.title === undefined) {
              if (currentPanel?.type != null) {
                let panelConf = this.getChartConf(currentPanel);

                this.setQueryString(
                  value,
                  selection.id,
                  String('panel-' + currentPanel?.id),
                  currentPanel.type,
                  panelConf,
                  hasCount,
                  fieldConfig,
                  transformations,
                  targets,
                  // type,
                  description
                );
              } else {
                console.error('Unable to detect Panel Type');
              }
            } else {
              let panelConf = this.getChartConf(currentPanel);
              this.setQueryString(
                value,
                selection.id,
                currentPanel?.title,
                currentPanel?.type,
                panelConf,
                hasCount,
                fieldConfig,
                transformations,
                targets,
                // type,
                description
              );
            }
          });
      }

      if (this.state.panelInputs.length === 0 && selection !== null) {
        this.setState({ panelInputs: [selection.id] });
        // this.setState({ panelInputs: [selection.id], selectedPanels: currentPanel });
      } else if (selection !== null) {
        let inputIds: any[] = [];
        inputIds = this.state.panelInputs;
        inputIds[index] = selection.id;
        this.setState({ panelInputs: inputIds });
        // this.setState({ panelInputs: inputIds, selectedPanels: currentPanel });
      }
      this.forceUpdate();
    }
  };

  hasCountCheck = (currentPanel: PanelModel) => {
    const getCircularReplacer = () => {
      const seen = new WeakSet();
      return (key: any, value: any) => {
        if (typeof value === 'object' && value !== null) {
          if (seen.has(value)) {
            return;
          }
          seen.add(value);
        }
        return value;
      };
    };

    let targetsArr = JSON.stringify(currentPanel?.targets, getCircularReplacer());
    let targetsArrv: any = JSON.parse(targetsArr);

    for (let i = 0; i <= targetsArrv.length - 1; i++) {
      for (let j = 0; j <= targetsArrv[i]?.metrics?.length; j++) {
        if (targetsArrv[i]?.metrics[j]?.type === 'count') {
          return true;
        }
      }
    }
    return false;
  };

  getChartConf = (currentPanel: PanelModel) => {
    const getCircularReplacer = () => {
      const seen = new WeakSet();
      return (key: any, value: any) => {
        if (typeof value === 'object' && value !== null) {
          if (seen.has(value)) {
            return;
          }
          seen.add(value);
        }
        return value;
      };
    };

    if (currentPanel?.type === 'grafana-piechart-panel') {
      let panelConfStr = JSON.stringify(currentPanel, getCircularReplacer());
      let panelConf2: any = JSON.parse(panelConfStr);

      let panelConf: any = {};
      panelConf.pieType = panelConf2.pieType;
      panelConf.valueName = panelConf2.valueName;
      panelConf.unit = panelConf2.format;
      // console.log('panelConf', panelConf);
      return JSON.stringify(panelConf);
      // } else if (currentPanel?.type === 'graph'){
      //   return '';
    } else {
      return '';
    }
  };

  setQueryString = (
    qString: string,
    id: number,
    panelName: string,
    panelType: string,
    panelConf: string,
    hasCount: boolean,
    fieldConfig: string,
    transformations: string,
    targets: string,
    // panelMetricType: string,
    description: string
  ) => {
    // if (qString !== '' && qString !== undefined) {
    // var regx = /(:[$])\w+/gi;
    // var newstr = qString.toString().replace(regx, ':*');
    this.qStringMap[id] = {
      // query: newstr,
      query: qString,
      panelName: panelName,
      panelType: panelType,
      panelConf: panelConf,
      hasCount: hasCount,
      fieldConfig: fieldConfig,
      transformations: transformations,
      targets: targets,
      // panelMetricType: panelMetricType,
      description: description,
    };
    // }
  };

  // setMixedPannel = (panelId: number) => {
  //   if (this.state.mixedPanels.includes(panelId)) {
  //     return;
  //   }
  //   let panels = this.state.mixedPanels;
  //   panels.push(panelId);
  //   this.setState({ mixedPanels: panels });
  // };

  setDefaults = async (reportDef: ReportDef) => {
    if (this.state.dashboard == null) {
      let inputPannels: any[] = [];
      let values = await this.renderpanels(reportDef);
      // console.log('values', values);
      for (var j = 0; j < this.props.reportDef.rpanels.length; j++) {
        let id = Number(this.props.reportDef.rpanels[j].PanelID);
        inputPannels.push(id);
        this.setPanelsConf(values, id);
      }

      if (values !== undefined) {
        // console.log('values.panels.length', values.panels.length);

        this.setState({
          dashboard: values,
          timezone: reportDef.rconfig.TimeZone,
          schedule: reportDef.rconfig.Schedule,
          duration: reportDef.rconfig.Duration,
          reportType: reportDef.ReportType,
          panelInputs: inputPannels,
          panels: values.panels,
          showPage: true,
          cronExpression: {
            Seconds: this.props.reportDef.rconfig.Seconds,
            Minute: this.props.reportDef.rconfig.Minute,
            Hour: this.props.reportDef.rconfig.Hour,
            DayMonth: this.props.reportDef.rconfig.DayMonth,
            Month: this.props.reportDef.rconfig.Month,
            DayWeek: this.props.reportDef.rconfig.DayWeek,
          },
          scheduleCustomDuration: reportDef.rconfig.ScheduledCustomDuration,
          templates: this.getTemplatesMap(values.templating),
        });
        this.forceUpdate();
      }
    }
  };

  getTemplatesMap = ({ list }: { list: any[] }): Map<string, string> => {
    const map = new Map<string, string>();
    list.forEach(item => {
      if (item.type === 'query') {
        const query = JSON.parse(item.query);
        if (item.name && query.field) {
          // map.set(item.name, item.name + ':' + query.field);
          // todo: item.query check if always exist on most dashboards
          var queryObj = JSON.parse(item.query);
          if (queryObj && typeof queryObj === 'object') {
            (queryObj as any).name = item.name;
            (queryObj as any).datasource = item.datasource;
            map.set(item.name, JSON.stringify(queryObj));
          }
        }
      }
    });
    return map;
  };

  setPanelsConf(dashboard: DashboardModel | undefined, id: number) {
    // console.log(dashboard, id);
    if (dashboard !== undefined) {
      for (let panel of dashboard.panels) {
        if (panel.id === id) {
          // if (panel?.datasource === '-- Mixed --') {
          //   this.setMixedPannel(panel?.id);
          // }
          panel.timeFrom = dashboard.time.from;
          var hasCount = this.hasCountCheck(panel);
          const timeData = applyPanelTimeOverrides(panel, getTimeSrv().timeRange());
          panel
            ?.getQueryRunner()
            .getQString({
              datasource: panel?.datasource,
              queries: panel?.targets,
              panelId: panel?.id,
              dashboardId: this.state.dashboard?.id,
              timezone: this.state.dashboard?.getTimezone() || 'utc',
              timeRange: timeData.timeRange,
              timeInfo: timeData.timeInfo,
              maxDataPoints: panel?.maxDataPoints || 10,
              minInterval: panel?.interval,
              scopedVars: panel?.scopedVars,
              cacheTimeout: panel?.cacheTimeout,
              transformations: panel?.transformations,
            })
            .then((value: any) => {
              // console.log('report value', value);
              let fieldConfig = JSON.stringify(panel?.fieldConfig);
              let transformations = JSON.stringify(panel?.transformations);
              let targets = JSON.stringify(panel?.targets);
              let description = JSON.stringify(panel?.description);

              // let type = '';
              // try {
              //   let panelObj = JSON.parse(JSON.stringify(panel?.targets[0]));
              //   type = panelObj['metrics'][0].type;
              // } catch (err) {
              //   // unable to find metric type
              // }
              // console.log('report targets', panel?.targets);

              let panelConf = this.getChartConf(panel);
              if (panel?.title === undefined) {
                this.setQueryString(
                  value,
                  id,
                  String('panel-' + panel?.id),
                  panel.type,
                  panelConf,
                  hasCount,
                  fieldConfig,
                  transformations,
                  targets,
                  // type,
                  description
                );
              } else {
                this.setQueryString(
                  value,
                  id,
                  panel?.title,
                  panel.type,
                  panelConf,
                  hasCount,
                  fieldConfig,
                  transformations,
                  targets,
                  // type,
                  description
                );
              }
            });
        }
      }
    }
  }

  removePanel = (id: string, index: any) => {
    if (this.state.panelInputs[index] === Number(id)) {
      var inputs = this.state.panelInputs;
      inputs.splice(index, 1);
      this.setState({ panelInputs: inputs });
      this.forceUpdate();
    }
  };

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
      // let selectedPannels: PanelModel | null = null;
      for (var i = 0; i <= dashboard.panels.length - 1; i++) {
        dashboard.panels[i].timeFrom = dashboard.time.from;
        dashboard.panels[i].gridPos = { h: 12, w: 23, x: 0.5, y: 0.5 };
        // if (reportDef.rconfig.PanelList.includes(String(dashboard.panels[i].id))) {
        //   selectedPannels = dashboard.panels[i];
        // }
        // if (dashboard.panels[i]?.datasource !== '-- Mixed --') {
        fetchPanels.push(dashboard.panels[i]);
        // }
      }
      dashboard.panels = fetchPanels;
      return dashboard;
      // return { dashboard, fetchPanels, selectedPannels };
    } catch (err) {
      console.error(err);
      return;
    }
  }

  render() {
    const { navModel, hasReports, hasFetched, $injector, reportDef, dboards } = this.props;

    return (
      <Page navModel={navModel}>
        <div>
          <Page.Contents isLoading={!this.state.showPage && !this.state.rstate && !hasReports && !hasFetched}>
            {this.state.rstate && this.state.showPage && (
              <EditReport
                reportdef={reportDef}
                dboards={dboards}
                panels={this.state.panels}
                // filters={this.state.filters}
                onSubmit={this.onSubmit}
                panelInputs={this.state.panelInputs}
                setDashboard={this.setDashboard}
                dashboard={this.state.dashboard}
                onPanelChange={this.onPanelChange}
                resetPanels={this.resetPanels}
                setCron={this.setCron}
                cronExpression={this.state.cronExpression}
                setScheduleCustomDuration={this.setScheduleCustomDuration}
                scheduleCustomDuration={this.state.scheduleCustomDuration}
                $injector={$injector}
                hasReport={hasReports}
                setDefaults={this.setDefaults}
                timezone={this.state.timezone}
                setTimeZone={this.setTimeZone}
                setDashBoardSearchQuery={this.setDashBoardSearchQuerylcl}
                setPanelSearchQuery={this.setPanelSearchQuerylcl}
                dashboardSearchQuery={this.props.searchQuery}
                panelSearchQuery={this.state.panelSearchQuery}
                schedule={this.state.schedule}
                setSchedule={this.setSchedule}
                duration={this.state.duration}
                setDuration={this.setDuration}
                reportType={this.state.reportType}
                setReportType={this.setReportType}
                removePanel={this.removePanel}
                rDetails={null}
                qStringMap={this.qStringMap}
                newpage={false}
                reportId={this.props.reportId}
                // pdfOption={this.state.pdfOption}
                // mixedPanels={this.state.mixedPanels}
                fetchReport={this.reloadCurrentReport}
                templates={this.state.templates}
              />
            )}
          </Page.Contents>
          {/* {!this.state.rstate && (
            <Page.Contents isLoading={!this.state.rstate}>
              <p className="text-center">Reporting Service Not Available</p>
            </Page.Contents>
          )} */}
        </div>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'reportcnf'),
    reportId: state.location.routeParams.reportid,
    reportDef: getReport(state.reportDef),
    hasReports: state.reportDef.hasReports,
    dboards: getDashboards(state.dboards),
    hasFetched: state.dboards.hasFetched,
    searchQuery: getDashboardSearchQuery(state.dboards),
  };
}

const mapDispatchToProps = {
  loadReport,
  updateReport,
  getAllDashboards,
  setDashBoardSearchQuery,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(EditReportPage));
