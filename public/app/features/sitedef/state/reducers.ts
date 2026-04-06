import { SiteDefsState, SiteDef } from './../SiteDefTypes';
import { Action, ActionTypes } from './actions';

export const initialState: SiteDefsState = {
  siteDefs: [] as SiteDef[],
  searchQuery: '',
  hasFetched: false,
};

export const siteDefsReducer = (state = initialState, action: Action): SiteDefsState => {
  switch (action.type) {
    case ActionTypes.LoadSiteDefs:
      return { ...state, hasFetched: true, siteDefs: action.payload };

    case ActionTypes.SetSiteDefsSearchQuery:
      return { ...state, searchQuery: action.payload };
  }

  return state;
};

export default {
  siteDefs: siteDefsReducer,
};
