export type NodeStatus = 'ok' | 'warn' | 'critical' | 'unknown' | string;

export interface MapNode {
  id: string;
  name: string;
  x: number;
  y: number;
  status?: NodeStatus;
  icon?: string;
  description?: string;
  url?: string;
}

export interface MapLink {
  source: string;
  target: string;
  status?: NodeStatus;
  label?: string;
}

export interface MapModel {
  id: string;
  name: string;
  width?: number;
  height?: number;
  backgroundImage?: string;
  nodes: MapNode[];
  links: MapLink[];
}

export interface ZabbixMapPanelOptions {
  mapJson: string;
  backgroundImageUrl: string;
  showLabels: boolean;
  enableZoom: boolean;
  nodeRadius: number;
}

export const defaultMap: MapModel = {
  id: 'default-map',
  name: 'Default Topology',
  width: 1200,
  height: 700,
  nodes: [
    { id: 'n1', name: 'Core Router', x: 180, y: 120, status: 'ok', description: 'Main core router' },
    { id: 'n2', name: 'Switch A', x: 420, y: 180, status: 'warn', description: 'Access switch A' },
    { id: 'n3', name: 'App Server', x: 700, y: 220, status: 'ok', description: 'Application server' },
    { id: 'n4', name: 'DB Server', x: 700, y: 420, status: 'critical', description: 'Database node' },
    { id: 'n5', name: 'Firewall', x: 420, y: 420, status: 'ok', description: 'Security gateway' },
  ],
  links: [
    { source: 'n1', target: 'n2', status: 'ok' },
    { source: 'n2', target: 'n3', status: 'ok' },
    { source: 'n2', target: 'n5', status: 'warn' },
    { source: 'n5', target: 'n4', status: 'critical' },
  ],
};

export const defaultOptions: ZabbixMapPanelOptions = {
  mapJson: JSON.stringify(defaultMap),
  backgroundImageUrl: '',
  showLabels: true,
  enableZoom: true,
  nodeRadius: 16,
};
