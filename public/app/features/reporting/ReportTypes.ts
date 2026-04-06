import { DashboardModel } from 'app/features/dashboard/state';
import { ScheduleCustomDuration } from 'app/features/reporting/components/CronComponent';

export interface ReportDef {
  EmailID: string;
  ReportName: string;
  DashboardID: string;
  DashboardName: string;
  DashboardDescription: string;
  ReportType: string;
  FileType: string;
  Filter: string;
  RendFilter: string;
  Resolution: string;
  TableInPdf: boolean;
  rpanels: ReportPanel[];
  rconfig: ReportDefConfig;
}

export interface ReportDetails {
  FileId: string;
  FileType: string;
  ReportId: string;
  FileName: string;
  FileSize: string;
  Status: string;
  Timestamp: number;
}
// export interface ReportDetails {
//   FileId: string;
//   FilePdfId: string;
//   FileXlsxId: string;
//   ReportId: string;
//   FileName: string;
//   hasPdf: boolean;
//   hasXlsx: boolean;
//   FileSize: string;
//   PdfSize: string;
//   XlsxSize: string;
//   Status: string;
//   Timestamp: number;
// }

export interface ReportPanel {
  PanelID: string;
  PanelName: string;
  PanelType: string;
  PanelConf: string;
  QueryString: string;
  IndexName: string;
  IsCount: Boolean;
  SourceURL?: string;
  FieldConfig: string;
  Transformations: string;
  Description: string;
  Targets: string;
  // CsvFile?: Boolean;
  // PieChart?: Boolean;
  // Graph?: Boolean;
  // TimeSeries?: Boolean;
  // Stat?: Boolean;
  // Guage?: Boolean;
  // BarGuage?: Boolean;
  // HeatMap?: Boolean;
}

export interface ReportDefConfig {
  ReportId: string;
  PanelList: string[];
  Schedule: string;
  Duration: string;
  TimeZone: string;
  Seconds: string;
  Minute: string;
  Hour: string;
  DayMonth: string;
  Month: string;
  DayWeek: string;
  State: Boolean;
  Offset: Number;
  StartOffset: Number;
  IterationStatus: boolean;
  IteratorVariable: string;
  MailContent: boolean;
  MailContentRecords: number;
  Range: boolean;
  StartTime: string;
  EndTime: string;
  ScheduledCustomDuration: ScheduleCustomDuration;
}

export interface ReportDefState {
  reportDefs: ReportDef[];
  hasFetched: boolean;
  searchQuery: string;
}

export interface ReportState {
  reportDef: ReportDef;
  hasReports: boolean;
}

export interface DashBoardState {
  dboards: DashboardModel[];
  hasFetched: boolean;
  searchQuery: string;
}
