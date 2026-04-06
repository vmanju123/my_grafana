import { getBackendSrv } from '@grafana/runtime';
import { StoreState } from 'app/types';
import { ThunkAction } from 'redux-thunk';
import { ServerConfig, EntityList, RouterConfig, DiscoveryConfig, UrlConfig } from '../serverConfigTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { updateLocation } from 'app/core/actions';
import { ThunkResult } from 'app/types';

export enum ActionTypes {
  LoadMenuEntities = 'LOAD_MENU_ENTITIES',
  LoadSelectedEntity = 'LOAD_SELECTED_ENTITY',
  LoadServerConfigHostList = 'LOAD_SERVER_CONFIG_HOST_LIST',
  LoadServerConfigHost = 'LOAD_SERVER_CONFIG_HOST',
  LoadRouterConfigList = 'LOAD_ROUTER_CONFIG_LIST',
  LoadRouterConfig = 'LOAD_ROUTER_CONFIG',
  LoadDiscoveryConfigList = 'LOAD_DISCOVERY_CONFIG_LIST',
  LoadDiscoveryConfig = 'LOAD_DISCOVERY_CONFIG',
  LoadUrlConfigList = 'LOAD_URL_CONFIG_LIST',
  LoadUrlConfig = 'LOAD_URL_CONFIG',
  SetHostSearchQuery = 'SET_HOST_SEARCH_QUERY',
  SetSnmpSearchQuery = 'SET_SNMP_SEARCH_QUERY',
  SetDiscoverySearchQuery = 'SET_DISCOVERY_SEARCH_QUERY',
  SetUrlSearchQuery = 'SET_URL_SEARCH_QUERY',
}

export interface LoadMenuEntitiesAction {
  type: ActionTypes.LoadMenuEntities;
  payLoad: EntityList;
}

export interface LoadSelectedEntityAction {
  type: ActionTypes.LoadSelectedEntity;
  payLoad: string;
}

export interface LoadServerConfigHostListAction {
  type: ActionTypes.LoadServerConfigHostList;
  payLoad: ServerConfig[];
}

export interface LoadServerConfigHostAction {
  type: ActionTypes.LoadServerConfigHost;
  payLoad: ServerConfig;
}

export interface LoadRouterConfigListAction {
  type: ActionTypes.LoadRouterConfigList;
  payLoad: RouterConfig[];
}

export interface LoadRouterConfigAction {
  type: ActionTypes.LoadRouterConfig;
  payLoad: RouterConfig;
}

export interface LoadDiscoveryConfigListAction {
  type: ActionTypes.LoadDiscoveryConfigList;
  payLoad: DiscoveryConfig[];
}

export interface LoadDiscoveryConfigAction {
  type: ActionTypes.LoadDiscoveryConfig;
  payLoad: DiscoveryConfig;
}

export interface LoadUrlConfigListAction {
  type: ActionTypes.LoadUrlConfigList;
  payLoad: UrlConfig[];
}

export interface LoadUrlConfigAction {
  type: ActionTypes.LoadUrlConfig;
  payLoad: UrlConfig;
}

export interface SetHostSearchQueryAction {
  type: ActionTypes.SetHostSearchQuery;
  payLoad: string;
}

export interface SetSnmpSearchQueryAction {
  type: ActionTypes.SetSnmpSearchQuery;
  payLoad: string;
}

export interface SetDiscoverySearchQueryAction {
  type: ActionTypes.SetDiscoverySearchQuery;
  payLoad: string;
}

export interface SetUrlSearchQueryAction {
  type: ActionTypes.SetUrlSearchQuery;
  payLoad: string;
}

export const setHostSearchQuery = (query: string): SetHostSearchQueryAction => ({
  type: ActionTypes.SetHostSearchQuery,
  payLoad: query,
});

export const setSnmpSearchQuery = (query: string): SetSnmpSearchQueryAction => ({
  type: ActionTypes.SetSnmpSearchQuery,
  payLoad: query,
});

export const setDiscoverySearchQuery = (query: string): SetDiscoverySearchQueryAction => ({
  type: ActionTypes.SetDiscoverySearchQuery,
  payLoad: query,
});

export const setUrlSearchQuery = (query: string): SetUrlSearchQueryAction => ({
  type: ActionTypes.SetUrlSearchQuery,
  payLoad: query,
});

export const menuEntitiesLoaded = (items: EntityList): LoadMenuEntitiesAction => ({
  type: ActionTypes.LoadMenuEntities,
  payLoad: items,
});

export const selectedEntityLoaded = (item: string): LoadSelectedEntityAction => ({
  type: ActionTypes.LoadSelectedEntity,
  payLoad: item,
});

export const serverConfigLoadedList = (items: ServerConfig[]): LoadServerConfigHostListAction => ({
  type: ActionTypes.LoadServerConfigHostList,
  payLoad: items,
});

export const serverConfigLoaded = (item: ServerConfig): LoadServerConfigHostAction => ({
  type: ActionTypes.LoadServerConfigHost,
  payLoad: item,
});

