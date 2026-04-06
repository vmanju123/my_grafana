import { SensorInfoState, SensorInfo } from './../SensorInfoTypes';
import { Action, ActionTypes } from './actions';

export const initialState: SensorInfoState = {
  sensorInfos: [] as SensorInfo[],
  searchQuery: '',
  hasFetched: false,
};

export const sensorInfosReducer = (state = initialState, action: Action): SensorInfoState => {
  switch (action.type) {
    case ActionTypes.LoadSensorInfos:
      return { ...state, hasFetched: true, sensorInfos: action.payload };

    case ActionTypes.SetSensorInfosSearchQuery:
      return { ...state, searchQuery: action.payload };
  }

  return state;
};

export default {
  sensorInfos: sensorInfosReducer,
};
