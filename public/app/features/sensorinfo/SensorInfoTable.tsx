import React, { FC } from 'react';
import { SensorInfo } from './SensorInfoTypes';

export interface Props {
  sensorInfos: SensorInfo[];
}

const SensorInfosTable: FC<Props> = props => {
  const { sensorInfos } = props;

  return (
    <table style={{ marginLeft: '-60px' }} className="filter-table form-inline">
      <thead>
        <tr>
          <th>Sensor Name</th>
          <th>Machine Status</th>
          <th>IP Address</th>
          <th>Sensor Type</th>
          <th>Sensor Status</th>
          <th>Interface Name</th>
          <th>Interface Status</th>
        </tr>
      </thead>
      <tbody>
        {sensorInfos.map((sensorInfo, index) => {
          return (
            <tr key={`${sensorInfo.sensorId}-${index}`}>
              <td>
                <a
                  href={`/sensorinfo/edit/${sensorInfo.sensorId}/type/${sensorInfo.sensorType}/interface/${sensorInfo.interfaceId}`}
                >
                  <span className="ellipsis">{sensorInfo.sensorName}</span>
                </a>
              </td>
              <td>
                {sensorInfo.machineOnline && <i className="fa fa-check" bs-tooltip="'Machine Status: Online'"></i>}
                {!sensorInfo.machineOnline && <i className="fa fa-close" bs-tooltip="'Machine Status: Offline'"></i>}
              </td>
              <td>
                <div style={{ width: '330px', overflow: 'hidden' }}>{sensorInfo.ipAddresses}</div>
              </td>
              <td>
                <a
                  href={`/sensorinfo/edit/${sensorInfo.sensorId}/type/${sensorInfo.sensorType}/interface/${sensorInfo.interfaceId}`}
                >
                  {sensorInfo.sensorTypeDescription}
                </a>
              </td>
              <td>
                {sensorInfo.sensorOnline && <i className="fa fa-check" bs-tooltip="'Sensor Status: Online'"></i>}
                {!sensorInfo.sensorOnline && <i className="fa fa-close" bs-tooltip="'Sensor Status: Offline'"></i>}
              </td>
              <td>
                <a
                  href={`/sensorinfo/edit/${sensorInfo.sensorId}/type/${sensorInfo.sensorType}/interface/${sensorInfo.interfaceId}`}
                >
                  {sensorInfo.interfaceName}
                </a>
              </td>
              <td>
                {sensorInfo.interfaceOnline && <i className="fa fa-check" bs-tooltip="'Interface Status: Online'"></i>}
                {!sensorInfo.interfaceOnline && (
                  <i className="fa fa-close rediconcolor" bs-tooltip="'Interface Status: Offline'"></i>
                )}
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
};

export default SensorInfosTable;
