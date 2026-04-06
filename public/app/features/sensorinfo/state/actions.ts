import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { SensorInfo } from '../SensorInfoTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export enum ActionTypes {
  LoadSensorInfos = 'LOAD_SENSORINFOS',
  SetSensorInfosSearchQuery = 'SET_SENSORINFOS_SEARCH_QUERY',
}

export interface LoadSensorInfosAction {
  type: ActionTypes.LoadSensorInfos;
  payload: SensorInfo[];
}

export interface SetSensorInfosSearchQueryAction {
  type: ActionTypes.SetSensorInfosSearchQuery;
  payload: string;
}

const sensorInfosLoaded = (sensorInfos: SensorInfo[]): LoadSensorInfosAction => ({
  type: ActionTypes.LoadSensorInfos,
  payload: sensorInfos,
});

export const setSensorInfosSearchQuery = (query: string): SetSensorInfosSearchQueryAction => ({
  type: ActionTypes.SetSensorInfosSearchQuery,
  payload: query,
});

export type Action = LoadSensorInfosAction | SetSensorInfosSearchQueryAction;

type ThunkResult<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadSensorInfos(): ThunkResult<void> {
  return async dispatch => {
    const sensorInfos = await getBackendSrv().get('/face/sensor-info');
    dispatch(sensorInfosLoaded(sensorInfos));
  };
}

export function removeSensorInfo(appId: number): ThunkResult<void> {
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
    dispatch(loadSensorInfos());
  };
}
