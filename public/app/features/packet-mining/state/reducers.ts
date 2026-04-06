import { PacketDetailsState, PacketDetails } from '../PacketModel';
import { Action, ActionTypes } from './actions';

export const initialState: PacketDetailsState = {
  packetDetails: [] as PacketDetails[],
  searchQuery: '',
  hasFetched: false,
};

export const packetDetailsReducer = (state = initialState, action: Action): PacketDetailsState => {
  switch (action.type) {
    case ActionTypes.LoadSensorDetails:
      return { ...state, hasFetched: true, packetDetails: action.payload };
    case ActionTypes.SetSensorSearchQuery:
      return { ...state, searchQuery: action.payload };
    default:
      return state;
  }
};

export default {
  packetDetails: packetDetailsReducer,
};
