import { AppDefsState } from './../AppDefTypes';

export const getAppDefs = (state: AppDefsState) => {
  const regex = new RegExp(state.searchQuery, 'i');

  return state.appDefs.filter(appDef => {
    return (
      regex.test('' + appDef.appId) ||
      regex.test(appDef.appDescription) ||
      regex.test(appDef.serverIp) ||
      regex.test('' + appDef.serverPort)
    );
  });
};

export const getAppDefsSearchQuery = (state: AppDefsState) => state.searchQuery;
