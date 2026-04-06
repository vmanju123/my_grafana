import React, { FC } from 'react';
import { SiteDef } from './SiteDefTypes';

export interface Props {
  siteDefs: SiteDef[];
  onRemoveSiteDef: (siteDef: SiteDef) => void;
}

const SiteDefsTable: FC<Props> = props => {
  const { siteDefs, onRemoveSiteDef } = props;

  return (
    <table className="filter-table form-inline">
      <thead>
        <tr>
          <th>Site</th>
          <th>Community</th>
          <th>Subnets</th>
          <th>Geo Latitude</th>
          <th>Geo Longitude</th>
          <th style={{ width: '34px' }} />
        </tr>
      </thead>
      <tbody>
        {siteDefs.map((siteDef, index) => {
          return (
            <tr key={`${siteDef.id}`}>
              <td>
                <a href={`sitedefs/edit/${siteDef.id}`}>{siteDef.site}</a>
              </td>
              <td>
                <a href={`sitedefs/edit/${siteDef.id}`}>
                  <span className="ellipsis">{siteDef.community}</span>
                </a>
              </td>
              <td>
                <a href={`sitedefs/edit/${siteDef.id}`}>{siteDef.subnets}</a>
              </td>
              <td>{siteDef.geoLat}</td>
              <td>{siteDef.geoLon}</td>
              <td>
                <div onClick={() => onRemoveSiteDef(siteDef)} className="btn btn-danger btn-small">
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

export default SiteDefsTable;
