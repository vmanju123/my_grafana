import React, { FC } from 'react';
import { AppDef } from './AppDefTypes';

export interface Props {
  appDefs: AppDef[];
  onRemoveAppDef: (appDef: AppDef) => void;
}

const AppDefsTable: FC<Props> = props => {
  const { appDefs, onRemoveAppDef } = props;

  return (
    <table className="filter-table form-inline">
      <thead>
        <tr>
          <th>App Id</th>
          <th>App Description</th>
          <th>Server Port</th>
          <th>Server IP</th>
          <th style={{ width: '34px' }} />
        </tr>
      </thead>
      <tbody>
        {appDefs.map((appDef, index) => {
          return (
            <tr key={`${appDef.appId}-${index}`}>
              <td>
                <a href={`appdefs/edit/${appDef.appId}`}>{appDef.appId}</a>
              </td>
              <td>
                <a href={`appdefs/edit/${appDef.appId}`}>
                  <span className="ellipsis">{appDef.appDescription}</span>
                </a>
              </td>
              <td>
                <a href={`appdefs/edit/${appDef.appId}`}>{appDef.serverPort}</a>
              </td>
              <td>{appDef.serverIp}</td>
              <td>
                <div onClick={() => onRemoveAppDef(appDef)} className="btn btn-danger btn-small">
                  <i className="fa fa-remove" />
                </div>
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
};

export default AppDefsTable;
