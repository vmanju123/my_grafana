import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { ServiceDef } from '../ServiceDefTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export enum ActionTypes {
  LoadServiceDefs = 'LOAD_SERVICEDEFS',
  SetServiceDefsSearchQuery = 'SET_SERVICEDEFS_SEARCH_QUERY',
}

export interface LoadServiceDefsAction {
  type: ActionTypes.LoadServiceDefs;
  payload: ServiceDef[];
}

export interface SetServiceDefsSearchQueryAction {
  type: ActionTypes.SetServiceDefsSearchQuery;
  payload: string;
}

const serviceDefsLoaded = (serviceDefs: ServiceDef[]): LoadServiceDefsAction => ({
  type: ActionTypes.LoadServiceDefs,
  payload: serviceDefs,
});

export const setServiceDefsSearchQuery = (query: string): SetServiceDefsSearchQueryAction => ({
  type: ActionTypes.SetServiceDefsSearchQuery,
  payload: query,
});

export type Action = LoadServiceDefsAction | SetServiceDefsSearchQueryAction;

type ThunkResult<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadServiceDefs(): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('/api/config/service-defs')
      .then(serviceDefs => {
        dispatch(serviceDefsLoaded(serviceDefs));
      });
  };
}

export function removeServiceDef(id: string): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/api/config/service-def/' + id)
      .then(() => {
        appEvents.emit(AppEvents.alertSuccess, ['Service Deleted Successfully']);
      })
      .catch((err: any) => {
        if (err.data && err.data.errMessage) {
          appEvents.emit(AppEvents.alertError, ['Error', err.data.errMessage]);
        } else {
          appEvents.emit(AppEvents.alertError, ['Error', err]);
        }
      })
      .finally(() => {
        dispatch(loadServiceDefs());
      });
  };
}
