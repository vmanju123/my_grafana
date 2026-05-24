import React, { useMemo } from 'react';
import { FieldType, PanelProps } from '@grafana/data';
import { MapRenderer } from './MapRenderer';
import { MapModel, ZabbixMapPanelOptions, defaultMap } from './types';

type Props = PanelProps<ZabbixMapPanelOptions>;

export const ZabbixMapPanel: React.FC<Props> = ({ options, data, width, height }) => {
  const resolvedMap = useMemo(() => {
    const fromQuery = extractMapFromData(data);
    if (fromQuery) {
      return fromQuery;
    }

    if (options.mapJson && options.mapJson.trim().length > 0) {
      try {
        return normalizeMap(JSON.parse(options.mapJson));
      } catch (e) {
        return defaultMap;
      }
    }

    return defaultMap;
  }, [data, options.mapJson]);

  return <MapRenderer map={resolvedMap} width={width} height={height} options={options} />;
};

function extractMapFromData(data: Props['data']): MapModel | null {
  if (!data || !data.series || !data.series.length) {
    return null;
  }

  const candidateFieldNames = ['mapJson', 'map', 'topology', 'topologyJson'];

  for (const series of data.series) {
    for (const field of series.fields) {
      const isCandidateName = candidateFieldNames.indexOf(field.name) >= 0;
      const isStringField = field.type === FieldType.string;

      if (!isCandidateName && !isStringField) {
        continue;
      }

      const values: any = field.values;
      if (!values) {
        continue;
      }

      const raw = typeof values.get === 'function' ? values.get(0) : values[0];
      if (typeof raw !== 'string' || !raw) {
        continue;
      }

      try {
        return normalizeMap(JSON.parse(raw));
      } catch (e) {
        // ignore invalid JSON
      }
    }
  }

  return null;
}

function normalizeMap(input: any): MapModel {
  return {
    id: input.id || 'map',
    name: input.name || 'Map',
    width: input.width || 1200,
    height: input.height || 700,
    backgroundImage: input.backgroundImage || '',
    nodes: Array.isArray(input.nodes) ? input.nodes : [],
    links: Array.isArray(input.links) ? input.links : [],
  };
}
