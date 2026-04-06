import React, { FC } from 'react';
import { RouterConfig } from '../../../serverConfigTypes';
import { CoreEvents } from 'app/types';
import appEvents from 'app/core/app_events';
import '../../../style/host_popup.css';

interface Props {
  routerConfigs: RouterConfig[];
  deleteConf: any;
}
export const RouterList: FC<Props> = props => {
  const { routerConfigs } = props;

  let deleteRouterConfig = (routerConf: RouterConfig) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + routerConf.hostname + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        props.deleteConf(routerConf.id);
      },
    });
  };

  return (
    <div>
      <table className="filter-table form-inline">
        <thead>
          <tr>
            <th>Device IP</th>
            <th>SNMP Version</th>
            <th>Sensor Name</th>
            <th>Access Port</th>
            <th>Trap Port</th>
            <th>Profile</th>
            <th>Delete</th>
          </tr>
        </thead>
        <tbody>
          {routerConfigs.map((routerConf, index) => {
            return (
              <tr key={`${routerConf.id}-${index}`}>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.hostname}</a>
                </td>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.version}</a>
                </td>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.sensor_name}</a>
                </td>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.accessport}</a>
                </td>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.trap_port}</a>
                </td>
                <td>
                  <a href={`entityconfig/snmp/${routerConf.id}`}>{routerConf.profile}</a>
                </td>
                <td>
                  <span
                    className="close-center"
                    style={{ fontSize: '40px' }}
                    onClick={() => deleteRouterConfig(routerConf)}
                  >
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
