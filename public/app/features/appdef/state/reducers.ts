import { AppDefsState, AppDef } from './../AppDefTypes';
import { Action, ActionTypes } from './actions';

export const initialState: AppDefsState = {
  appDefs: [] as AppDef[],
  searchQuery: '',
  hasFetched: false,
};

export const appDefsReducer = (state = initialState, action: Action): AppDefsState => {
  switch (action.type) {
    case ActionTypes.LoadAppDefs:
      return { ...state, hasFetched: true, appDefs: action.payload };

    case ActionTypes.SetAppDefsSearchQuery:
      return { ...state, searchQuery: action.payload };
  }

  return state;
};

export default {
  appDefs: appDefsReducer,
};
