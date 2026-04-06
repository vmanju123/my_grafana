import React, { FC, useState, useEffect } from 'react';
import { loadServerConfigHostList, deleteServerConfigHostById } from '../../../state/actions';
import { HostConfigTable } from './HostConfigTable';
import { ServerConfig } from '../../../serverConfigTypes';
import { LinkButton } from '@grafana/ui';
import PageLoader from 'app/core/components/PageLoader/PageLoader';

interface Props {
  serverConfigList: ServerConfig[];
  loadServerConfigHostList: typeof loadServerConfigHostList;
  deleteServerConfigHostById: typeof deleteServerConfigHostById;
}

export const HostConfig: FC<Props> = props => {
  const [serverConfigList] = useState(props.serverConfigList);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    props.loadServerConfigHostList();
  }, [serverConfigList]);

  const deleteConf = async (id: string) => {
    setLoading(true);
    props.deleteServerConfigHostById(id);
    await props.loadServerConfigHostList();
    setLoading(false);
  };

  return (
    <div>
      <div className="gf-form-inline">
        <h2>Host Configuration</h2>
        {/* sort by protocol */}
        {/* <span className="width-3"></span> */}
        <div className="page-action-bar__spacer" />
        <LinkButton size="xs" icon="list-ul" href="entityconfig/host/bulk">
          Upload Hosts
        </LinkButton>
        <div className="" />
        <span className="width-2"></span>
        {/* edit general config */}
        <LinkButton size="xs" icon="plus" href="entityconfig/host/new">
          Add new host
        </LinkButton>
      </div>
      <br></br>
      <br></br>

      {/* <Page.Contents isLoading={loading}>
        <HostConfigTable serverConfig={props.serverConfigList} deleteConf={deleteConf} />
      </Page.Contents> */}

      {loading && <PageLoader />}
      {props.serverConfigList.length > 0 && !loading && (
        <HostConfigTable serverConfig={props.serverConfigList} deleteConf={deleteConf} />
      )}
    </div>
  );
};
