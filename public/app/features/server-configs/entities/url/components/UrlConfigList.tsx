import React, { FC, useState, useEffect } from 'react';
import { CoreEvents } from 'app/types';
import appEvents from 'app/core/app_events';
import { LinkButton } from '@grafana/ui';
import { UrlConfig } from '../../../serverConfigTypes';
import { loadUrlConfigList, deleteUrlConfig } from '../../../state/actions';
import PageLoader from 'app/core/components/PageLoader/PageLoader';

interface Props {
  urlConfList: UrlConfig[];
  loadUrlConfigList: typeof loadUrlConfigList;
  deleteUrlConfig: typeof deleteUrlConfig;
}

export const UrlConf: FC<Props> = props => {
  const [urlConfList] = useState(props.urlConfList);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    props.loadUrlConfigList();
  }, [urlConfList]);

  let deleteConf = async (id: any) => {
    setLoading(true);
    await props.deleteUrlConfig(id);
    await props.loadUrlConfigList();
    setLoading(false);
  };

  let deleteUrlConfigLcl = (urlConf: UrlConfig) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + urlConf.url + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        deleteConf(urlConf.id);
      },
    });
  };

  return (
    <div>
      <div className="gf-form-inline">
        <h2>Misc Configuration</h2>
        {/* search config */}
        <div className="page-action-bar__spacer" />
        <LinkButton size="xs" icon="list-ul" href="entityconfig/url/import">
          Upload Configurations
        </LinkButton>
        <div className="" />
        <span className="width-2"></span>
        <LinkButton size="xs" icon="plus" href="entityconfig/url/new">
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
              <th>Profile</th>
              <th style={{ textAlign: 'center' }}>URL</th>
              <th>TLS Verification</th>
              <th>Interval</th>
            </tr>
          </thead>
          <tbody>
            {props.urlConfList.map((urlConf, index) => {
              return (
                <tr key={`${urlConf.id}-${index}`}>
                  <td>
                    <a href={`entityconfig/url/${urlConf.id}`}>{urlConf.sensorName}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/url/${urlConf.id}`}>{urlConf.profile}</a>
                  </td>
                  <td>
                    <div style={{ width: '400px', overflow: 'hidden' }}>
                      <a href={`entityconfig/url/${urlConf.id}`}>{urlConf.url}</a>
                    </div>
                  </td>
                  <td>
                    <a href={`entityconfig/url/${urlConf.id}`}>{urlConf.isTlsVerified.toString()}</a>
                  </td>
                  <td>
                    <a href={`entityconfig/url/${urlConf.id}`}>{urlConf.frequency_string}</a>
                  </td>
                  <td>
                    <span
                      className="close-center"
                      style={{ fontSize: '40px' }}
                      onClick={() => deleteUrlConfigLcl(urlConf)}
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
