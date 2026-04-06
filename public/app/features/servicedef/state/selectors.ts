import { ServiceDefsState } from '../ServiceDefTypes';

export const getServiceDefs = (state: ServiceDefsState) => {
  const regex = new RegExp(state.searchQuery, 'i');
  if (state.serviceDefs) {
    return state.serviceDefs.filter(serviceDef => {
      return regex.test(serviceDef.service) || regex.test(serviceDef.subnets);
    });
  }
  return;
};

export const getServiceDefsSearchQuery = (state: ServiceDefsState) => state.searchQuery;
