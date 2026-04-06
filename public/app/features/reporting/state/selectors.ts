import { ReportDefState, ReportState, DashBoardState } from './../ReportTypes';

export const getReportDefs = (state: ReportDefState) => {
  return state.reportDefs;
};

export const getReportSearchQuery = (state: ReportDefState) => state.searchQuery;

export const getReport = (state: ReportState) => state.reportDef;

export const getDashboards = (state: DashBoardState) => state.dboards;

export const getDashboardSearchQuery = (state: DashBoardState) => state.searchQuery;
