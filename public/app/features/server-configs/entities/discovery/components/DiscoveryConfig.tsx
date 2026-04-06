import React, { FC, useState, useEffect } from 'react';
import { CoreEvents } from 'app/types';
import appEvents from 'app/core/app_events';
import { LinkButton } from '@grafana/ui';
import { DiscoveryConfig } from '../../../serverConfigTypes';
import { loadDiscoveryConfigList, deleteDiscoveryConfig } from '../../../state/actions';
import PageLoader from 'app/core/components/PageLoader/PageLoader';

interface Props {
  discoveryConfList: DiscoveryConfig[];
  loadDiscoveryConfigList: typeof loadDiscoveryConfigList;
  deleteDiscoveryConfig: typeof deleteDiscoveryConfig;
}

export const DiscoveryConf: FC<Props> = props => {
  const [discoveryConfList] = useState(props.discoveryConfList);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    props.loadDiscoveryConfigList();
  }, [discoveryConfList]);

  let deleteConf = async (id: any) => {
    setLoading(true);
    await props.deleteDiscoveryConfig(id);
    await props.loadDiscoveryConfigList();
    setLoading(false);
  };

  let deleteDiscoveryConfigLcl = (disConf: DiscoveryConfig) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + disConf.sensor_name + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        deleteConf(disConf.id);
      },
    });
  };

  return (
    <div>
      <div className="gf-form-inline">
        <h2>Discovery Configuration</h2>
        {/* search config */}
        <div className="page-action-bar__spacer" />
        <LinkButton size="xs" icon="plus" href="entityconfig/discovery/new">
          Add new
        </LinkButton>
      </div>
      <br></br>
      {loading && <PageLoader />}
      {!loading && (
        <table className="filter-table form-inline">
          <thead>
            <tr>
              <th>Sensor Name</th>
              <th>Subnets</th>
              <th>Port Discovery</th>
              <th>Instrumentation</th>
              <th>Timeout</th>
              <th>Schedule</th>
              <th>Delete</th>
            </tr>
          </thead>
          <tbody>
            {props.discoveryConfList.map((disConf, index) => {
              return (
                <tr key={`${disConf.id}-${index}`}>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.sensor_name}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.subnets}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.discovery_type}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.instrumentation}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.host_timeout_value}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/discovery/${disConf.id}`}>{disConf.schedule}</a>
                  </td>
                  <td>
                    <span
                      className="close-center"
                      style={{ fontSize: '40px' }}
                      onClick={() => deleteDiscoveryConfigLcl(disConf)}
                    >
                      &#215;
                    </span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
    </div>
  );
};
