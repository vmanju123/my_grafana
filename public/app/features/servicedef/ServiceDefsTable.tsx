import React, { FC } from 'react';
import { ServiceDef } from './ServiceDefTypes';

export interface Props {
  serviceDefs: ServiceDef[];
  onRemoveServiceDef: (serviceDef: ServiceDef) => void;
}

const ServiceDefsTable: FC<Props> = props => {
  const { serviceDefs, onRemoveServiceDef } = props;

  return (
    <table className="filter-table form-inline">
      <thead>
        <tr>
          <th>Service/Group</th>
          <th>Community</th>
          <th style={{ textAlign: 'center' }}>Subnets</th>
          <th>Geo Latitude</th>
          <th>Geo Longitude</th>
          <th style={{ width: '34px' }} />
        </tr>
      </thead>
      <tbody>
        {serviceDefs.map((serviceDef, index) => {
          const SubnetStr = () => {
            if (serviceDef.subnets.length > 0) {
              let array = serviceDef.subnets as unknown;
              let array1: string[] = array as string[];
              return array1.join(', ');
            } else {
              return serviceDef.subnets;
            }
          };

          return (
            <tr key={`${serviceDef.id}`}>
              <td>
                <a href={`servicedefs/edit/${serviceDef.id}`}>{serviceDef.service}</a>
              </td>
              <td>
                <a href={`servicedefs/edit/${serviceDef.id}`}>
                  <span className="ellipsis">{serviceDef.community}</span>
                </a>
              </td>
              <td>
                <div style={{ width: '330px', overflow: 'hidden' }}>
                  <a href={`servicedefs/edit/${serviceDef.id}`}>{SubnetStr()}</a>
                </div>
              </td>
              <td>{serviceDef.geolat}</td>
              <td>{serviceDef.geolon}</td>
              <td>
                <div onClick={() => onRemoveServiceDef(serviceDef)} className="btn btn-danger btn-small">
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

export default ServiceDefsTable;
