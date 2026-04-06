export interface ServiceDef {
  id: string;
  seq: number;
  service: string;
  community: string;
  geolat: number;
  geolon: number;
  pattern: string;
  subnets: string;
  teamId: number;
  context: string;
}

export interface ServiceDefsState {
  serviceDefs: ServiceDef[];
  searchQuery: string;
  hasFetched: boolean;
}
