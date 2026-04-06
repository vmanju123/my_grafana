import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { ThunkResult } from 'app/types';
import { ReportDef } from '../ReportTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { updateLocation } from 'app/core/actions';
import { DashboardModel } from 'app/features/dashboard/state';

export enum ActionTypes {
  LoadReportDefs = 'LOAD_REPORT_DEF',
  SetReportSearchQuery = 'SET_REPORT_SEARCH_QUERY',
  LoadReport = 'LOAD_REPORT',
  UpdateReportState = 'UPDATE_REPORT_STATE',
  UpdateReport = 'UPDATE_REPORT',
  DeleteReport = 'DELETE_REPORT',
  LoadDashBoardReports = 'LOAD_DASHBOARD_REPORT',
  SetDashBoardSearchQuery = 'SET_DASHBOARD_SEARCH_QUERY',
}

export interface LoadReportDefAction {
  type: ActionTypes.LoadReportDefs;
  payload: ReportDef[];
}

export interface SetReportSearchQueryAction {
  type: ActionTypes.SetReportSearchQuery;
  payload: string;
}

export interface LoadReportAction {
  type: ActionTypes.LoadReport;
  payload: ReportDef;
}

export interface LoadDashboradsAction {
  type: ActionTypes.LoadDashBoardReports;
  payload: DashboardModel[];
}

export interface DeleteReportAction {
  type: ActionTypes.DeleteReport;
  payload: string;
}

export interface UpdateReportStateAction {
  type: ActionTypes.UpdateReportState;
  payload: ReportDef;
}

export interface UpdateReportAction {
  type: ActionTypes.UpdateReport;
  payload: ReportDef;
}

export interface SetDashBoardSearchQueryAction {
  type: ActionTypes.SetDashBoardSearchQuery;
  payload: string;
}

export const reportDefsLoaded = (reportDefs: ReportDef[]): LoadReportDefAction => ({
  type: ActionTypes.LoadReportDefs,
  payload: reportDefs,
});

export const reportDefdeleted = (reportId: string): DeleteReportAction => ({
  type: ActionTypes.DeleteReport,
  payload: reportId,
});

export const reportDefsUpdated = (reportDef: ReportDef): UpdateReportStateAction => ({
  type: ActionTypes.UpdateReportState,
  payload: reportDef,
});

export const reportDefUpdated = (reportDef: ReportDef): UpdateReportAction => ({
  type: ActionTypes.UpdateReport,
  payload: reportDef,
});

export const dashboardsLoaded = (dboards: DashboardModel[]): LoadDashboradsAction => ({
  type: ActionTypes.LoadDashBoardReports,
  payload: dboards,
});

export const setReportSearchQuery = (query: string): SetReportSearchQueryAction => ({
  type: ActionTypes.SetReportSearchQuery,
  payload: query,
});

export const setDashBoardSearchQueryc = (query: string): SetDashBoardSearchQueryAction => ({
  type: ActionTypes.SetDashBoardSearchQuery,
  payload: query,
});

export const reportLoaded = (reportDef: ReportDef): LoadReportAction => ({
  type: ActionTypes.LoadReport,
  payload: reportDef,
});

export type Action =
  | LoadReportDefAction
  | SetReportSearchQueryAction
  | SetDashBoardSearchQueryAction
  | LoadReportAction
  | LoadDashboradsAction
  | DeleteReportAction
  | UpdateReportStateAction
  | UpdateReportAction;

type ThunkResultLcl<R> = ThunkAction<R, StoreState, undefined, Action>;

export function setDashBoardSearchQuery(query: string): ThunkResultLcl<void> {
  return async dispatch => {
    await dispatch(setDashBoardSearchQueryc(query));
  };
}

export function loadReportDefs(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('/api/report/getall')
      .then(reportDefs => {
        if (reportDefs !== null) {
          dispatch(reportDefsLoaded(reportDefs));
        } else {
          dispatch(reportDefsLoaded([]));
        }
      })
      .catch(error => {
        // appEvents.removeAllListeners();
        dispatch(reportDefsLoaded([]));
      });
  };
}

export function getAllDashboards(): ThunkResultLcl<void> {
  return async dispatch => {
    const dboards = await getBackendSrv().get(`api/search`);
    dispatch(dashboardsLoaded(dboards));
  };
}

export function loadReport(reportId: any): ThunkResultLcl<void> {
  return async dispatch => {
    const reportDef = await getBackendSrv().get('/api/report/' + reportId);
    dispatch(reportLoaded(reportDef));
  };
}

export function createNewReport(reportDef: any): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .post(`/api/report/new`, reportDef)
        .then(async () => {
          dispatch(reportDefsLoaded([]));
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Report created']);
              dispatch(updateLocation({ path: 'report' }));
            }, 100)
          );
        });
      // dispatch(updateLocation({ path: 'report' }));
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function updateReport(reportId: any, reportDef: ReportDef): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .put(`/api/report/` + reportId, reportDef)
        .then(async newreportDef => {
          dispatch(reportDefsLoaded([]));
          // console.log('newreportDef', newreportDef);
          // dispatch(reportDefUpdated(newreportDef));
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Report Updated']);
              dispatch(updateLocation({ path: 'report' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function updateReportState(reportId: any, state: string): ThunkResult<void> {
  return async dispatch => {
    try {
      const reportDef = await getBackendSrv().get(`api/report/` + state + `/` + reportId);
      dispatch(reportDefsUpdated(reportDef));
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function removeReportDef(reportId: any): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/api/report/' + reportId)
      .catch((err: any) => {
        if (err.data && err.data.errMessage) {
          appEvents.emit(AppEvents.alertError, ['Error', err.data.errMessage]);
        } else {
          appEvents.emit(AppEvents.alertError, ['Error', err]);
        }
      });
    dispatch(reportDefdeleted(reportId));
  };
}
