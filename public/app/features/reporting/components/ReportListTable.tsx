import React, { FC } from 'react';
import { ReportDef } from '../ReportTypes';
import { LinkButton } from '@grafana/ui';

interface Props {
  reportdefs: ReportDef[];
  changeReportState: (reportId: string, state: boolean) => void;
  deleteReport: (reportId: string, reportName: string) => void;
}

export const ReportListTable: FC<Props> = props => {
  const { reportdefs, changeReportState, deleteReport } = props;

  let getstate = (reportdef: ReportDef) => {
    if (reportdef.ReportType === 'schedule') {
      return reportdef.rconfig.State ? 'Enabled' : 'Disabled';
    }
    return;
  };

  let getStatusButton = (reportdef: ReportDef) => {
    if (reportdef.ReportType === 'schedule') {
      return (
        <button
          type="button"
          onClick={() => changeReportState(reportdef.rconfig.ReportId, !reportdef.rconfig.State)}
          className="btn btn-secondary mr-1 width-5"
        >
          {reportdef.rconfig.State ? 'Disable' : 'Enable'}
        </button>
      );
    }
    return;
  };

  return (
    <div>
      <table className="filter-table form-inline">
        <thead>
          <tr>
            <th>Report Name</th>
            <th>Dashboard Name</th>
            <th>Type</th>
            <th>Status</th>
            <th style={{ textAlign: 'center' }}>Edit</th>
            <th>Enable/Disable</th>
            <th style={{ textAlign: 'center' }}>Delete</th>
          </tr>
        </thead>
        <tbody>
          {reportdefs.map((reportdef, i) => {
            return (
              <tr key={`${reportdef.ReportName}-${i}`}>
                <td>{reportdef.ReportName}</td>
                <td>{reportdef.DashboardName}</td>
                <td>{reportdef.ReportType}</td>
                <td>{getstate(reportdef)}</td>
                <td>
                  <LinkButton
                    className="btn btn-secondary mr-1 width-5"
                    size="xs"
                    href={'/report/' + reportdef.rconfig.ReportId}
                  >
                    Edit
                  </LinkButton>
                </td>
                <td>{getStatusButton(reportdef)}</td>
                <td>
                  <button
                    type="button"
                    onClick={() => deleteReport(reportdef.rconfig.ReportId, reportdef.ReportName)}
                    className="btn btn-danger mr-1 width-5"
                  >
                    Delete
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
