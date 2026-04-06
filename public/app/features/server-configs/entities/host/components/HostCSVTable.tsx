import React, { FC } from 'react';
import { useState, useEffect } from 'react';
import Page from 'app/core/components/Page/Page';
import { HostConfigCsvFile } from '../../../serverConfigTypes';
import '../../../style/host_popup.css';

interface Props {
  fileDetails: HostConfigCsvFile[];
}

export const HostCSVTable: FC<Props> = props => {
  const { fileDetails } = props;
  const [showLoading, setShowLoading] = useState(true);

  useEffect(() => {
    setShowLoading(true);
    const timeId = setTimeout(() => {
      setShowLoading(false);
    }, 200);
    return () => {
      clearTimeout(timeId);
    };
  }, [fileDetails]);

  return (
    <Page.Contents isLoading={showLoading}>
      <div>
        <table className="filter-table form-inline">
          <thead>
            <tr>
              <th>S.No</th>
              <th>Filename</th>
              <th>Count</th>
              <th>Success</th>
              <th>Invalid</th>
              <th>Date</th>
            </tr>
          </thead>
          <tbody>
            {fileDetails.map((fileDt, index) => {
              return (
                <tr key={`${fileDt.id}-${index}`}>
                  <td>
                    <a>{fileDt.id}</a>
                  </td>
                  <td>
                    <a>{fileDt.filename}</a>
                  </td>
                  <td>
                    <a>{fileDt.count}</a>
                  </td>
                  <td>
                    <a>{fileDt.success}</a>
                  </td>
                  <td>
                    <a>{fileDt.invalid}</a>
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
