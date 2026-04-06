import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { PacketDetails } from '../PacketModel';

export enum ActionTypes {
  LoadSensorDetails = 'LOAD_SENSOR_DETAILS',
  SetSensorSearchQuery = 'SET_SENSOR_SEARCH_QUERY',
  SetInterfaceSearchQuery = 'SET_INTERFACE_SEARCH_QUERY',
}

export interface LoadSensorDetailsAction {
  type: ActionTypes.LoadSensorDetails;
  payload: PacketDetails[];
}

export interface SetSensorSearchQueryAction {
  type: ActionTypes.SetSensorSearchQuery;
  payload: string;
}

export interface SetInterfaceSearchQueryAction {
  type: ActionTypes.SetInterfaceSearchQuery;
  payload: string;
}

export const sensorDetailsLoaded = (packetDetails: PacketDetails[]): LoadSensorDetailsAction => ({
  type: ActionTypes.LoadSensorDetails,
  payload: packetDetails,
});

export const setSensorSearchQuery = (query: string): SetSensorSearchQueryAction => ({
  type: ActionTypes.SetSensorSearchQuery,
  payload: query,
});

export const setInterfaceSearchQuery = (query: string): SetInterfaceSearchQueryAction => ({
  type: ActionTypes.SetInterfaceSearchQuery,
  payload: query,
});

export type Action = LoadSensorDetailsAction | SetSensorSearchQueryAction | SetInterfaceSearchQueryAction;

type ThunkResultLcl<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadsensorDetails(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/sensor/getall')
      .then(packetDetails => {
        if (packetDetails !== null) {
          dispatch(sensorDetailsLoaded(packetDetails));
        } else {
          dispatch(sensorDetailsLoaded([]));
        }
      })
      .catch(error => {
        dispatch(sensorDetailsLoaded([]));
      });
  };
}

export function setSensorSearchQueryfn(query: string): ThunkResultLcl<void> {
  return async dispatch => {
    await dispatch(setSensorSearchQuery(query));
  };
}

export function setInterfaceSearchQueryfn(query: string): ThunkResultLcl<void> {
  return async dispatch => {
    await dispatch(setInterfaceSearchQuery(query));
  };
}
