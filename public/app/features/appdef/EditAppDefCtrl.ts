import { AppDef } from './AppDefTypes';
import _ from 'lodash';
import { backendSrv } from 'app/core/services/backend_srv';
import { promiseToDigest } from 'app/core/utils/promiseToDigest';
import { appEvents, coreModule, NavModelSrv } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { Scope, AppEventEmitter } from 'app/types';

export default class EditAppDefCtrl {
  /** @ngInject */
  constructor($scope: Scope & AppEventEmitter, $routeParams: any, $location: any, navModelSrv: NavModelSrv) {
    $scope.appDef = {};
    $scope.sessions = [];
    $scope.permissions = {};
    $scope.navModel = navModelSrv.getNav('cfg', 'appdefs', 0);

    $scope.init = () => {
      if ($routeParams.appId) {
        promiseToDigest($scope)($scope.loadAppDef($routeParams.appId));
      } else {
        if ($routeParams.serverPort) {
          $scope.appDef.serverPort = parseInt($routeParams.serverPort, 10);
        }
        if ($routeParams.serverIp) {
          $scope.appDef.serverIp = decodeURI($routeParams.serverIp);
        }
      }
    };

    $scope.loadAppDef = (appId: number) => {
      return backendSrv.get('/face/app-def?appId=' + appId).then((appDef: AppDef) => {
        $scope.appDef = appDef;
      });
    };

    $scope.create = () => {
      if (!$scope.appDefForm.$valid) {
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getUrl($scope.appDef, false))
          .then(() => {
            this.showSuccessMessage('App Definition Added');
            $location.path('/appdefs');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.update = () => {
      if (!$scope.appDefForm.$valid) {
        return;
      }

      if (!$scope.appDef.appId) {
        this.showErrorMessage('App Id missing');
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getUrl($scope.appDef, true))
          .then(() => {
            this.showSuccessMessage('App Definition Updated');
            $location.path('/appdefs');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.cancel = () => {
      $location.path('/appdefs');
    };

    $scope.init();
  }

  getUrl(appDef: AppDef, needAppId: boolean): string {
    let url = '/face/app-def?' + 'appDescription=' + appDef.appDescription + '&serverPort=' + appDef.serverPort;
    if (appDef.serverIp) {
      url += '&serverIp=' + appDef.serverIp;
    }
    if (needAppId) {
      url += '&appId=' + appDef.appId;
    }
    return encodeURI(url);
  }

  showErrorMessage(err: any): void {
    console.log('Error from platform', err.data.errMessage, err);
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

coreModule.controller('EditAppDefCtrl', EditAppDefCtrl);
