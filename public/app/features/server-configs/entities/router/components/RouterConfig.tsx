import React, { FC, useState, useEffect } from 'react';
import { LinkButton } from '@grafana/ui';
import { loadRouterConfigList, deleteRouterConfigById } from '../../../state/actions';
import { RouterConfig } from '../../../serverConfigTypes';
import { RouterList } from './routerList';
import PageLoader from 'app/core/components/PageLoader/PageLoader';

interface Props {
  routerConfigList: RouterConfig[];
  loadRouterConfigList: typeof loadRouterConfigList;
  deleteRouterConfigById: typeof deleteRouterConfigById;
}

export const RouterConf: FC<Props> = props => {
  const [routerConfigList] = useState(props.routerConfigList);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    props.loadRouterConfigList();
  }, [routerConfigList]);

  const deleteConf = async (id: string) => {
    setLoading(true);
    props.deleteRouterConfigById(id);
    await props.loadRouterConfigList();
    setLoading(false);
  };

  return (
    <div>
      <div className="gf-form-inline">
        <h2>Switch/Router/Device Configuration</h2>
        {/* Todo: search config */}
        {/* Todo: sort by version */}
        {/* <span className="width-3"></span> */}
        <div className="page-action-bar__spacer" />
        {/* Todo: edit common config */}
        <LinkButton size="xs" icon="plus" href="entityconfig/snmp/import">
          Upload Configurations
        </LinkButton>
        <div className="" />
        <span className="width-2"></span>
        <LinkButton size="xs" icon="plus" href="entityconfig/snmp/new">
          Add Configuration
        </LinkButton>
      </div>
      <br></br>
      <br></br>
      {loading && <PageLoader />}
      {props.routerConfigList.length > 0 && !loading && (
        <RouterList routerConfigs={props.routerConfigList} deleteConf={deleteConf} />
      )}
    </div>
  );
};
