import React, { FC, useState, useContext, useEffect } from 'react';
import { ReportDef, ReportDetails, ReportDefConfig } from '../ReportTypes';
import { useForm } from 'react-hook-form';
import { DashboardModel, PanelModel } from 'app/features/dashboard/state';
import { Select, Icon, LinkButton, TimeZonePicker, CollapsableSection } from '@grafana/ui';
import { TimeZone, AppEvents } from '@grafana/data';
import { appEvents } from 'app/core/core';
import { DashboardDTO } from 'app/types';
import { DashboardLoaderSrv } from 'app/features/dashboard/services/DashboardLoaderSrv';
import { CronBuild } from './CronBuild';
import { CronExp, ScheduleCustomDuration } from './CronComponent';
import { ReportHist } from './ReportHist';
import { getBackendSrv } from '@grafana/runtime';
import { Checkbox, Field } from '@grafana/ui';
import Page from 'app/core/components/Page/Page';
import { ThemeContext, getModalStyles } from '@grafana/ui';
// import JSZip from 'jszip';
// import JSZip = require('jszip');

interface Props {
  $injector: any;
  reportdef: ReportDef;
  onSubmit: any;
  dboards: DashboardModel[];
  panels: PanelModel[];
  // filters: string[];
  panelInputs: number[];
  setDashboard: (newdashBoard: DashboardModel) => void;
  onPanelChange: (index: number, selection: any) => void;
  resetPanels: any;
  dashboard: DashboardModel | null;
  setCron: (cron: CronExp) => void;
  cronExpression: CronExp;
  setScheduleCustomDuration: (scd: ScheduleCustomDuration) => void;
  scheduleCustomDuration: ScheduleCustomDuration;
  hasReport?: boolean;
  setDefaults?: (reportdef: ReportDef) => void;
  timezone: TimeZone;
  setTimeZone: (newtimeZone: string) => void;
  dashboardSearchQuery: string;
  panelSearchQuery: string;
  setDashBoardSearchQuery: (query: string) => void;
  setPanelSearchQuery: (query: string) => void;
  schedule: string;
  setSchedule: (schedule: string) => void;
  duration: string;
  setDuration: (durarion: string) => void;
  reportType: string;
  setReportType: (reportType: string) => void;
  removePanel: (id: string, index: any) => void;
  rDetails: ReportDetails[] | any;
  qStringMap: any;
  newpage: boolean;
  reportId: string;
  // mixedPanels: number[];
  fetchReport: () => void;
  templates: Map<string, string>;
  // pdfOption: boolean;
}

