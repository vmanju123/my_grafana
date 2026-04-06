import { SiteDefsState } from './../SiteDefTypes';

export const getSiteDefs = (state: SiteDefsState) => {
  const regex = new RegExp(state.searchQuery, 'i');

  return state.siteDefs.filter(siteDef => {
    return regex.test(siteDef.site) || regex.test(siteDef.community) || regex.test(siteDef.subnets);
  });
};

export const getSiteDefsSearchQuery = (state: SiteDefsState) => state.searchQuery;
