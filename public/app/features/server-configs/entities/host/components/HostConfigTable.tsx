import React, { FC } from 'react';
import { ServerConfig } from '../../../serverConfigTypes';
import { CoreEvents } from 'app/types';
import appEvents from 'app/core/app_events';
import '../../../style/host_popup.css';

interface Props {
  serverConfig: ServerConfig[];
  deleteConf: any;
}

export const HostConfigTable: FC<Props> = props => {
  const { serverConfig } = props;

  let deleteHostConfig = (srvcnf: ServerConfig) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + srvcnf.hostname + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        props.deleteConf(srvcnf.id);
      },
    });
  };

  return (
    <div>
      <table className="filter-table form-inline">
        <thead>
          <tr>
            <th>Host Name</th>
            <th>Config Type</th>
            <th>Sensor / Platform</th>
            <th>Access Port</th>
            <th>Protocol</th>
            <th>User Name</th>
            <th>Domain</th>
            <th>Delete</th>
          </tr>
        </thead>
        <tbody>
          {serverConfig.map((srvcnf, index) => {
            return (
              <tr key={`${srvcnf.id}-${index}`}>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.hostname}</a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.name}</a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>
                    {srvcnf.host_sensor_name ? srvcnf.host_sensor_name : srvcnf.ncm_platform}
                  </a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.accessport}</a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.protocol}</a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.host_username}</a>
                </td>
                <td>
                  <a href={`entityconfig/host/${srvcnf.id}`}>{srvcnf.host_domain}</a>
                </td>
                <td>
                  <span className="close-center" style={{ fontSize: '40px' }} onClick={() => deleteHostConfig(srvcnf)}>
                    &#215;
                  </span>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
