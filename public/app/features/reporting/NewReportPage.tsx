import React, { PureComponent } from 'react';
import { ReportDef } from './ReportTypes';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { getNavModel } from 'app/core/selectors/navModel';
import Page from 'app/core/components/Page/Page';
import { NavModel } from '@grafana/data';
import { EditReport } from './components/EditReport';
import { createNewReport, getAllDashboards, setDashBoardSearchQuery, updateReport } from './state/actions';
import { DashboardModel, PanelModel } from 'app/features/dashboard/state';
import { getDashboards, getDashboardSearchQuery } from './state/selectors';
import { CronExp, ScheduleCustomDuration } from './components/CronComponent';
import './style/PopUpPanels.css';
import { getBackendSrv } from '@grafana/runtime';
import { applyPanelTimeOverrides } from 'app/features/dashboard/utils/panel';
import { getTimeSrv } from 'app/features/dashboard/services/TimeSrv';

export interface Props {
  $injector: any;
  reportDef: ReportDef;
  navModel: NavModel;
  dboards: DashboardModel[];
  hasFetched: boolean;
  searchQuery: string;
  createNewReport: typeof createNewReport;
  getAllDashboards: typeof getAllDashboards;
  setDashBoardSearchQuery: typeof setDashBoardSearchQuery;
  updateReport: typeof updateReport;
}

export interface State {
  panelInputs: number[];
  panels: PanelModel[];
  // mixedPanels: number[];
  // filters: string[];
  dashboard: DashboardModel | null;
  cronExpression: CronExp;
  scheduleCustomDuration: ScheduleCustomDuration;
  rstate: boolean;
  timezone: string;
  schedule: string;
  showLoading: boolean;
  panelSearchQuery: string;
  duration: string;
  reportType: string;
  templates: Map<string, string>;
  // pdfOption: boolean;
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
    panelMetricType: string;
    description: string;
  };
}

// type Settings = { [key: string]: { [key: string]: string } };