export const routerConfigLoadedList = (items: RouterConfig[]): LoadRouterConfigListAction => ({
  type: ActionTypes.LoadRouterConfigList,
  payLoad: items,
});

export const routerConfigLoaded = (items: RouterConfig): LoadRouterConfigAction => ({
  type: ActionTypes.LoadRouterConfig,
  payLoad: items,
});

export const discoveryConfigListLoaded = (items: DiscoveryConfig[]): LoadDiscoveryConfigListAction => ({
  type: ActionTypes.LoadDiscoveryConfigList,
  payLoad: items,
});

export const discoveryConfigLoaded = (items: DiscoveryConfig): LoadDiscoveryConfigAction => ({
  type: ActionTypes.LoadDiscoveryConfig,
  payLoad: items,
});

export const urlConfigListLoaded = (items: UrlConfig[]): LoadUrlConfigListAction => ({
  type: ActionTypes.LoadUrlConfigList,
  payLoad: items,
});

export const urlConfigLoaded = (items: UrlConfig): LoadUrlConfigAction => ({
  type: ActionTypes.LoadUrlConfig,
  payLoad: items,
});

export type Action =
  | LoadMenuEntitiesAction
  | LoadSelectedEntityAction
  | LoadServerConfigHostListAction
  | LoadServerConfigHostAction
  | LoadRouterConfigListAction
  | LoadRouterConfigAction
  | LoadDiscoveryConfigListAction
  | LoadDiscoveryConfigAction
  | LoadUrlConfigListAction
  | LoadUrlConfigAction
  | SetHostSearchQueryAction
  | SetSnmpSearchQueryAction
  | SetDiscoverySearchQueryAction
  | SetUrlSearchQueryAction;

type ThunkResultLcl<R> = ThunkAction<R, StoreState, undefined, Action>;

export function loadAllMenuItems(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/serverconfig/entities')
      .then(items => {
        if (items !== null) {
          dispatch(menuEntitiesLoaded(items));
        } else {
          dispatch(menuEntitiesLoaded({} as any));
        }
      })
      .catch(error => {
        dispatch(menuEntitiesLoaded({} as any));
      });
  };
}

export function loadSelectedEntity(entity: string): ThunkResultLcl<void> {
  return async dispatch => {
    dispatch(selectedEntityLoaded(entity));
  };
}

export function loadServerConfigHostList(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/serverconfig/host')
      .then(items => {
        if (items !== null) {
          dispatch(serverConfigLoadedList(items));
        } else {
          dispatch(serverConfigLoadedList([]));
        }
      })
      .catch(error => {
        dispatch(serverConfigLoadedList([]));
      });
  };
}

export function loadServerConfigHost(confId: string): ThunkResultLcl<void> {
  if (!confId) {
    return dispatch => {
      dispatch(serverConfigLoaded({} as any));
    };
  }
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/serverconfig/host/' + confId)
      .then(items => {
        if (items !== null) {
          dispatch(serverConfigLoaded(items));
        } else {
          dispatch(serverConfigLoaded({} as any));
        }
      })
      .catch(error => {
        dispatch(serverConfigLoaded({} as any));
      });
  };
}

export function updateServerConfigHost(serverConfig: ServerConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .put(`/api/configs/serverconfig/host/` + serverConfig.id, serverConfig)
        .then(async items => {
          // dispatch(serverConfigLoadedList(items));
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Host Updated']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
      // dispatch(serverConfigLoadedList([]));
    }
  };
}

export function addServerConfigHost(serverConfig: ServerConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .post(`/api/configs/serverconfig/host`, serverConfig)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Host Added']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function deleteServerConfigHostById(id: string): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('api/configs/serverconfig/host/' + id)
      .then(async items => {
        await new Promise(f =>
          setTimeout(() => {
            appEvents.emit(AppEvents.alertSuccess, ['Host Deleted']);
            dispatch(updateLocation({ path: 'entityconfig' }));
          }, 100)
        );
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to delete host']);
      });
  };
}

export function updateServerConfigHostPwd(id: string, pwds: any) {
  getBackendSrv()
    .put('api/configs/serverconfig/host/' + id + '/password', pwds)
    .then(res => {
      appEvents.emit(AppEvents.alertSuccess, ['Password Updated']);
    })
    .catch(error => {
      // appEvents.emit(AppEvents.alertError, ['Unable to Update Password', error]);
    });
}

export function loadRouterConfigList(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/router')
      .then(items => {
        if (items !== null) {
          dispatch(routerConfigLoadedList(items));
        } else {
          dispatch(routerConfigLoadedList([]));
        }
      })
      .catch(error => {
        dispatch(routerConfigLoadedList([]));
      });
  };
}

export function loadRouterConfig(confId: string): ThunkResultLcl<void> {
  if (!confId) {
    return dispatch => {
      dispatch(routerConfigLoaded({} as any));
    };
  }
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/router/' + confId)
      .then(items => {
        if (items !== null) {
          dispatch(routerConfigLoaded(items));
        } else {
          dispatch(routerConfigLoaded({} as any));
        }
      })
      .catch(error => {
        dispatch(routerConfigLoaded({} as any));
      });
  };
}

