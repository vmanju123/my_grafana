export interface InterfaceDetails {
  interfaceId: number;
  interfaceName: string;
}

export interface PacketDetails {
  sensorId: string;
  sensorName: string;
  interfaceDetails: InterfaceDetails[];
  startTime: number;
  endTime: number;
}

export interface PacketDetailsState {
  packetDetails: PacketDetails[];
  hasFetched: boolean;
  searchQuery: string;
}
