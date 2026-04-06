import { ServiceDefsState, ServiceDef } from '../ServiceDefTypes';
import { Action, ActionTypes } from './actions';

export const initialState: ServiceDefsState = {
  serviceDefs: [] as ServiceDef[],
  searchQuery: '',
  hasFetched: false,
};

export const serviceDefsReducer = (state = initialState, action: Action): ServiceDefsState => {
  switch (action.type) {
    case ActionTypes.LoadServiceDefs:
      return { ...state, hasFetched: true, serviceDefs: action.payload };

    case ActionTypes.SetServiceDefsSearchQuery:
      return { ...state, searchQuery: action.payload };
  }
  return state;
};

export default {
  serviceDefs: serviceDefsReducer,
};
