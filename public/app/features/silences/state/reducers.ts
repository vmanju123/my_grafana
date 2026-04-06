import { SilencesState, Silences } from '../silencesType';
import { Action, ActionTypes } from './actions';

export const initialState: SilencesState = {
  silences: {} as Silences,
  hasFetched: false,
};

export const silencesReducer = (state = initialState, action: Action): SilencesState => {
  switch (action.type) {
    case ActionTypes.LoadSilences:
      return { ...state, hasFetched: true, silences: action.payload };
    case ActionTypes.UpdateSilences:
      return { ...state, hasFetched: false, silences: state.silences };
    default:
      return state;
  }
};

export default {
  silences: silencesReducer,
};
