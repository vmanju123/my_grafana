import { SensorDetails, InterfaceDetails, SensorConfig } from './SensorInfoTypes';
import _ from 'lodash';
import { backendSrv } from 'app/core/services/backend_srv';
import { promiseToDigest } from 'app/core/utils/promiseToDigest';
import { appEvents, coreModule, NavModelSrv } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { Scope, AppEventEmitter } from 'app/types';

export default class EditSensorInfoCtrl {
  /** @ngInject */
  constructor($scope: Scope & AppEventEmitter, $routeParams: any, $location: any, navModelSrv: NavModelSrv) {
    $scope.sensorDetails = {};
    $scope.interfaceDetails = {};
    $scope.sensorConfig = {};

    $scope.sessions = [];
    $scope.permissions = {};
    $scope.navModel = navModelSrv.getNav('cfg', 'sensorinfo', 0);

    $scope.init = () => {
      if ($routeParams.sensorId) {
        promiseToDigest($scope)(
          Promise.all([
            $scope.loadSensorDetails($routeParams.sensorId, $routeParams.sensorType),
            $scope.loadInterfaceDetails($routeParams.sensorId, $routeParams.sensorType, $routeParams.interfaceId),
            $scope.loadSensorConfig($routeParams.sensorId, $routeParams.sensorType),
          ])
        );
      }
    };

    $scope.loadSensorDetails = (sensorId: number, sensorType: number) => {
      let url = '/face/sensor-details?sensorId=' + sensorId + '&sensorType=' + sensorType;
      return backendSrv.get(url).then((sensorDetails: SensorDetails) => {
        $scope.sensorDetails = sensorDetails;
      });
    };

    $scope.loadInterfaceDetails = (sensorId: number, sensorType: number, interfaceId: number) => {
      let url = '/face/interface-details?sensorId=' + sensorId + '&sensorType=' + sensorType;
      url += '&interfaceId=' + interfaceId;
      return backendSrv.get(url).then((interfaceDetails: InterfaceDetails) => {
        $scope.interfaceDetails = interfaceDetails;
      });
    };

    $scope.loadSensorConfig = (sensorId: number, sensorType: number) => {
      // backendSrv.get('/face/sensor-config?sensorId=' + sensorId +  '&sensorType=' + sensorType)
      //   .then((sensorConfig: SensorConfig) => {
      //     $scope.sensorConfig = sensorConfig;
      // });
    };

    $scope.updateSensorDetails = () => {
      if (!$scope.sensorDetailsForm.$valid) {
        return;
      }

      if (!$scope.sensorDetails.sensorId) {
        this.showErrorMessage('Sensor Id missing');
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getSensorDetailsUrl($scope.sensorDetails, true))
          .then(() => {
            this.showSuccessMessage('Sensor Details Updated');
            $location.path('/sensorinfo');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.updateInterfaceDetails = () => {
      if (!$scope.interfaceDetailsForm.$valid) {
        return;
      }

      if (!$scope.interfaceDetails.sensorId) {
        this.showErrorMessage('Sensor Id missing');
        return;
      }

      promiseToDigest($scope)(
        backendSrv
          .post(this.getInterfaceDetailsUrl($scope.interfaceDetails, true))
          .then(() => {
            this.showSuccessMessage('Interface Details Updated');
            $location.path('/sensorinfo');
          })
          .catch((err: any) => {
            this.showErrorMessage(err);
          })
      );
    };

    $scope.updateSensorConfig = () => {
      if (!$scope.sensorConfigForm.$valid) {
        return;
      }

      backendSrv
        .post(this.getSensorConfigUrl($scope.sensorConfig, true))
        .then(() => {
          this.showSuccessMessage('Sensor Config Updated');
          $location.path('/sensorinfo');
        })
        .catch((err: any) => {
          this.showErrorMessage(err);
        });
    };

    $scope.cancel = () => {
      $location.path('/sensorinfo');
    };

    $scope.init();
  }

  getSensorDetailsUrl(sensorDetails: SensorDetails, needAppId: boolean): string {
    let url = '/face/sensor-details?' + 'sensorId=' + sensorDetails.sensorId;
    url += '&sensorName=' + sensorDetails.sensorName;
    return encodeURI(url);
  }

  getInterfaceDetailsUrl(interfaceDetails: InterfaceDetails, needAppId: boolean): string {
    let url = '/face/interface-details?' + 'sensorId=' + interfaceDetails.sensorId;
    url += '&sensorType=' + interfaceDetails.sensorType + '&interfaceId=' + interfaceDetails.interfaceId;
    url += '&interfaceName=' + interfaceDetails.interfaceName + '&interfaceSpeed=' + interfaceDetails.interfaceSpeed;
    return encodeURI(url);
  }

  getSensorConfigUrl(sensorConfig: SensorConfig, needAppId: boolean): string {
    let url = '/face/sensor-config?' + 'sensorId=' + sensorConfig.sensorId + 'sensorType=' + sensorConfig.sensorType;
    url += 'memoryLimit=' + sensorConfig.memoryLimit + 'cpuLimit=' + sensorConfig.cpuLimit;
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

coreModule.controller('EditSensorInfoCtrl', EditSensorInfoCtrl);