export function addRouterConfig(routerConfig: RouterConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .post(`/api/configs/entity/router`, routerConfig)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Added']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function updateRouterConfig(routerConfig: RouterConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .put(`/api/configs/entity/router/` + routerConfig.id, routerConfig)
        .then(async items => {
          // dispatch(routerConfigLoadedList([]));
          // dispatch(routerConfigLoaded(items));
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Updated']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, ['unable to update configuration']);
      // dispatch(serverConfigLoadedList([]));
    }
  };
}

export function deleteRouterConfigById(id: string): ThunkResult<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('api/configs/entity/router/' + id)
      .then(async items => {
        await new Promise(f =>
          setTimeout(() => {
            appEvents.emit(AppEvents.alertSuccess, ['Host Deleted']);
            dispatch(updateLocation({ path: 'entityconfig' }));
          }, 100)
        );
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to delete configuration']);
      });
  };
}

export function updateRouterConfigAuthPwd(id: string, pwds: any) {
  getBackendSrv()
    .put('api/configs/entity/router/' + id + '/authconfig', pwds)
    .then(res => {
      appEvents.emit(AppEvents.alertSuccess, ['Password Updated']);
    })
    .catch(error => {
      // appEvents.emit(AppEvents.alertError, ['Unable to Update Password', error]);
    });
}

export function updateRouterConfigEncPwd(id: string, pwds: any) {
  getBackendSrv()
    .put('api/configs/entity/router/' + id + '/enconfig', pwds)
    .then(res => {
      appEvents.emit(AppEvents.alertSuccess, ['Password Updated']);
    })
    .catch(error => {
      // appEvents.emit(AppEvents.alertError, ['Unable to Update Password']);
    });
}

export function loadDiscoveryConfigList(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/discovery')
      .then(items => {
        if (items !== null) {
          dispatch(discoveryConfigListLoaded(items));
        } else {
          dispatch(discoveryConfigListLoaded([]));
        }
      });
  };
}

export function loadDiscoveryConfig(confId: string): ThunkResultLcl<void> {
  if (!confId) {
    return dispatch => {
      dispatch(discoveryConfigLoaded({} as any));
    };
  }
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/discovery/' + confId)
      .then(items => {
        if (items !== null) {
          dispatch(discoveryConfigLoaded(items));
        } else {
          dispatch(discoveryConfigLoaded({} as any));
        }
      });
  };
}

export function addDiscoveryConfig(discovery: DiscoveryConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .post(`/api/configs/entity/discovery`, discovery)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Added']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function updateDiscoveryConfig(discovery: DiscoveryConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .put(`/api/configs/entity/discovery/` + discovery.id, discovery)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Updated']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
      // dispatch(serverConfigLoadedList([]));
    }
  };
}

export function deleteDiscoveryConfig(id: string): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/api/configs/entity/discovery/' + id)
      .then(async items => {
        // dispatch(loadDiscoveryConfigList());
        appEvents.emit(AppEvents.alertSuccess, ['Configuration Deleted']);
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to delete configuration']);
      });
  };
}

export function loadUrlConfigList(): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/url')
      .then(items => {
        if (items !== null) {
          dispatch(urlConfigListLoaded(items));
        } else {
          dispatch(urlConfigListLoaded([]));
        }
      });
  };
}

export function loadUrlConfig(confId: string): ThunkResultLcl<void> {
  if (!confId) {
    return dispatch => {
      dispatch(urlConfigLoaded({} as any));
    };
  }
  return async dispatch => {
    await getBackendSrv()
      .get('api/configs/entity/url/' + confId)
      .then(items => {
        if (items !== null) {
          dispatch(urlConfigLoaded(items));
        } else {
          dispatch(urlConfigLoaded({} as any));
        }
      });
  };
}

export function addUrlConfig(urlConfig: UrlConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .post(`/api/configs/entity/url`, urlConfig)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Added']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function updateUrlConfig(urlConfig: UrlConfig): ThunkResult<void> {
  return async dispatch => {
    try {
      await getBackendSrv()
        .put(`/api/configs/entity/url/` + urlConfig.id, urlConfig)
        .then(async items => {
          await new Promise(f =>
            setTimeout(() => {
              appEvents.emit(AppEvents.alertSuccess, ['Configuration Updated']);
              dispatch(updateLocation({ path: 'entityconfig' }));
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error.data.error]);
    }
  };
}

export function deleteUrlConfig(id: string): ThunkResultLcl<void> {
  return async dispatch => {
    await getBackendSrv()
      .delete('/api/configs/entity/url/' + id)
      .then(async items => {
        // dispatch(loadUrlConfigList());
        appEvents.emit(AppEvents.alertSuccess, ['Configuration Deleted']);
      })
      .catch(error => {
        appEvents.emit(AppEvents.alertError, ['Unable to delete configuration']);
      });
  };
}
