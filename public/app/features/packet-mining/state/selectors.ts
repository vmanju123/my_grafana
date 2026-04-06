import { PacketDetailsState } from './../PacketModel';

export const getPacketDetails = (state: PacketDetailsState) => {
  return state.packetDetails;
};

export const getSensorSearchQuery = (state: PacketDetailsState) => state.searchQuery;
