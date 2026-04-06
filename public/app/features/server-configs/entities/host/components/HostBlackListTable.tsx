import React, { FC } from 'react';
import { useState, useEffect } from 'react';
import Page from 'app/core/components/Page/Page';
import { EntityBlacklist } from '../../../serverConfigTypes';
import '../../../style/host_popup.css';

interface Props {
  blackList: EntityBlacklist[];
}

export const HostBlackListTable: FC<Props> = props => {
  const { blackList } = props;
  const [showLoading, setShowLoading] = useState(true);

  useEffect(() => {
    setShowLoading(true);
    const timeId = setTimeout(() => {
      setShowLoading(false);
    }, 200);
    return () => {
      clearTimeout(timeId);
    };
  }, [blackList]);

  return (
    <Page.Contents isLoading={showLoading}>
      <div>
        <table style={{ marginLeft: '-140px' }} className="filter-table form-inline">
          <thead>
            <tr>
              <th>S.No</th>
              <th>Status</th>
              <th>FileName</th>
              <th>LineNo</th>
              <th>Domain</th>
              <th>SensorName</th>
              <th>DateUploaded</th>
            </tr>
          </thead>
          <tbody>
            {blackList.map((fileDt, index) => {
              return (
                <tr key={`${fileDt.id}-${index}`}>
                  <td>
                    <a>{fileDt.id}</a>
                  </td>
                  <td>
                    <a>{fileDt.status}</a>
                  </td>
                  <td>
                    <a>{fileDt.csv_filename}</a>
                  </td>
                  <td>
                    <a>{fileDt.line_no}</a>
                  </td>
                  <td>
                    <a>{fileDt.domain}</a>
                  </td>
                  <td>
                    <a>{fileDt.sensor_name}</a>
                  </td>
                  <td>
                    <a>{fileDt.date_uploaded}</a>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </Page.Contents>
  );
};
