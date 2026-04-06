import React, { FC, useState } from 'react';
import Page from 'app/core/components/Page/Page';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { getBackendSrv } from '@grafana/runtime';
import { HostCSVTable } from './HostCSVTable';
import { HostBlackListTable } from './HostBlackListTable';
import { LinkButton } from '@grafana/ui';
import PageLoader from 'app/core/components/PageLoader/PageLoader';

interface Props {
  navModel: NavModel;
}

const ManageBulkHosts: FC<Props> = props => {
  const [fileData, setFileData] = useState({} as any);
  const [fileName, setFileName] = useState('');
  const [fileDetails, setFileDetails] = useState([] as any);
  const [blackList, setBlackList] = useState([] as any);
  const [flag, setFlag] = useState(false);
  const [hasBlkList, setHasBlkList] = useState(false);
  const [showBlkList, setShowBlkList] = useState(false);
  const [loading, setLoading] = useState(false);

  const getallFileDetails = async () => {
    try {
      await getBackendSrv()
        .get(`/api/configs/serverconfig/host/file-details`)
        .then(async res => {
          // setFileDetails(res);
          await new Promise(f =>
            setTimeout(() => {
              setFlag(true);
              if (res) setFileDetails(res);
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error]);
    }
  };
  if (!flag) {
    getallFileDetails();
  }

  const downloadCSVFormat = () => {
    // Build header
    var header =
      'protocol,ip,alias_name,sensor_id,accessport,username,password,domain(opt),has_keyfile,keyfile_path,polling_interval(minutes)' +
      '\n';

    var encodedUri = encodeURI('data:text/csv;charset=utf-8,' + header);
    var link = document.createElement('a');
    link.setAttribute('href', encodedUri);
    link.setAttribute('download', 'host_csv_format.csv');
    document.body.appendChild(link); // Required for FF

    link.click();
    return;
  };

  const setFile = (e: any) => {
    const file = e.target.files[0];
    if (file.size > 1024 * 2048) {
      appEvents.emit(AppEvents.alertError, ['File size exceeds limit']);
      const input: any = document.getElementById('file');
      if (input) input.value = '';
      return;
    }
    var reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onload = () => {
      let fileData = reader.result?.toString().replace(/^data:(.*,)?/, '');
      // let fileData = reader.result?.toString();
      if (fileData) {
        setFileData(fileData);
        setFileName(file.name);
      }
    };
    reader.onerror = (error: any) => {
      const input: any = document.getElementById('file');
      if (input) input.value = '';
      appEvents.emit(AppEvents.alertError, [error]);
      return;
    };
  };

  const SubmitHostCsv = () => {
    if (fileData && fileName) {
      let data = { fileData: fileData, fileName: fileName };
      sendHostCSV(JSON.stringify(data));
    } else {
      appEvents.emit(AppEvents.alertError, ['Please select file']);
    }
  };

  const ShowBlackList = async (show: boolean) => {
    try {
      await getBackendSrv()
        .get(`/api/configs/serverconfig/host/blacklist`)
        .then(async res => {
          await new Promise(f =>
            setTimeout(() => {
              if (res) setBlackList(res);
              setHasBlkList(true);
              setShowBlkList(show);
            }, 100)
          );
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error]);
    }
  };

  if (!hasBlkList) {
    ShowBlackList(showBlkList);
  }

  const sendHostCSV = async (data: string) => {
    setLoading(true);
    try {
      await getBackendSrv()
        .post(`/api/configs/serverconfig/host/bulk`, data)
        .then(async res => {
          await new Promise(f =>
            setTimeout(() => {
              setLoading(false);
              if (!res) {
                appEvents.emit(AppEvents.alertWarning, ['Some invalid configurations are blacklisted']);
              }
              appEvents.emit(AppEvents.alertSuccess, ['Hosts Updated']);
              getallFileDetails();
              ShowBlackList(showBlkList);
            }, 100)
          );
        })
        .catch(err => {
          appEvents.emit(AppEvents.alertWarning, ['Failed']);
          setLoading(false);
        });
    } catch (error) {
      appEvents.emit(AppEvents.alertError, [error]);
      setLoading(false);
    }
    if (loading) setLoading(false);
  };

  const getFileDetails = () => {
    setShowBlkList(false);
    getallFileDetails();
  };

  return (
    <Page navModel={props.navModel}>
      <Page.Contents>
        <div>
          {loading && (
            <div>
              <h2>Host Configuration</h2>
              <PageLoader />
            </div>
          )}
          {!loading && (
            <div>
              <div className="gf-form-inline">
                <h2>Host Configuration</h2>
                <div className="page-action-bar__spacer" />
                <LinkButton size="xs" href="/entityconfig">
                  Back
                </LinkButton>
              </div>
              <br></br>
              {/* <h4>Manage Host Configurations</h4> */}
              <div className="gf-form-inline">
                <div>
                  <button onClick={() => downloadCSVFormat()} type="submit" className="btn btn-primary mr-1 width-11">
                    Download CSV Format
                  </button>
                </div>
                <div className="page-action-bar__spacer" />
                <div className="gf-form-inline">
                  <div className="input-group">
                    <input id="hostCSV" type="file" onChange={e => setFile(e)} accept=".csv" />
                  </div>
                  <button className="btn btn-primary mr-1 width-9" type="submit" onClick={() => SubmitHostCsv()}>
                    Upload CSV File
                  </button>
                </div>
              </div>
              <br></br>
              <br></br>
              <br></br>
              <div className="gf-form-inline">
                <h4>{!showBlkList && <>Csv Files History</>}</h4>
                <h4>{showBlkList && <>Invalid Host Configuration List</>}</h4>
                <div className="page-action-bar__spacer" />
                <div className="gf-form-inline">
                  <button className="btn btn-primary mr-1 width-9" type="submit" onClick={() => ShowBlackList(true)}>
                    Invalid Host List
                  </button>
                </div>
                &nbsp;&nbsp;&nbsp;
                <div className="gf-form-inline">
                  <button className="btn btn-primary mr-1 width-9" type="submit" onClick={() => getFileDetails()}>
                    Show File History
                  </button>
                </div>
              </div>
              <br></br>
              {!showBlkList && fileDetails.length > 0 && <HostCSVTable fileDetails={fileDetails} />}
              {showBlkList && blackList.length > 0 && <HostBlackListTable blackList={blackList} />}
              {/* {blackList.length === 0 && fileDetails.length === 0 && <p className="text-center">no data</p>} */}
            </div>
          )}
        </div>
      </Page.Contents>
    </Page>
  );
};

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'entitycnf'),
  };
}

const mapDispatchToProps = {};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(ManageBulkHosts));
