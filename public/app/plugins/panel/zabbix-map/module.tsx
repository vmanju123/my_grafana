import { PanelPlugin } from '@grafana/data';
import { ZabbixMapPanel } from './ZabbixMapPanel';
import { ZabbixMapPanelOptions, defaultOptions } from './types';

export const plugin = new PanelPlugin<ZabbixMapPanelOptions>(ZabbixMapPanel)
  .setPanelOptions(builder => {
    builder
      .addTextInput({
        path: 'backgroundImageUrl',
        name: 'Background image URL',
        description: 'Optional image URL for floorplan or topology background',
        defaultValue: defaultOptions.backgroundImageUrl,
      })
      .addBooleanSwitch({
        path: 'showLabels',
        name: 'Show labels',
        defaultValue: defaultOptions.showLabels,
      })
      .addBooleanSwitch({
        path: 'enableZoom',
        name: 'Enable zoom/pan',
        defaultValue: defaultOptions.enableZoom,
      })
      .addNumberInput({
        path: 'nodeRadius',
        name: 'Node radius',
        description: 'Default node size',
        defaultValue: defaultOptions.nodeRadius,
      })
      .addTextInput({
        path: 'mapJson',
        name: 'Map JSON',
        description: 'Topology JSON. For large payloads, prefer query result field: mapJson',
        defaultValue: defaultOptions.mapJson,
      });
  })
  .setNoPadding();
