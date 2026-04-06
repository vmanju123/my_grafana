export interface SiteDef {
  id: string;
  site: string;
  community: string;
  subnets: string;
  geoLat: number;
  geoLon: string;
}

export interface SiteDefsState {
  siteDefs: SiteDef[];
  searchQuery: string;
  hasFetched: boolean;
}