export class NewReportPage extends PureComponent<Props, State, QstringMap> {
  state: State = {
    panels: [],
    // filters: [],
    dashboard: null,
    panelInputs: [],
    // mixedPanels: [],
    panelSearchQuery: '',
    schedule: '',
    duration: '',
    reportType: '',
    showLoading: false,
    cronExpression: {
      Seconds: '0',
      Minute: '0',
      Hour: '',
      DayMonth: '*',
      Month: '*',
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
  reportdef: ReportDef;
  qStringMap: QstringMap = {};

  async componentDidMount() {
    let rstate = await getBackendSrv().get(`api/status/report`);
    // const settings: Settings = await getBackendSrv().get('/api/admin/settings');

    // this.setState({ rstate: rstate, pdfOption: settings['DEFAULT']['reporting_pdf_enabled'] === 'true' });
    this.setState({ rstate: rstate });
    if (rstate) {
      this.fetchDashboards();
    }
  }

  getTemplatesMap = ({ list }: { list: any[] }): Map<string, string> => {
    const map = new Map<string, string>();
    list.forEach(item => {
      if (item.type === 'query') {
        const query = JSON.parse(item.query);
        if (item.name && query.field) {
          map.set(item.name, item.name + ':' + query.field);
          var queryObj = JSON.parse(item.query);
          if (queryObj && typeof queryObj === 'object') {
            (queryObj as any).name = item.query.name;
            map.set(item.name, JSON.stringify(queryObj));
          }
        }
      }
    });
    return map;
  };

  async fetchDashboards() {
    return await this.props.getAllDashboards();
  }

  onSubmit = (reportdef: ReportDef, isSaved: boolean) => {
    if (isSaved) {
      this.props.updateReport(reportdef.rconfig.ReportId, reportdef);
    } else {
      this.props.createNewReport(reportdef);
    }
  };

  setCron = (cron: CronExp) => {
    this.setState({ cronExpression: cron });
    this.forceUpdate();
  };

  setSheduleCustomDuration = (scd: ScheduleCustomDuration) => {
    this.setState({ scheduleCustomDuration: scd });
    this.forceUpdate();
  };

  setTimeZone = (newTimezone: string) => {
    this.setState({ timezone: newTimezone });
    this.forceUpdate();
  };

  setSchedule = (newSchedule: string) => {
    let cron: any, duration: any;

    if (this.state.reportType === 'schedule') {
      let Hour, Minute;
      if (this.state.cronExpression) {
        Minute = this.state.cronExpression.Minute;
        Hour = this.state.cronExpression.Hour;
      } else {
        Minute = '0';
        Hour = '0';
      }
      if (newSchedule === 'Hourly') {
        cron = {
          Seconds: '0',
          Minute: Minute,
          Hour: '*',
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '15';
      } else if (newSchedule === 'Daily') {
        cron = {
          Seconds: '0',
          Minute: Minute,
          Hour: Hour,
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '24';
      } else if (newSchedule === 'Weekly') {
        cron = {
          Seconds: '0',
          Minute: Minute,
          Hour: Hour,
          DayMonth: '*',
          Month: '*',
          DayWeek: '*',
        };
        duration = '7';
      } else if (newSchedule === 'Monthly') {
        cron = {
          Seconds: '0',
          Minute: Minute,
          Hour: Hour,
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
    // this.state.filters = [];
    // for (var template of newdashBoard.templating.list) {
    //   if (template.label) {
    //     this.state.filters.push(template.label);
    //   } else {
    //     this.state.filters.push(template.name);
    //   }
    // }
    // console.log('setDashboard', newdashBoard);
    // let panelsToShow = this.removeMultiDSPanels(newdashBoard.panels);
    this.setState({
      dashboard: newdashBoard,
      panels: newdashBoard.panels,
      panelInputs: [],
      templates: this.getTemplatesMap(newdashBoard.templating),
      // filters: this.state.filters,
    });
    this.forceUpdate();
  };

  // removeMultiDSPanels = (panels: PanelModel[]): PanelModel[] => {
  //   for (let i = 0; i < panels.length; i++) {
  //     // console.log('panels[i]?.datasource', panels[i]?.datasource);
  //     if (panels[i]?.datasource === '-- Mixed --') {
  //       panels.splice(i, 1);
  //     }
  //   }
  //   return panels;
  // };

  setDashBoardSearchQuerylcl = async (query: string) => {
    await this.props.setDashBoardSearchQuery(query);
  };

  setPanelSearchQuerylcl = (query: string) => {
    this.setState({ panelSearchQuery: query });
  };

  onPanelChange = (index: number, selection: any) => {
    // console.log('index, selection', index, selection);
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
          .then(value => {
            let fieldConfig = JSON.stringify(currentPanel?.fieldConfig);
            let transformations = JSON.stringify(currentPanel?.transformations);
            let targets = JSON.stringify(currentPanel?.targets);
            let description = JSON.stringify(currentPanel?.description);
            let type = '';
            try {
              let panelObj = JSON.parse(JSON.stringify(currentPanel?.targets[0]));
              type = panelObj['metrics'][0].type;
            } catch (err) {
              // unable to find metric type
            }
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
                  type,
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
                type,
                description
              );
            }
          });
      }
      // console.log('this.state.panelInputs', this.state.panelInputs);
      if (this.state.panelInputs.length === 0 && selection !== null) {
        this.setState({ panelInputs: [selection.id] });
      } else if (selection !== null) {
        let inputIds: any[] = [];
        inputIds = this.state.panelInputs;
        inputIds[index] = selection.id;
        this.setState({ panelInputs: inputIds });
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

  resetPanels = () => {
    this.setState({
      panels: [],
      panelInputs: [],
      dashboard: null,
      cronExpression: {
        Seconds: '0',
        Minute: '',
        Hour: '',
        DayMonth: '',
        Month: '',
        DayWeek: '*',
      },
    });
    this.forceUpdate();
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
    panelMetricType: string,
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
      panelMetricType: panelMetricType,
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

  removePanel = (id: string, index: any) => {
    if (this.state.panelInputs[index] === Number(id)) {
      var inputs = this.state.panelInputs;
      inputs.splice(index, 1);
      this.setState({ panelInputs: inputs });
      this.forceUpdate();
    }
  };

  render() {
    const { navModel, reportDef, dboards, hasFetched, $injector } = this.props;

    return (
      <Page navModel={navModel}>
        <div>
          {this.state.rstate && (
            <Page.Contents isLoading={!hasFetched && !this.state.showLoading}>
              <div>
                {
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
                    setScheduleCustomDuration={this.setSheduleCustomDuration}
                    scheduleCustomDuration={this.state.scheduleCustomDuration}
                    $injector={$injector}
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
                    newpage={true}
                    reportId={''}
                    // pdfOption={this.state.pdfOption}
                    // mixedPanels={this.state.mixedPanels}
                    fetchReport={() => null}
                    templates={this.state.templates}
                  />
                }
              </div>
            </Page.Contents>
          )}
          {/* {!this.state.rstate && (
            <Page.Contents>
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
    dboards: getDashboards(state.dboards),
    hasFetched: state.dboards.hasFetched,
    searchQuery: getDashboardSearchQuery(state.dboards),
  };
}

const mapDispatchToProps = {
  createNewReport,
  updateReport,
  getAllDashboards,
  setDashBoardSearchQuery,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(NewReportPage));
