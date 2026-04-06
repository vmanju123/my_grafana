import React, { FC } from 'react';
import { ReportDetails } from '../ReportTypes';

interface Props {
  reportDetails: ReportDetails[];
  closePopup: () => void;
}

export const ReportHist: FC<Props> = props => {
  const { reportDetails } = props;
  const { closePopup } = props;

  const download = async (filename: any, fileId: any, reportId: any, format: string) => {
    var url = new URL(window.location.protocol + '//' + window.location.host);
    url.pathname = 'api/report/download/scheduled/v2/' + reportId + '/' + fileId;
    // window.open(url.toString());
    var link = document.createElement('a');
    link.download = filename;
    link.href = url.toString();
    link.click();
  };

  const getTime = (timestamp: number) => {
    return new Date(new Date(timestamp * 1000).setSeconds(0, 0)).toLocaleString();
  };

  return (
    <div className="modal-report">
      <div className="modal_content">
        <span className="close" style={{ fontSize: '40px', marginTop: '-15px' }} onClick={closePopup}>
          &#215;
        </span>
        {reportDetails.length <= 0 && (
          <h1 style={{ textAlign: 'center', fontSize: '15px', margin: '60px' }}>No files to show</h1>
        )}
        {reportDetails.length > 0 && (
          <table
            className="filter-table form-inline"
            style={{ height: '65vmin', width: '100%', overflowY: 'scroll', display: 'block' }}
          >
            <thead>
              <tr>
                <th style={{ textAlign: 'center' }}>File</th>
                <th style={{ textAlign: 'center' }}>Type</th>
                <th style={{ textAlign: 'center' }}>
                  Size
                  {/* <table className="filter-table form-inline">
                    <thead>
                      <tr>
                        <th style={{ textAlign: 'center', fontSize: '12px' }}>pdf</th>
                        <th style={{ textAlign: 'center', fontSize: '12px' }}>xlsx</th>
                      </tr>
                    </thead>
                  </table> */}
                </th>
                <th style={{ textAlign: 'center' }}>Status</th>
                <th style={{ textAlign: 'center' }}>Local Time</th>
                <th style={{ textAlign: 'center' }}>
                  Download
                  {/* <table className="filter-table form-inline">
                    <thead>
                      <tr>
                        <th style={{ textAlign: 'center', fontSize: '12px' }}>pdf</th>
                        <th style={{ textAlign: 'center', fontSize: '12px' }}>xlsx</th>
                      </tr>
                    </thead>
                  </table> */}
                </th>
              </tr>
            </thead>
            <tbody>
              {reportDetails.map((reportDet, i) => {
                return (
                  <tr key={`${reportDet.ReportId}=${i}`}>
                    <td style={{ width: '10%', overflow: 'hidden' }}>{reportDet.FileName}</td>
                    <td style={{ textAlign: 'center' }}>
                      {reportDet.FileType}
                      {/* <table className="filter-table form-inline">
                        <thead>
                          <tr>
                            <th style={{ textAlign: 'center' }}>{reportDet.hasPdf && reportDet.PdfSize}</th>
                            <th style={{ textAlign: 'center' }}>
                              {!reportDet.hasPdf && <div style={{ marginRight: '35px' }}></div>}
                            </th>
                            <th style={{ textAlign: 'center' }}>{reportDet.hasXlsx && reportDet.XlsxSize}</th>
                          </tr>
                        </thead>
                      </table> */}
                    </td>
                    <td style={{ textAlign: 'center' }}>{reportDet.FileSize}</td>
                    <td style={{ textAlign: 'center' }}>{reportDet.Status}</td>
                    <td style={{ textAlign: 'center' }}>{getTime(reportDet.Timestamp)}</td>
                    <td style={{ textAlign: 'center' }}>
                      <i
                        style={{ fontSize: '18px' }}
                        className="fa fa-download download"
                        onClick={() =>
                          download(reportDet.FileName, reportDet.FileId, reportDet.ReportId, reportDet.FileType)
                        }
                      ></i>
                      {/* <table className="filter-table form-inline">
                        <thead>
                          <tr>
                            <th>
                              {reportDet.hasPdf && (
                                <i
                                  style={{ fontSize: '18px' }}
                                  className="fa fa-download download"
                                  onClick={() =>
                                    download(reportDet.FileName, reportDet.FilePdfId, reportDet.ReportId, 'pdf')
                                  }
                                ></i>
                              )}
                            </th>
                            <th style={{ textAlign: 'center' }}>
                              {reportDet.hasXlsx && (
                                <i
                                  style={{ fontSize: '18px', marginRight: '30px' }}
                                  className="fa fa-download download"
                                  onClick={() =>
                                    download(reportDet.FileName, reportDet.FileXlsxId, reportDet.ReportId, 'xlsx')
                                  }
                                ></i>
                              )}
                            </th>
                          </tr>
                        </thead>
                      </table> */}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
};
