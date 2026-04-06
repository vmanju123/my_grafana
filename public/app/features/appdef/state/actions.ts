import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { AppDef } from '../AppDefTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export enum ActionTypes {
  LoadAppDefs = 'LOAD_APPDEFS',
  SetAppDefsSearchQuery = 'SET_APPDEFS_SEARCH_QUERY',
}

export interface LoadAppDefsAction {
  type: ActionTypes.LoadAppDefs;
  payload: AppDef[];
}

export interface SetAppDefsSearchQueryAction {
  type: ActionTypes.SetAppDefsSearchQuery;
  payload: string;
}

const appDefsLoaded = (appDefs: AppDef[]): LoadAppDefsAction => ({
  type: ActionTypes.LoadAppDefs,
  payload: appDefs,
});

export const setAppDefsSearchQuery = (query: string): SetAppDefsSearchQueryAction => ({
  type: ActionTypes.SetAppDefsSearchQuery,
  payload: query,
});

export type Action = LoadAppDefsAction | SetAppDefsSearchQueryAction;

type ThunkResult<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadAppDefs(): ThunkResult<void> {
  return async dispatch => {
    const appDefs = await getBackendSrv().get('/face/app-defs');
    dispatch(appDefsLoaded(appDefs));
  };
}

export function removeAppDef(appId: number): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/face/app-def?appId=' + appId)
      .then(() => {
        appEvents.emit(AppEvents.alertSuccess, ['App Deleted Successfully']);
      })
      .catch((err: any) => {
        if (err.data && err.data.errMessage) {
          appEvents.emit(AppEvents.alertError, ['Error', err.data.errMessage]);
        } else {
          appEvents.emit(AppEvents.alertError, ['Error', err]);
        }
      });
    dispatch(loadAppDefs());
  };
}
