import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { ThunkResult } from 'app/types';
import { Silences } from '../silencesType';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export enum ActionTypes {
  LoadSilences = 'LOAD_SILENCES',
  // AddSilences = 'ADD_SILENCES',
  UpdateSilences = 'UPDATE_SILENCES',
}

export interface LoadSilencesAction {
  type: ActionTypes.LoadSilences;
  payload: Silences;
}

// export interface AddSilencesAction {
//     type: ActionTypes.AddSilences;
//     payload: Silences;
// }

export interface UpdateSilencesAction {
  type: ActionTypes.UpdateSilences;
  payload: Silences;
}

export const silencesLoaded = (silences: Silences): LoadSilencesAction => ({
  type: ActionTypes.LoadSilences,
  payload: silences,
});

export const silencesUpdated = (silences: Silences): UpdateSilencesAction => ({
  type: ActionTypes.UpdateSilences,
  payload: silences,
});

export type Action = LoadSilencesAction | UpdateSilencesAction;

type ThunkResultLcl<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadSilences(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('/api/silences')
      .then(silences => {
        if (silences !== null) {
          dispatch(silencesLoaded(silences));
        } else {
          dispatch(silencesLoaded({} as any));
        }
      })
      .catch(error => {
        dispatch(silencesLoaded({} as any));
      });
  };
}

export function newSilences(silences: Silences): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .post(`/api/silences`, silences)
      .then(silences => {
        // if (silences !== null) {
        appEvents.emit(AppEvents.alertSuccess, ['Silence Created']);
        dispatch(silencesLoaded(silences));
        // } else {
        //   appEvents.emit(AppEvents.alertSuccess, ['Unable to create Silence']);
        //   dispatch(silencesLoaded({} as any));
        // }
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to create Silence']);
        // dispatch(silencesLoaded({} as any));
      });
  };
}

export function updateSilences(silences: Silences): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .put('/api/silences', silences)
      .then(silences => {
        appEvents.emit(AppEvents.alertSuccess, ['Silence Updated']);
        dispatch(silencesLoaded(silences));
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to update Silence']);
        // dispatch(silencesLoaded({} as any));
      });
  };
}
