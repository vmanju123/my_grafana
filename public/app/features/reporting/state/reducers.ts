import { ReportDefState, ReportState, ReportDef, DashBoardState } from './../ReportTypes';
import { Action, ActionTypes } from './actions';
import { DashboardModel } from 'app/features/dashboard/state';

export const initialState: ReportDefState = {
  reportDefs: [] as ReportDef[],
  searchQuery: '',
  hasFetched: false,
};

export const reportDefsReducer = (state = initialState, action: Action): ReportDefState => {
  switch (action.type) {
    case ActionTypes.LoadReportDefs:
      return { ...state, hasFetched: true, reportDefs: action.payload };
    case ActionTypes.UpdateReportState:
      state.reportDefs.filter((reportDef, index) => {
        if (reportDef.rconfig.ReportId === action.payload.rconfig.ReportId) {
          reportDef.rconfig.State = action.payload.rconfig.State;
        }
      });
      return {
        ...state,
        hasFetched: true,
        // reportDefs: state.reportDefs,
      };
    case ActionTypes.UpdateReport:
      // state.reportDefs.filter((reportDef, index) => {
      //   if (reportDef.rconfig.ReportId === action.payload.rconfig.ReportId) {
      //     state.reportDefs[index] = action.payload;
      //   }
      // });
      return {
        ...state,
        hasFetched: false,
        reportDefs: state.reportDefs,
      };
    case ActionTypes.DeleteReport:
      return {
        ...state,
        hasFetched: true,
        reportDefs: state.reportDefs.filter((reportDef, index) => reportDef.rconfig.ReportId !== action.payload),
      };
    case ActionTypes.SetReportSearchQuery:
      return { ...state, searchQuery: action.payload };

    default:
      return state;
  }
};

export const initialStateReport: ReportState = {
  reportDef: {} as ReportDef,
  hasReports: false,
};

export const reportReducer = (state = initialStateReport, action: Action): ReportState => {
  switch (action.type) {
    case ActionTypes.LoadReport:
      return { ...state, hasReports: true, reportDef: action.payload };

    default:
      return state;
  }
};

export const initialDashboard: DashBoardState = {
  dboards: [] as DashboardModel[],
  hasFetched: false,
  searchQuery: '',
};

export const dashboardReducer = (state = initialDashboard, action: Action): DashBoardState => {
  switch (action.type) {
    case ActionTypes.LoadDashBoardReports:
      return { ...state, hasFetched: true, dboards: action.payload };
    case ActionTypes.SetDashBoardSearchQuery:
      return { ...state, searchQuery: action.payload };
    default:
      return state;
  }
};

export default {
  reportDefs: reportDefsReducer,
  reportDef: reportReducer,
  dboards: dashboardReducer,
};
