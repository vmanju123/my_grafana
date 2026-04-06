import React, { FC, useState } from 'react';
import Page from 'app/core/components/Page/Page';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { getBackendSrv } from '@grafana/runtime';
import { LinkButton } from '@grafana/ui';

interface Props {
  navModel: NavModel;
}

const ServiceDefsImport: FC<Props> = props => {
  const [csvFile, setCSVFile] = useState<File | null>(null);

  const setFile = (e: any) => {
    const file = e.target.files[0];
    if (file.size > 1024 * 2048) {
      appEvents.emit(AppEvents.alertError, ['File size exceeds limit']);
      const input: any = document.getElementById('file');
      if (input) input.value = '';
      return;
    }
    setCSVFile(e.target.files[0]);
  };

  const downloadCSVFormat = () => {
    // Build header
    // var header = 'Service,Community,Geolat,Geolon,Pattern,Subnets,TeamId' + '\n';
    var header = 'Service,Community,Geolat,Geolon,Pattern,Context,Subnets' + '\n';
    var encodedUri = encodeURI('data:text/csv;charset=utf-8,' + header);
    var link = document.createElement('a');
    link.setAttribute('href', encodedUri);
    link.setAttribute('download', 'service_definitions_csv_format.csv');
    document.body.appendChild(link); // Required for FF

    link.click();
    return;
  };

  const SubmitHostCsv = async () => {
    // todo: validation

    if (csvFile) {
      const formData = new FormData();
      formData.append('file', csvFile, csvFile.name);
      try {
        await getBackendSrv();
        const response = await fetch('/api/config/service-def/import', {
          method: 'POST',
          body: formData,
        });
        if (response.ok) {
          appEvents.emit(AppEvents.alertSuccess, ['Service Definitions Imported']);
          return;
        }
        const reader = response?.body?.getReader();
        if (reader) {
          var chunkString = '';
          while (true) {
            const { done, value } = await reader?.read();
            if (done) {
              break;
            }
            chunkString = new TextDecoder('utf-8').decode(value);
          }
          appEvents.emit(AppEvents.alertError, [chunkString]);
        }
      } catch (error) {
        appEvents.emit(AppEvents.alertError, [error]);
      }
    } else {
      appEvents.emit(AppEvents.alertError, ['Please select file']);
    }
  };

  return (
    <Page navModel={props.navModel}>
      <Page.Contents>
        <div className="gf-form-inline">
          <h2>Service Definitions</h2>
          <div className="page-action-bar__spacer" />
          <LinkButton size="xs" href="/servicedefs">
            Back
          </LinkButton>
        </div>
        <br></br>
        <div className="gf-form-inline">
          <div>
            <button onClick={() => downloadCSVFormat()} type="submit" className="btn btn-primary mr-1 width-11">
              Download CSV Format
            </button>
          </div>
          <div className="page-action-bar__spacer" />
          <div className="gf-form-inline">
            <div className="input-group">
              <input id="snmpCSV" type="file" onChange={e => setFile(e)} accept=".csv" />
            </div>
            <button className="btn btn-primary mr-1 width-9" type="submit" onClick={() => SubmitHostCsv()}>
              Upload CSV File
            </button>
          </div>
        </div>
        <br></br>
        <br></br>
        <br></br>
        <br></br>
      </Page.Contents>
    </Page>
  );
};

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'servicedefs'),
  };
}

const mapDispatchToProps = {};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(ServiceDefsImport));
