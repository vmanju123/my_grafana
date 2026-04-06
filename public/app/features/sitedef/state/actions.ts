import { ThunkAction } from 'redux-thunk';
import { StoreState } from '../../../types';
import { getBackendSrv } from '@grafana/runtime';
import { SiteDef } from '../SiteDefTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

export enum ActionTypes {
  LoadSiteDefs = 'LOAD_SITEDEFS',
  SetSiteDefsSearchQuery = 'SET_SITEDEFS_SEARCH_QUERY',
}

export interface LoadSiteDefsAction {
  type: ActionTypes.LoadSiteDefs;
  payload: SiteDef[];
}

export interface SetSiteDefsSearchQueryAction {
  type: ActionTypes.SetSiteDefsSearchQuery;
  payload: string;
}

const siteDefsLoaded = (siteDefs: SiteDef[]): LoadSiteDefsAction => ({
  type: ActionTypes.LoadSiteDefs,
  payload: siteDefs,
});

export const setSiteDefsSearchQuery = (query: string): SetSiteDefsSearchQueryAction => ({
  type: ActionTypes.SetSiteDefsSearchQuery,
  payload: query,
});

export type Action = LoadSiteDefsAction | SetSiteDefsSearchQueryAction;

type ThunkResult<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadSiteDefs(): ThunkResult<void> {
  return async dispatch => {
    const siteDefs = await getBackendSrv().get('/face/site-defs');
    dispatch(siteDefsLoaded(siteDefs));
  };
}

export function removeSiteDef(id: string): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/face/site-def?id=' + id)
      .then(() => {
        appEvents.emit(AppEvents.alertSuccess, ['Site Deleted Successfully']);
      })
      .catch((err: any) => {
        if (err.data && err.data.errMessage) {
          appEvents.emit(AppEvents.alertError, ['Error', err.data.errMessage]);
        } else {
          appEvents.emit(AppEvents.alertError, ['Error', err]);
        }
      });
    dispatch(loadSiteDefs());
  };
}
