import _ from 'lodash';
import { coreModule, NavModelSrv } from 'app/core/core';
import { Scope, AppEventEmitter } from 'app/types';

export default class ReportTabCtrl {
  /** @ngInject */
  constructor($scope: Scope & AppEventEmitter, navModelSrv: NavModelSrv) {
    $scope.navModel = navModelSrv.getNav('cfg', 'reportcnf', 0);

    $scope.init = () => {
      console.log('reporting');
    };
  }
}

coreModule.controller('ReportTabCtrl', ReportTabCtrl);
