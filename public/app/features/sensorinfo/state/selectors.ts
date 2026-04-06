import { SensorInfoState } from './../SensorInfoTypes';

export const getSensorInfos = (state: SensorInfoState) => {
  const regex = new RegExp(state.searchQuery, 'i');

  return state.sensorInfos.filter(sensorInfo => {
    return (
      regex.test('' + sensorInfo.sensorId) ||
      regex.test(sensorInfo.sensorName) ||
      regex.test('' + sensorInfo.interfaceId) ||
      regex.test('' + sensorInfo.interfaceName) ||
      regex.test(sensorInfo.sensorTypeDescription) ||
      regex.test('' + sensorInfo.sensorType) ||
      regex.test('' + sensorInfo.machineOnline) ||
      regex.test('' + sensorInfo.sensorOnline) ||
      regex.test('' + sensorInfo.interfaceOnline) ||
      regex.test(sensorInfo.model) ||
      regex.test(sensorInfo.os) ||
      regex.test(sensorInfo.monitorAdapter) ||
      regex.test(sensorInfo.swVersion)
    );
  });
};

export const getSensorInfosSearchQuery = (state: SensorInfoState) => state.searchQuery;
