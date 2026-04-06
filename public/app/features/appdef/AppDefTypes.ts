export interface AppDef {
  appId: number;
  appDescription: string;
  serverPort: number;
  serverIp: string;
}

export interface AppDefsState {
  appDefs: AppDef[];
  searchQuery: string;
  hasFetched: boolean;
}