export const EditReport: FC<Props> = props => {
  const getIterator = (itratorStr: string): string => {
    if (props.newpage) {
      return '';
    }
    if (isJSON(itratorStr)) {
      return JSON.parse(itratorStr).name;
    } else {
      return itratorStr?.split(':')[0];
    }
  };

  function isJSON(str: string): boolean {
    try {
      JSON.parse(str);
      return true;
    } catch {
      return false;
    }
  }

  var { reportdef, dboards, panelInputs, panels, dashboardSearchQuery, panelSearchQuery, qStringMap } = props;
  var { setDashboard, onPanelChange, removePanel, templates } = props;
  const { cronExpression, onSubmit, hasReport, timezone, scheduleCustomDuration } = props;
  const { setCron, setDefaults, setTimeZone, setScheduleCustomDuration } = props;
  const { register, handleSubmit, reset } = useForm<ReportDef>();
  const [popup, setPopUp] = useState(false);
  const [rDetails, setReportDetails] = useState(props.rDetails);
  const [reportIdState, setReportId] = useState('');
  const [fileType, setFileType] = useState(props.reportdef?.FileType);
  const [tableInPdf, setTableInPdf] = useState(props.reportdef?.TableInPdf);
  const [iterationStatus, setIterationStatus] = useState(props.reportdef?.rconfig.IterationStatus);
  const [iteratorVariable, setIteratorVariable] = useState(getIterator(props.reportdef?.rconfig.IteratorVariable));
  const [mailContent, setMailContent] = useState(props.reportdef?.rconfig.MailContent);
  const [mailContentRecords, setMailContentRecords] = useState(props.reportdef?.rconfig.MailContentRecords);
  const [isLoading, setLoading] = useState(false);
  const [resolution, setResolution] = useState(props.reportdef?.Resolution);
  const [queryFilter, setQueryFilter] = useState(props.reportdef?.Filter);
  const [renderFilter, setRenderFilter] = useState(props.reportdef?.RendFilter);
  const [offset, setOffset] = useState(props.reportdef?.rconfig.Offset);
  const [startOffset, setStartOffset] = useState(props.reportdef?.rconfig.StartOffset);
  const [hasPdfType, sethasPdfType] = useState(false);
  const [hasExcelType, sethasExcelType] = useState(false);
  const [hasCsvType, sethasCsvType] = useState(false);
  const [hasRange, setHasRange] = useState(props.reportdef?.rconfig.Range);
  const [startTime, setStartTime] = useState(props.reportdef?.rconfig.StartTime);
  const [endTime, setEndTime] = useState(props.reportdef?.rconfig.EndTime);

  useEffect(() => {
    if (props.newpage) {
      if (fileType === undefined) {
        setFileType('');
        // sethasPdfType(true);
      }
      if (tableInPdf === undefined) {
        setTableInPdf(false);
      }
    }
  }, [fileType, tableInPdf]);

  useEffect(() => {
    if (!props.newpage) {
      sethasPdfType(getFileType(fileType, 'pdf'));
      sethasExcelType(getFileType(fileType, 'excel'));
      sethasCsvType(getFileType(fileType, 'csv'));
    }
  });
  const getFileType = (fileType: string, check: string) => fileType.includes(check);

  const theme = useContext(ThemeContext);
  const styles = getModalStyles(theme);

  const setScheduleLcl = (schedule: any) => {
    setHasRange(false);
    props.setSchedule(schedule);
  };

  if (timezone === '') {
    setTimeZone(Intl.DateTimeFormat().resolvedOptions().timeZone);
  }

  let dashboardOptions: DashboardModel[] = dboards;
  if (dashboardSearchQuery !== undefined) {
    dashboardOptions = dboards.filter((dboard, index) =>
      dboard.title.toLowerCase().includes(dashboardSearchQuery.toLowerCase())
    );
  }

  let renderpanels = async (dashboard: DashboardModel) => {
    const loaderSrv: DashboardLoaderSrv = props.$injector.get('dashboardLoaderSrv');
    const dashDTO: DashboardDTO = await loaderSrv.loadDashboard(undefined, undefined, dashboard.uid);
    try {
      dashboard = new DashboardModel(dashDTO.dashboard, dashDTO.meta);
      setDashboard(dashboard);
    } catch (err) {
      console.error(err);
      return;
    }
  };

  if (hasReport && setDefaults) {
    setDefaults(reportdef);
  }

  var newReport = false;
  if (typeof reportdef === 'undefined') {
    newReport = true;
  }

  const selectDashbord = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.title,
    getOptionValue: (i: any) => i.year,
    isSearchable: true,
    options: dashboardOptions,
    placeholder: 'Choose Dashboard',
    value: props.dashboard,
    width: 38,
    disabled: false,
    showAllSelectedWhenOpen: false,
  };

  const getIteratorVariable = (): string => {
    if (isJSON(iteratorVariable)) {
      return JSON.parse(iteratorVariable).name;
    } else {
      return iteratorVariable?.split(':')[0];
    }
  };

  const templateVariables = Array.from(templates.keys()).map(key => ({
    value: key,
  }));

  const selectTemplates = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: templateVariables,
    // value: { value: iteratorVariable?.split(':')[0] },
    value: { value: getIteratorVariable() },
    disabled: !iterationStatus,
    width: 30,
  };

  // console.log('templates', templates);
  // console.log('iteratorVariable', iteratorVariable);
  // console.log('iteratorVariable?.split(:)[0]', iteratorVariable?.split(':')[0]);
  // console.log('templateVariables', templateVariables);

  const setTemplateVariable = (name: any) => {
    var tkey: string;
    if (name.value === '') {
      tkey = name;
    } else {
      tkey = name.value;
    }
    // console.log(templates);
    // console.log('tkey', tkey);
    var tvalue = templates.get(tkey);
    if (tvalue !== undefined) {
      // console.log('tvalue', tvalue);
      setIteratorVariable(tvalue);
    }
  };

  const setIterationStatusLcl = () => {
    setIterationStatus(!iterationStatus);
    setIteratorVariable('');
  };

  const setMailContentLcl = () => {
    setMailContent(!mailContent);
    // setMailContentRecordsLcl('');
  };

  const setMailContentRecordsLcl = (records: string) => {
    setMailContentRecords(Number(records.replace(/\D/g, '')));
  };

  // const filterList: any = [];
  // for (var template of props.filters) {
  //   filterList.push({ value: template });
  // }
  // const filterFields = {
  //   autoFocus: false,
  //   backspaceRemovesValue: false,
  //   getOptionLabel: (i: any) => i.value,
  //   onInputChange: (string: any, s: any) => string,
  //   isSearchable: true,
  //   options: filterList,
  //   // value: ,
  //   disabled: false,
  //   width: 30,
  // };

  // const filters = () => {
  //   return (
  //     <div>
  //       {props.filters.map((template, i) => {
  //         return (
  //           <div>
  //             <div className="gf-form gf-form-inline">
  //               <span className="gf-form-label width-10">{template}</span>
  //               <span className="width-1"></span>
  //               <Select
  //                 {...filterFields}
  //                 className="provider"
  //                 onChange={e => console.log(e)}
  //                 prefix={<Icon name="robot" />}
  //               />
  //             </div>
  //           </div>
  //         );
  //       })}
  //     </div>
  //   );
  // };

  let lcpanel: any = [];
  panels.forEach(val => fetchProps(val));

  function fetchProps(panel: any) {
    // if (!panelInputs.includes(panel.id)) {
    if (panel.title === '') {
      lcpanel.push({ title: String('panel-' + panel.id), id: panel.id });
    } else {
      lcpanel.push({ title: panel.title, id: panel.id });
    }
    // }
  }

  if (panelSearchQuery !== '') {
    lcpanel = lcpanel.filter((panelval: any) => panelval.title.toLowerCase().includes(panelSearchQuery.toLowerCase()));
  }

  const selectPanel = {
    allowCustomValue: true,
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.title,
    getOptionValue: (i: any) => i.id,
    isSearchable: true,
    options: lcpanel,
    // placeholder: 'Choose Panel',
    disabled: false,
    width: 38,
    // defaultValue: 'Choose Panel',
  };

  const onDBoardChange = (dashboard: DashboardModel) => {
    renderpanels(dashboard);
  };

  const setDBoardSearchQuery = (str: string, actionMeta: any) => {
    props.setDashBoardSearchQuery(str);
  };

  const formPanels = () => {
    if (!hasReport && panelInputs.length === 0) {
      return (
        <div>
          <Select
            {...selectPanel}
            placeholder={'Choose Panel'}
            onChange={e => onPanelChange(0, e)}
            onInputChange={props.setPanelSearchQuery}
            prefix={<Icon name="panel-add" />}
          />
        </div>
      );
    } else if (props.panels !== null && panelInputs[0] !== undefined) {
      return (
        <div>
          {panelInputs.map((id: any, index: any) => {
            let isLast = false;
            let addRemove = false;
            if (panelInputs.length - 1 === index) {
              isLast = true;
            }

            for (var j = 0; j < props.panels.length; j++) {
              if (props.panels.length === panelInputs.length) {
                isLast = false;
              }

              if (props.panels[j].id === id) {
                if (index > 0) {
                  addRemove = true;
                }
                return (
                  <div key={index + '-' + id}>
                    <div className="gf-form gf-form-inline">
                      <Select
                        {...selectPanel}
                        value={lcpanel[j]}
                        onChange={e => onPanelChange(index, e)}
                        onInputChange={props.setPanelSearchQuery}
                        prefix={<Icon name="panel-add" />}
                      />
                      {addRemove && (
                        <div className="gf-form gf-form-inline">
                          <span className="width-1"></span>
                          <button
                            type="button"
                            onClick={() => removePanel(id, index)}
                            className="btn btn-secondary mr-1 width-3"
                          >
                            <Icon name="minus" size="lg" />
                          </button>
                        </div>
                      )}
                    </div>
                    {isLast && (
                      <div>
                        <Select
                          {...selectPanel}
                          placeholder={'Choose Panel'}
                          onChange={e => onPanelChange(index + 1, e)}
                          onInputChange={props.setPanelSearchQuery}
                          prefix={<Icon name="panel-add" />}
                        />
                      </div>
                    )}
                  </div>
                );
              }
            }
            return;
          })}
        </div>
      );
    } else {
      return (
        <div>
          <Select
            {...selectPanel}
            placeholder={'Choose Panel'}
            onChange={e => onPanelChange(0, e)}
            onInputChange={props.setPanelSearchQuery}
            prefix={<Icon name="panel-add" />}
          />
        </div>
      );
    }
  };

  const onTimeZoneChange = (newtimeZone: any) => {
    if (typeof newtimeZone !== 'string') {
      return;
    }
    if (newtimeZone === 'browser' || newtimeZone === '') {
      setTimeZone(Intl.DateTimeFormat().resolvedOptions().timeZone);
    } else {
      setTimeZone(newtimeZone);
    }
  };

  const setReportFields = (reportdef: ReportDef): boolean => {
    if (props.dashboard !== null) {
      let SelectedPannels = panelInputs;
      reportdef.rpanels = [];
      for (var i = 0; i < SelectedPannels.length; i++) {
        if (SelectedPannels[i] !== undefined) {
          if (qStringMap[SelectedPannels[i]] === undefined) {
            // appEvents.emit(AppEvents.alertWarning, ['mixed datasource panels are not handled']);
            return true;
          }
          if (qStringMap[SelectedPannels[i]].panelMetricType === 'logs') {
            appEvents.emit(AppEvents.alertError, ['log based panels are not handled']);
            return false;
          } else if (qStringMap[SelectedPannels[i]].panelMetricType === 'raw_data') {
            appEvents.emit(AppEvents.alertError, ['raw_data based panels are not handled']);
            return false;
          } else if (qStringMap[SelectedPannels[i]].panelMetricType === 'raw_document') {
            appEvents.emit(AppEvents.alertError, ['raw_document based panels are not handled']);
            return false;
          }
          if (iterationStatus) {
            if (iteratorVariable === '' || iteratorVariable === undefined) {
              appEvents.emit(AppEvents.alertWarning, ['please select iteration variable']);
              return false;
            }
          }

          let query = qStringMap[SelectedPannels[i]].query;
          let index;

          // console.log('report query', query);

          if (Array.isArray(query)) {
            index = '-- Mixed --';
            query = JSON.stringify(query);
            query = query.replace('\n', ',');
            // console.log('report query last', query);
          } else {
            query = query.trimEnd();
            if (query.split('\n')[1] !== undefined) {
              let firstLine = query.split('\n')[0];
              index = JSON.parse(firstLine).index;
              query = query.split('\n')[1];
            }
          }

          reportdef.rpanels.push({
            PanelID: String(SelectedPannels[i]),
            PanelName: qStringMap[SelectedPannels[i]].panelName,
            PanelType: qStringMap[SelectedPannels[i]].panelType,
            PanelConf: qStringMap[SelectedPannels[i]].panelConf,
            QueryString: query,
            IndexName: index,
            IsCount: qStringMap[SelectedPannels[i]].hasCount,
            FieldConfig: qStringMap[SelectedPannels[i]].fieldConfig,
            Transformations: qStringMap[SelectedPannels[i]].transformations,
            Description: qStringMap[SelectedPannels[i]].description,
            Targets: qStringMap[SelectedPannels[i]].targets,
          });
        }
      }
      reportdef.DashboardID = props.dashboard?.uid;
      reportdef.DashboardName = props.dashboard?.title;
      reportdef.DashboardDescription = props.dashboard?.description;
      reportdef.FileType = fileType;
      reportdef.TableInPdf = tableInPdf;
      reportdef.Resolution = resolution;
      reportdef.Filter = queryFilter;
      reportdef.RendFilter = renderFilter;
      // reportdef.rconfig.Offset = offset;
      // reportdef.rconfig.StartOffset = startOffset;
      createReport(reportdef);
      return true;
    } else {
      appEvents.emit(AppEvents.alertWarning, ['Please select Panel']);
    }
    return false;
  };

  // const getOffset = (reportdef: any): Number => {
  //   return Number(reportdef.Offset);
  // };

  // const getStartOffset = (reportdef: any): Number => {
  //   return Number(reportdef.StartOffset);
  // };

  const createReport = (reportdef: ReportDef) => {
    var iteval: any;
    if (templates.has(iteratorVariable)) {
      iteval = templates.get(iteratorVariable);
    } else {
      iteval = iteratorVariable;
    }
    let reportConfig: ReportDefConfig = {
      ReportId: props.reportId,
      PanelList: props.panelInputs.map(String),
      Seconds: cronExpression.Seconds,
      Minute: cronExpression.Minute,
      Hour: cronExpression.Hour,
      DayMonth: cronExpression.DayMonth,
      Month: cronExpression.Month,
      DayWeek: cronExpression.DayWeek,
      State: true,
      TimeZone: props.timezone,
      Schedule: props.schedule,
      Duration: props.duration,
      Offset: offset,
      StartOffset: startOffset,
      IterationStatus: iterationStatus,
      IteratorVariable: iteval,
      MailContent: mailContent,
      MailContentRecords: mailContentRecords,
      Range: hasRange,
      StartTime: startTime,
      EndTime: endTime,
      ScheduledCustomDuration: scheduleCustomDuration,
    };
    reportdef.ReportType = props.reportType;
    reportdef.rconfig = reportConfig;
  };

  const isValidDateTime = (s: string): boolean => {
    const regex = /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/;
    if (!regex.test(s)) return false;

    const [datePart, timePart] = s.split(' ');
    const [y, m, d] = datePart.split('-').map(Number);
    const [hh, mm, ss] = timePart.split(':').map(Number);

    const date = new Date(y, m - 1, d, hh, mm, ss);

    return (
      date.getFullYear() === y &&
      date.getMonth() === m - 1 &&
      date.getDate() === d &&
      date.getHours() === hh &&
      date.getMinutes() === mm &&
      date.getSeconds() === ss
    );
  };

  const validateInputs = (): boolean => {
    if (!props.dashboard) {
      appEvents.emit(AppEvents.alertWarning, ['Please select Dashboard']);
      return false;
    }

    if (panelInputs.length <= 0) {
      appEvents.emit(AppEvents.alertWarning, ['Please select Panel']);
      return false;
    }

    if (!props.reportType) {
      appEvents.emit(AppEvents.alertWarning, ['Please select Report Type']);
      return false;
    }

    if (!props.duration && !hasRange) {
      appEvents.emit(AppEvents.alertWarning, ['Please select Duration or Range']);
      return false;
    }

    if (hasRange && props.reportType === 'ad-hoc') {
      if (!isValidDateTime(startTime)) {
        appEvents.emit(AppEvents.alertWarning, ['Please enter Start Time in valid format (YYYY-MM-DD HH:mm:ss)']);
        return false;
      }
      if (!isValidDateTime(endTime)) {
        appEvents.emit(AppEvents.alertWarning, ['Please enter End Time in valid format (YYYY-MM-DD HH:mm:ss)']);
        return false;
      }
    }

    if (hasRange && props.reportType === 'schedule') {
      if (hasRange && scheduleCustomDuration.DurationType === '') {
        scheduleCustomDuration.DurationType = props.schedule;
      }
      if (scheduleCustomDuration.DurationType === 'Monthly') {
        if (
          scheduleCustomDuration.StartDay === -1 ||
          scheduleCustomDuration.StartHour === -1 ||
          scheduleCustomDuration.StartMinute === -1
        ) {
          appEvents.emit(AppEvents.alertWarning, ['Please select Start Duration Options']);
          return false;
        }
        if (
          scheduleCustomDuration.EndDay === -1 ||
          scheduleCustomDuration.EndHour === -1 ||
          scheduleCustomDuration.EndMinute === -1
        ) {
          appEvents.emit(AppEvents.alertWarning, ['Please select End Duration Options']);
          return false;
        }
      }
      if (scheduleCustomDuration.DurationType === 'Weekly') {
        if (
          scheduleCustomDuration.StartDay === -1 ||
          scheduleCustomDuration.StartHour === -1 ||
          scheduleCustomDuration.StartMinute === -1
        ) {
          appEvents.emit(AppEvents.alertWarning, ['Please select Start Duration Options']);
          return false;
        }
        if (
          scheduleCustomDuration.EndDay === -1 ||
          scheduleCustomDuration.EndHour === -1 ||
          scheduleCustomDuration.EndMinute === -1
        ) {
          appEvents.emit(AppEvents.alertWarning, ['Please select End Duration Options']);
          return false;
        }
      }
      if (scheduleCustomDuration.DurationType === 'Daily') {
        if (scheduleCustomDuration.StartHour === -1 || scheduleCustomDuration.StartMinute === -1) {
          appEvents.emit(AppEvents.alertWarning, ['Please select Start Duration Options']);
          return false;
        }
        if (scheduleCustomDuration.EndHour === -1 || scheduleCustomDuration.EndMinute === -1) {
          appEvents.emit(AppEvents.alertWarning, ['Please select End Duration Options']);
          return false;
        }
      }
    }

    if (props.reportType === 'schedule') {
      if (props.schedule === 'Daily') {
        if (!cronExpression.Hour || !cronExpression.Minute) {
          appEvents.emit(AppEvents.alertWarning, ['Please select Hour and Minute']);
          return false;
        }
      }
      if (props.schedule === 'Weekly') {
        if (!cronExpression.Hour || !cronExpression.Minute || !cronExpression.DayWeek) {
          appEvents.emit(AppEvents.alertWarning, ['Please select Dayweek, Hour and Minute']);
          return false;
        }
      }
      if (props.schedule === 'Monthly') {
        if (!cronExpression.Hour || !cronExpression.Minute || !cronExpression.DayMonth || !cronExpression.Month) {
          appEvents.emit(AppEvents.alertWarning, ['Please select all Scheduling fields']);
          return false;
        }
      }
    }
    if (fileType === '' || fileType === undefined) {
      appEvents.emit(AppEvents.alertWarning, ['Please select FileType']);
      return false;
    }
    return true;
  };

  const downloadReport = (newp: boolean, filename: string, uri: string, reportdef: ReportDef) => {
    let xmlHttpRequest = new XMLHttpRequest();
    xmlHttpRequest.onreadystatechange = () => {
      var a;
      if (xmlHttpRequest.readyState === 4) {
        if (xmlHttpRequest.status === 200) {
          // ExtractZip(xmlHttpRequest.response, newp);
          // if (reportdef.FileType === 'pdf/excel') {
          //   if (filename === reportdef.ReportName + '.pdf') {
          //     setLoading(false);
          //   }
          // } else {
          //   setLoading(false);
          // }
          a = document.createElement('a');
          a.href = window.URL.createObjectURL(xmlHttpRequest.response);
          a.download = filename;
          a.style.display = 'none';
          document.body.appendChild(a);
          a.click();
          document.body.removeChild(a);
          props.fetchReport();
        } else if (xmlHttpRequest.status === 503) {
          appEvents.emit(AppEvents.alertWarning, ['No data exists in selected time period']);
          setLoading(false);
          props.fetchReport();
        } else {
          appEvents.emit(AppEvents.alertError, ['unable to get report']);
          setLoading(false);
          props.fetchReport();
        }
      }
    };
    xmlHttpRequest.open('PUT', uri);
    xmlHttpRequest.setRequestHeader('Content-Type', 'application/json');
    xmlHttpRequest.responseType = 'blob';
    xmlHttpRequest.send(JSON.stringify(reportdef));
  };

  // async function ExtractZip(response: any, newp: boolean) {
  //   try {
  //     const blob = await response;

  //     // Step 2: Use JSZip to extract
  //     const zip = await JSZip.loadAsync(blob);

  //     // Step 3: Iterate and trigger downloads for each file
  //     zip.forEach(async (relativePath: any, zipEntry: any) => {
  //       // console.log('zipEntry', relativePath, zipEntry);
  //       const fileBlob = await zipEntry.async('blob');
  //       const url = URL.createObjectURL(fileBlob);

  //       const a = document.createElement('a');
  //       a.href = url;
  //       a.download = zipEntry.name;
  //       a.style.display = 'none';

  //       document.body.appendChild(a);
  //       a.click();
  //       document.body.removeChild(a);
  //       URL.revokeObjectURL(url);
  //       if (newp) gotoReportPage();
  //     });
  //   } catch (error) {
  //     console.error('Error downloading and extracting ZIP:', error);
  //   }
  // }

  // const downloadReportNew = async (filename: string, uri: string) => {
  //   var url = new URL(window.location.protocol + '//' + window.location.host);
  //   url.pathname = uri;
  //   var link = document.createElement('a');
  //   link.download = filename;
  //   link.href = url.toString();
  //   link.click();
  // };

  // const downloadReportNew = (filename: string, uri: string, reportdef: ReportDef) => {
  //   let xmlHttpRequest = new XMLHttpRequest();
  //   xmlHttpRequest.onreadystatechange = () => {
  //     var a;
  //     if (xmlHttpRequest.readyState === 4) {
  //       if (xmlHttpRequest.status === 200) {
  //         if (reportdef.FileType === 'pdf/excel') {
  //           if (filename === reportdef.ReportName + '.pdf') {
  //             setLoading(false);
  //           }
  //         } else {
  //           setLoading(false);
  //         }
  //         a = document.createElement('a');
  //         a.href = window.URL.createObjectURL(xmlHttpRequest.response);
  //         a.download = filename;
  //         a.style.display = 'none';
  //         document.body.appendChild(a);
  //         a.click();
  //         document.body.removeChild(a);
  //         gotoReportPage();
  //       } else if (xmlHttpRequest.status === 503) {
  //         appEvents.emit(AppEvents.alertWarning, ['No data exists in selected time period']);
  //         setLoading(false);
  //       } else {
  //         appEvents.emit(AppEvents.alertError, ['unable to get report']);
  //         setLoading(false);
  //       }
  //     }
  //   };
  //   xmlHttpRequest.open('GET', uri);
  //   xmlHttpRequest.setRequestHeader('Content-Type', 'application/json');
  //   xmlHttpRequest.responseType = 'blob';
  //   xmlHttpRequest.send(JSON.stringify(reportdef));
  // };

  // const checkMixedDatasource = (): boolean => {
  //   // console.log(props.mixedPanels);
  //   let valid = true;
  //   for (var mpanel of props.mixedPanels) {
  //     var selectedPanels = props.panelInputs.filter(panel => panel === mpanel);
  //     if (selectedPanels) {
  //       for (var sPanel of selectedPanels) {
  //         var mPanelModels = props.panels.filter(panel => panel.id === sPanel);
  //         if (mPanelModels) {
  //           if (fileType === 'excel' || fileType === 'pdf/excel') {
  //             if (valid) {
  //               appEvents.emit(AppEvents.alertError, ['mixed datasource panels are not handled in excel formats']);
  //             }
  //             appEvents.emit(AppEvents.alertError, [mPanelModels[0].title]);
  //             valid = false;
  //           } else if (fileType === 'pdf' && tableInPdf) {
  //             if (valid) {
  //               appEvents.emit(AppEvents.alertError, ['mixed datasource panels are not handled in TableInPdf']);
  //             }
  //             appEvents.emit(AppEvents.alertError, [mPanelModels[0].title]);
  //             valid = false;
  //           }
  //         }
  //       }
  //     }
  //   }
  //   return valid;
  // };

  const download = async (reportdef: ReportDef) => {
    if (!validateInputs()) {
      return;
    }
    let valid = setReportFields(reportdef);
    if (!valid) {
      return;
    }
    // if (!checkFilter(reportdef)) {
    //   return;
    // }

    // valid = checkMixedDatasource();
    // if (!valid) {
    //   return;
    // }
    if (props.reportType === 'schedule') {
      await getBackendSrv()
        .get(`/api/report/getfiles/` + reportdef.rconfig.ReportId)
        .then(res => {
          setReportDetails(res);
          setPopUp(true);
        });
    } else if (props.reportType === 'ad-hoc') {
      if (!props.newpage) {
        setLoading(true);
        let filename: string;
        let uri: string;
        filename = reportdef.ReportName + '.zip';
        uri = `/api/report/savedownload/adhoc/v2/` + reportdef.rconfig.ReportId;
        downloadReport(false, filename, uri, reportdef);
        // if (reportdef.FileType === 'excel') {
        //   filename = reportdef.ReportName + '.xlsx';
        //   uri = `/api/report/savedownload/adhoc/` + reportdef.rconfig.ReportId;
        //   downloadReport(filename, uri, reportdef);
        // } else if (reportdef.FileType === 'pdf') {
        //   filename = reportdef.ReportName + '.pdf';
        //   uri = `/api/report/savedownload/adhoc/pdf/` + reportdef.rconfig.ReportId;
        //   downloadReport(filename, uri, reportdef);
        // } else if (reportdef.FileType === 'pdf/excel') {
        //   filename = reportdef.ReportName + '.xlsx';
        //   uri = `/api/report/savedownload/adhoc/` + reportdef.rconfig.ReportId;
        //   downloadReport(filename, uri, reportdef);

        //   filename = reportdef.ReportName + '.pdf';
        //   uri = `/api/report/savedownload/adhoc/pdf/` + reportdef.rconfig.ReportId;
        //   downloadReport(filename, uri, reportdef);
        //   return;
        // }
        // let xmlHttpRequest = new XMLHttpRequest();
        // xmlHttpRequest.onreadystatechange = () => {
        //   var a;
        //   if (xmlHttpRequest.readyState === 4) {
        //     if (xmlHttpRequest.status === 200) {
        //       setLoading(false);
        //       a = document.createElement('a');
        //       a.href = window.URL.createObjectURL(xmlHttpRequest.response);
        //       a.download = filename;
        //       a.style.display = 'none';
        //       document.body.appendChild(a);
        //       a.click();
        //       document.body.removeChild(a);
        //     } else {
        //       appEvents.emit(AppEvents.alertError, ['unable to get report']);
        //     }
        //   }
        // };

        // xmlHttpRequest.open('PUT', uri);
        // xmlHttpRequest.setRequestHeader('Content-Type', 'application/json');
        // xmlHttpRequest.responseType = 'blob';
        // xmlHttpRequest.send(JSON.stringify(reportdef));
      } else {
        try {
          if (fileType === '' || fileType === undefined) {
            appEvents.emit(AppEvents.alertWarning, ['Please select FileType']);
            return;
          }
          setLoading(true);
          await getBackendSrv()
            .post(`/api/report/new`, reportdef)
            .then(res => {
              let filename: string;
              let uri: string;
              filename = reportdef.ReportName + '.zip';
              uri = `/api/report/savedownload/adhoc/v2/` + res.id;
              downloadReport(true, filename, uri, reportdef);
              // reportdef.rconfig.ReportId = res.id;
              // if (reportdef.FileType === 'excel') {
              //   filename = reportdef.ReportName + '.xlsx';
              //   uri = '/api/report/download/adhoc/' + res.id;
              //   downloadReportNew(filename, uri, reportdef);
              // } else if (reportdef.FileType === 'pdf') {
              //   filename = reportdef.ReportName + '.pdf';
              //   uri = '/api/report/download/adhoc/pdf/' + res.id;
              //   downloadReportNew(filename, uri, reportdef);
              // } else if (reportdef.FileType === 'pdf/excel') {
              //   filename = reportdef.ReportName + '.xlsx';
              //   uri = '/api/report/download/adhoc/' + res.id;
              //   downloadReportNew(filename, uri, reportdef);

              //   filename = reportdef.ReportName + '.pdf';
              //   uri = '/api/report/download/adhoc/pdf/' + res.id;
              //   downloadReportNew(filename, uri, reportdef);
              // }
              setReportId(res.id);
            });
          // gotoReportPage();
        } catch (error) {
          setLoading(false);
          appEvents.emit(AppEvents.alertError, [error.data.error]);
          gotoReportPage();
        }
      }
    } else {
      appEvents.emit(AppEvents.alertWarning, ['Please select Report Type']);
    }
  };

  const gotoReportPage = () => {
    var a = document.createElement('a');
    a.href = '/report';
    a.style.display = 'none';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  };

  const closePopup = () => {
    setPopUp(false);
  };

  const getDefaultOffset = () => {
    if (newReport) {
      return '5';
    } else if (reportdef) {
      if (reportdef.rconfig.Offset === null) {
        return '5';
      } else {
        return reportdef.rconfig.Offset.toString();
      }
    } else {
      return '5';
    }
  };

  const getDefaultStartOffset = () => {
    if (newReport) {
      return '5';
    } else if (reportdef) {
      if (reportdef.rconfig.StartOffset === null) {
        return '5';
      } else {
        return reportdef.rconfig.StartOffset.toString();
      }
    } else {
      return '5';
    }
  };

  // const checkFilter = (reportdef: ReportDef): boolean => {
  //   if (reportdef.FileType === 'pdf/excel' && reportdef.Filter !== '') {
  //     appEvents.emit(AppEvents.alertError, ['Please remove Filter to select both File Type']);
  //     return false;
  //   }
  //   return true;
  // };

  const OnSubmitForm = (reportdef: ReportDef) => {
    if (!validateInputs()) {
      return;
    }
    // setReportFields(reportdef);
    let valid = setReportFields(reportdef);
    if (!valid) {
      return;
    }
    // console.log('OnSubmitForm reportdef', reportdef);
    // if (!checkFilter(reportdef)) {
    //   return;
    // }
    // valid = checkMixedDatasource();
    // if (!valid) {
    //   return;
    // }
    if (reportIdState) {
      reportdef.rconfig.ReportId = reportIdState;
      onSubmit(reportdef, true);
    } else {
      onSubmit(reportdef, false);
    }
  };

  const sortedRDetails = (reportDetails: ReportDetails[]): ReportDetails[] => {
    // console.log('sortedRDetails', reportDetails);
    // let rdIds = new Map();
    reportDetails.forEach((reportDetail, index) => {
      let rd1 = reportDetail.FileName.split('.');
      let format = rd1[rd1.length - 1];
      // reportDetail.FileName = rd1[0];
      reportDetail.FileType = format;

      // if (rdIds.has(reportDetail.FileName)) {
      //   // console.log(1, index);
      //   if (format === 'pdf') {
      //     reportDetails[rdIds.get(reportDetail.FileName)].FilePdfId = reportDetail.FileId;
      //     reportDetails[rdIds.get(reportDetail.FileName)].hasPdf = true;
      //     reportDetails[rdIds.get(reportDetail.FileName)].PdfSize = reportDetail.FileSize;
      //   } else if (format === 'xlsx') {
      //     reportDetails[rdIds.get(reportDetail.FileName)].FileXlsxId = reportDetail.FileId;
      //     reportDetails[rdIds.get(reportDetail.FileName)].hasXlsx = true;
      //     reportDetails[rdIds.get(reportDetail.FileName)].XlsxSize = reportDetail.FileSize;
      //   }
      //   // delete reportDetails[index];
      // } else {
      //   console.log(2, index);
      // if (format === 'pdf') {
      //   reportDetail.FilePdfId = reportDetail.FileId;
      //   reportDetail.hasPdf = true;
      //   reportDetail.PdfSize = reportDetail.FileSize;
      // } else if (format === 'xlsx') {
      //   reportDetail.FileXlsxId = reportDetail.FileId;
      //   reportDetail.hasXlsx = true;
      //   reportDetail.XlsxSize = reportDetail.FileSize;
      // }
      // rdIds.set(reportDetail.FileName, index);
      // }
    });
    // console.log('no filename', reportDetails);
    return reportDetails;
  };

  // const getFileTypeLabel = (type: string): Boolean => {
  //   if (reportdef.FileType === 'pdf/excel') {
  //     return true;
  //   }
  //   if (reportdef.FileType === type) {
  //     return true;
  //   }
  //   return false;
  // };

  // const onToggleFileType = (type: string) => {
  //   if (type === 'pdf') {
  //     if (fileType === 'pdf/excel') {
  //       type = 'excel';
  //     } else if (fileType === 'excel') {
  //       type = 'pdf/excel';
  //     } else if (fileType === 'pdf') {
  //       type = '';
  //     }
  //   } else if (type === 'excel') {
  //     if (fileType === 'pdf/excel') {
  //       type = 'pdf';
  //     } else if (fileType === 'pdf') {
  //       type = 'pdf/excel';
  //     } else if (fileType === 'excel') {
  //       type = '';
  //     }
  //   }
  //   if (reportdef) reportdef.FileType = type;
  //   setFileType(type);
  // };

  const togglePdf = () => {
    if (hasPdfType) setFileType(removeFileType(fileType, 'pdf'));
    else if (!getFileType(fileType, 'pdf')) setFileType('pdf/' + fileType);
    sethasPdfType(prev => !prev);
  };

  const toggleExcel = () => {
    if (hasExcelType) setFileType(removeFileType(fileType, 'excel'));
    else if (!getFileType(fileType, 'excel')) setFileType('excel/' + fileType);
    // {
    //   if (hasPdfType && hasCsvType) {
    //     fileType.split('/')
    //       .splice(1, 0, 'excel')
    //       .join('/');
    //   }
    // }
    sethasExcelType(prev => !prev);
  };

  const toggleCsv = () => {
    if (hasCsvType) setFileType(removeFileType(fileType, 'csv'));
    else if (!getFileType(fileType, 'csv')) setFileType('csv/' + fileType);
    sethasCsvType(prev => !prev);
  };

  function removeFileType(input: string, typeToRemove: string): string {
    return input
      .split('/')
      .filter(item => item !== typeToRemove)
      .join('/');
  }

  const resolutions: any = [
    { value: '640x360' },
    { value: '960x540' },
    { value: '1024x576' },
    { value: '1280x720' },
    { value: '1600x900' },
    { value: '1920x1080' },
    { value: '2048x1152' },
  ];

  const selectResolution = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: resolutions,
    value: resolution,
    disabled: false,
    width: 38,
  };

  const onResolutionChange = (resolution: any) => {
    if (resolution.value) {
      resolution = resolution.value;
    }
    if (!newReport) {
      reportdef.Resolution = resolution;
    }
    setResolution(resolution);
  };

  return (
    <>
      {/* <Portal>
      </Portal> */}
      {isLoading && <div className={styles.modalBackdrop} />}
      <Page.Contents isLoading={isLoading}>
        {/* <Page.Contents> */}
        <div>
          <div className="fullscreen-container" style={{ display: popup ? 'block' : 'none' }}>
            {popup && <ReportHist closePopup={closePopup} reportDetails={sortedRDetails(rDetails)} />}
          </div>
          <form id="edit-report" onSubmit={handleSubmit(data => OnSubmitForm(data))}>
            <h2>Report Configuration</h2>
            <br></br>
            <div className="gf-form-group">
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Email Id</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  // type="email"
                  name="EmailID"
                  className="gf-form-input width-18"
                  defaultValue={newReport ? '' : reportdef.EmailID}
                  ref={register({ required: true })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Report Name</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="ReportName"
                  className="gf-form-input width-18"
                  defaultValue={newReport ? '' : reportdef.ReportName}
                  ref={register({ required: true })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">DashBoard</span>
                <span className="width-2"></span>
                <Select
                  {...selectDashbord}
                  onChange={onDBoardChange}
                  onInputChange={setDBoardSearchQuery}
                  prefix={<Icon name="apps" />}
                />
              </div>
              {/* {props.filters.length > 0 && (
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-8">Filter</span>
              <span className="width-2"></span>
              <div>{filters()}</div>
            </div>
          )} */}
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Panel</span>
                <span className="width-2"></span>
                <div>{formPanels()}</div>
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Timezone</span>
                <span className="width-2"></span>
                <TimeZonePicker
                  includeInternal={true}
                  value={timezone}
                  onChange={e => onTimeZoneChange(e)}
                  width={38}
                />
              </div>
              {/* <div className="gf-form-group"> */}
              <CronBuild
                setCron={setCron}
                cronExp={cronExpression}
                setScheduleCustomDuration={setScheduleCustomDuration}
                scheduleCustomDuration={scheduleCustomDuration}
                hasReport={hasReport}
                schedule={props.schedule}
                setSchedule={setScheduleLcl}
                duration={props.duration}
                setDuration={props.setDuration}
                reportType={props.reportType}
                setReportType={props.setReportType}
                hasRange={hasRange}
                setHasRange={setHasRange}
                startTime={startTime}
                setStartTime={setStartTime}
                endTime={endTime}
                setEndTime={setEndTime}
              />
              {/* </div> */}
              {/* <div style={{ marginTop: '1%' }}></div> */}
              <div style={{ marginTop: '1%' }} className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">File Type</span>
                <span className="width-2"></span>
                <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Field>
                    <Checkbox name="pdf" value={hasPdfType} onChange={togglePdf} label={'pdf'} />
                  </Field>
                </div>
                <span className="width-1"></span>
                <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Field>
                    <Checkbox name="excel" value={hasExcelType} onChange={toggleExcel} label={'excel'} />
                  </Field>
                </div>
                <span className="width-1"></span>
                <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Field>
                    <Checkbox name="csv" value={hasCsvType} onChange={toggleCsv} label={'csv'} />
                  </Field>
                </div>
                {/* <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Field>
                    <Checkbox
                      name="pdf"
                      value={fileType ? fileType === 'pdf' || fileType === 'pdf/excel' : false}
                      onChange={() => onToggleFileType('pdf')}
                      label={'pdf'}
                    />
                  </Field>
                </div>
                <span className="width-2"></span>
                <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Field>
                    <Checkbox
                      name="excel"
                      value={fileType ? fileType === 'excel' || fileType === 'pdf/excel' : false}
                      onChange={() => onToggleFileType('excel')}
                      label={'excel'}
                    />
                  </Field>
                </div> */}
                <span className="width-2"></span>
                {props.reportType === 'ad-hoc' && (
                  <div>
                    <span className="width-2"></span>
                    <button
                      type="button"
                      onClick={handleSubmit(data => download(data))}
                      // className="btn btn-secondary gf-form-btn width-8"
                      className="btn btn-secondary gf-form-btn width-10"
                    >
                      Save & Download
                      <span className="width-1"></span>
                      <i style={{ fontSize: '18px' }} className="fa">
                        &#xf019;
                      </i>
                    </button>
                  </div>
                )}
              </div>
              <div style={{ marginTop: '3%' }}></div>
              <CollapsableSection label={`Advanced Options`} isOpen={false}>
                {/* <div> */}
                {/* <CollapsableSection label={`PDF Options`} isOpen={false}> */}
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">Query Filter</span>
                  <span className="width-2"></span>
                  <input
                    type="text"
                    // name="Filter"
                    className="gf-form-input width-18"
                    defaultValue={newReport ? '' : reportdef.Filter}
                    // ref={register({ required: false })}
                    onChange={e => setQueryFilter(e.target.value)}
                  />
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">Render Filter</span>
                  <span className="width-2"></span>
                  <input
                    type="text"
                    name="RendFilter"
                    className="gf-form-input width-18"
                    defaultValue={newReport ? '' : reportdef.RendFilter}
                    ref={register({ required: false })}
                    onChange={e => setRenderFilter(e.target.value)}
                  />
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">StartTime Offset</span>
                  <span className="width-2"></span>
                  <input
                    type="number"
                    placeholder="(minutes)"
                    name="StartOffset"
                    className="gf-form-input width-18"
                    defaultValue={getDefaultStartOffset()}
                    ref={register({ required: false })}
                    onChange={e => setStartOffset(Number(e.target.value))}
                  />
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">EndTime Offset</span>
                  <span className="width-2"></span>
                  <input
                    type="number"
                    placeholder="(minutes)"
                    name="Offset"
                    className="gf-form-input width-18"
                    defaultValue={getDefaultOffset()}
                    ref={register({ required: false })}
                    onChange={e => setOffset(Number(e.target.value))}
                  />
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">PDF Resolution</span>
                  <span className="width-2"></span>
                  <Select {...selectResolution} onChange={e => onResolutionChange(e)} prefix={<Icon name="plus" />} />
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">Table In PDF</span>
                  <span className="width-2"></span>
                  <div style={{ marginTop: '-4px' }}>
                    <Field>
                      <Checkbox name="TableInPdf" value={tableInPdf} onChange={() => setTableInPdf(!tableInPdf)} />
                    </Field>
                  </div>
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">Mail Content</span>
                  <span className="width-2"></span>
                  <div className="gf-form gf-form-inline">
                    <div style={{ marginTop: '-4px' }}>
                      <Field>
                        <Checkbox name="MailContent" value={mailContent} onChange={() => setMailContentLcl()} />
                      </Field>
                    </div>
                    {/* <span className="gf-form-label width-8">Variable</span> */}
                    <span className="width-1"></span>
                    <input
                      disabled={!mailContent}
                      type="number"
                      max="50"
                      pattern="\d*"
                      // name="Filter"
                      className="gf-form-input width-3"
                      defaultValue={mailContent && !newReport ? mailContentRecords?.toString() : ''}
                      // ref={register({ required: false })}
                      onChange={e => setMailContentRecordsLcl(e.target.value)}
                    />
                    <span className="gf-form-label width-8"> records per panel</span>
                  </div>
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-8">Iteration</span>
                  <span className="width-2"></span>
                  <div className="gf-form gf-form-inline">
                    <div style={{ marginTop: '-4px' }}>
                      <Field>
                        <Checkbox
                          name="IterationStatus"
                          value={iterationStatus}
                          onChange={() => setIterationStatusLcl()}
                        />
                      </Field>
                    </div>
                    {/* <span className="gf-form-label width-8">Variable</span> */}
                    <span className="width-1"></span>
                    <Select {...selectTemplates} onChange={e => setTemplateVariable(e)} prefix={<Icon name="apps" />} />
                  </div>
                </div>
                {/* </CollapsableSection> */}
                {/* <CollapsableSection label={`Excel Options`} isOpen={false}>
                    <div>
                      <div className="gf-form gf-form-inline">
                      </div>
                    </div>
                  </CollapsableSection> */}
                {/* </div> */}
              </CollapsableSection>
            </div>
            {/* {props.reportType === 'ad-hoc' && (
            <div className="gf-form-group">
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Save & Download </span>
                <span className="width-2"></span>
                <button
                  type="button"
                  onClick={handleSubmit(data => download(data, 'pdf'))}
                  className="btn btn-secondary width-5"
                >
                  Pdf
                </button>
                <span className="width-2"></span>
                <button
                  type="button"
                  onClick={handleSubmit(data => download(data, 'xlsx'))}
                  className="btn btn-secondary width-5"
                >
                  Excel
                </button>
              </div>
            </div>
          )} */}
            {/*   <span className="width-1"></span>
                <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                  <Icon name="fa fa-spinner" className="fa-spin" /> loading
                </div> */}
            <div className="gf-form">
              <div className="gf-form-inline">
                <div>
                  <button type="submit" className="btn btn-primary mr-1 width-10">
                    Save
                  </button>
                </div>
                <span className="width-3"></span>
                {props.reportType === 'schedule' && !props.newpage && (
                  <div>
                    <button
                      type="button"
                      onClick={handleSubmit(data => download(data))}
                      className="btn btn-primary mr-1 width-10"
                    >
                      Download
                    </button>
                  </div>
                )}
                {props.reportType === 'schedule' && !props.newpage && <span className="width-3"></span>}
                <LinkButton onClick={() => reset()} size="xs" href="/report">
                  Back
                </LinkButton>
              </div>
            </div>
          </form>
        </div>
      </Page.Contents>
    </>
  );
};
