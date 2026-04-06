import { Action, ActionTypes } from './actions';
import {
  EntityList,
  ServerConfig,
  ServerMenuState,
  ServerConfigListState,
  ServerConfigState,
  RouterConfig,
  RouterConfigListState,
  RouterConfigState,
  SelectedEntityState,
  DiscoveryConfig,
  DiscoveryConfigListState,
  DiscoveryConfigState,
  UrlConfig,
  UrlConfigListState,
  UrlConfigState,
} from '../serverConfigTypes';

export const initialState: ServerMenuState = {
  entities: {} as EntityList,
  hasFetched: false,
};

export const initialSelectedEntityState: SelectedEntityState = {
  entity: '',
};

export const initialHostConfigListState: ServerConfigListState = {
  serverConfigList: [] as ServerConfig[],
  searchQuery: '',
  hasFetched: false,
};

export const initialHostConfigState: ServerConfigState = {
  serverConfig: {} as ServerConfig,
  hasFetched: false,
};

export const initialRouterConfigListState: RouterConfigListState = {
  routerConfigList: [] as RouterConfig[],
  searchQuery: '',
  hasFetched: false,
};

export const initialRouterConfigState: RouterConfigState = {
  routerConfig: {} as RouterConfig,
  hasFetched: false,
};

export const initialDiscoveryConfigListState: DiscoveryConfigListState = {
  discoveryConfigList: [] as DiscoveryConfig[],
  searchQuery: '',
  hasFetched: false,
};

export const initialDiscoveryConfigState: DiscoveryConfigState = {
  discoveryConfig: {} as DiscoveryConfig,
  hasFetched: false,
};

export const initialUrlConfigListState: UrlConfigListState = {
  urlConfigList: [] as UrlConfig[],
  searchQuery: '',
  hasFetched: false,
};

export const initialUrlConfigState: UrlConfigState = {
  urlConfig: {} as UrlConfig,
  hasFetched: false,
};

export const menuItemsReducer = (state = initialState, action: Action): ServerMenuState => {
  switch (action.type) {
    case ActionTypes.LoadMenuEntities:
      return { ...state, hasFetched: true, entities: action.payLoad };
    default:
      return state;
  }
};

export const selectedEntityReducer = (state = initialSelectedEntityState, action: Action): SelectedEntityState => {
  switch (action.type) {
    case ActionTypes.LoadSelectedEntity:
      return { entity: action.payLoad };
    default:
      return state;
  }
};

export const serverConfigListReducer = (state = initialHostConfigListState, action: Action): ServerConfigListState => {
  switch (action.type) {
    case ActionTypes.LoadServerConfigHostList:
      return { ...state, hasFetched: true, serverConfigList: action.payLoad };
    case ActionTypes.SetHostSearchQuery:
      return { ...state, searchQuery: action.payLoad };
    default:
      return state;
  }
};

export const serverConfigReducer = (state = initialHostConfigState, action: Action): ServerConfigState => {
  switch (action.type) {
    case ActionTypes.LoadServerConfigHost:
      return { ...state, hasFetched: true, serverConfig: action.payLoad };
    default:
      return state;
  }
};

export const routerConfigListReducer = (
  state = initialRouterConfigListState,
  action: Action
): RouterConfigListState => {
  switch (action.type) {
    case ActionTypes.LoadRouterConfigList:
      return { ...state, hasFetched: true, routerConfigList: action.payLoad };
    case ActionTypes.SetSnmpSearchQuery:
      return { ...state, searchQuery: action.payLoad };
    default:
      return state;
  }
};

export const routerConfigReducer = (state = initialRouterConfigState, action: Action): RouterConfigState => {
  switch (action.type) {
    case ActionTypes.LoadRouterConfig:
      return { ...state, hasFetched: true, routerConfig: action.payLoad };
    default:
      return state;
  }
};

export const discoveryConfigListReducer = (
  state = initialDiscoveryConfigListState,
  action: Action
): DiscoveryConfigListState => {
  switch (action.type) {
    case ActionTypes.LoadDiscoveryConfigList:
      return { ...state, hasFetched: true, discoveryConfigList: action.payLoad };
    case ActionTypes.SetDiscoverySearchQuery:
      return { ...state, searchQuery: action.payLoad };
    default:
      return state;
  }
};

export const discoveryConfigReducer = (state = initialDiscoveryConfigState, action: Action): DiscoveryConfigState => {
  switch (action.type) {
    case ActionTypes.LoadDiscoveryConfig:
      return { ...state, hasFetched: true, discoveryConfig: action.payLoad };
    default:
      return state;
  }
};

export const urlConfigListReducer = (state = initialUrlConfigListState, action: Action): UrlConfigListState => {
  switch (action.type) {
    case ActionTypes.LoadUrlConfigList:
      return { ...state, hasFetched: true, urlConfigList: action.payLoad };
    case ActionTypes.SetUrlSearchQuery:
      return { ...state, searchQuery: action.payLoad };
    default:
      return state;
  }
};

export const urlConfigReducer = (state = initialUrlConfigState, action: Action): UrlConfigState => {
  switch (action.type) {
    case ActionTypes.LoadUrlConfig:
      return { ...state, hasFetched: true, urlConfig: action.payLoad };
    default:
      return state;
  }
};

export default {
  entities: menuItemsReducer,
  serverConfigList: serverConfigListReducer,
  serverConfig: serverConfigReducer,
  routerConfigList: routerConfigListReducer,
  routerConfig: routerConfigReducer,
  selectedEntity: selectedEntityReducer,
  discoveryConfigList: discoveryConfigListReducer,
  discoveryConfig: discoveryConfigReducer,
  urlConfigList: urlConfigListReducer,
  urlConfig: urlConfigReducer,
};
