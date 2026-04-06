import { SiteDef } from './SiteDefTypes';
import _ from 'lodash';
import { backendSrv } from 'app/core/services/backend_srv';
import { promiseToDigest } from 'app/core/utils/promiseToDigest';
import { appEvents, coreModule, NavModelSrv } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { Scope, AppEventEmitter } from 'app/types';

export default class EditSiteDefCtrl {
  /** @ngInject */
  constructor($scope: Scope & AppEventEmitter, $routeParams: any, $location: any, navModelSrv: NavModelSrv) {
    $scope.siteDef = {};
    $scope.navModel = navModelSrv.getNav('cfg', 'sitedefs', 0);

    $scope.init = () => {
      if ($routeParams.id) {
        promiseToDigest($scope)($scope.loadSiteDef($routeParams.id));
      } else {
        if ($routeParams.subnet) {
          $scope.siteDef.subnets = $routeParams.subnet;
        }
      }
    };

    $scope.loadSiteDef = (id: string) => {
      return backendSrv.get('/face/site-def?id=' + id).then((siteDef: SiteDef) => {
        $scope.siteDef = siteDef;
      });
    };

    $scope.create = () => {
      if (!$scope.siteDefForm.$valid) {
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getUrl($scope.siteDef, false))
          .then(() => {
            this.showSuccessMessage('Site Definition Added');
            $location.path('/sitedefs');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.update = () => {
      if (!$scope.siteDefForm.$valid) {
        return;
      }

      if (!$scope.siteDef.id) {
        this.showErrorMessage('Site Id missing');
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getUrl($scope.siteDef, true))
          .then(() => {
            this.showSuccessMessage('Site Definition Updated');
            $location.path('/sitedefs');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.cancel = () => {
      $location.path('/sitedefs');
    };

    $scope.init();
  }

  getUrl(siteDef: SiteDef, needSiteId: boolean): string {
    let url = '/face/site-def?' + 'site=' + siteDef.site + '&subnets=' + siteDef.subnets;
    if (siteDef.community) {
      url += '&community=' + siteDef.community;
    }
    if (siteDef.geoLat) {
      url += '&geoLat=' + siteDef.geoLat;
    }
    if (siteDef.geoLon) {
      url += '&geoLon=' + siteDef.geoLon;
    }
    if (needSiteId) {
      url += '&id=' + siteDef.id;
    }
    return encodeURI(url);
  }

  showErrorMessage(err: any): void {
    if (err.data && err.data.errMessage) {
      appEvents.emit(AppEvents.alertError, ['Error', err.data.errMessage]);
    } else {
      appEvents.emit(AppEvents.alertError, ['Error', err]);
    }
  }

  showSuccessMessage(msg: string): void {
    appEvents.emit(AppEvents.alertSuccess, [msg]);
  }
}

coreModule.controller('EditSiteDefCtrl', EditSiteDefCtrl);
