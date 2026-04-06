export interface SensorInfo {
  sensorId: number;
  sensorName: string;
  sensorType: number;
  sensorTypeDescription: string;
  sensorConfig: string;
  ipAddresses: string;
  model: string;
  os: string;
  monitorAdapter: string;
  swVersion: string;
  memoryLimit: number;
  cpuLimit: number;
  totalMemory: number;
  totalCpu: number;
  interfaceId: number;
  interfaceName: string;
  interfaceSpeed: number;

  machineOnline: boolean;
  sensorOnline: boolean;
  interfaceOnline: boolean;
}

export interface SensorDetails {
  sensorId: number;
  sensorName: string;
}

export interface SensorConfig {
  sensorId: number;
  sensorType: number;
  config: string;
  cpuLimit: number;
  memoryLimit: number;
}

export interface InterfaceDetails {
  sensorId: number;
  sensorName: string;
  sensorType: number;
  sensorTypeDescription: string;
  interfaceId: number;
  interfaceSpeed: number;
  interfaceName: string;
}

export interface SensorInfoState {
  sensorInfos: SensorInfo[];
  searchQuery: string;
  hasFetched: boolean;
}
