import { ServiceDef } from './ServiceDefTypes';
import { backendSrv } from 'app/core/services/backend_srv';
import { promiseToDigest } from 'app/core/utils/promiseToDigest';
import { appEvents, coreModule, NavModelSrv } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { Scope, AppEventEmitter, CoreEvents } from 'app/types';

export default class EditServiceDefCtrl {
  /** @ngInject */
  constructor($scope: Scope & AppEventEmitter, $routeParams: any, $location: any, navModelSrv: NavModelSrv) {
    $scope.serviceDef = {};
    $scope.navModel = navModelSrv.getNav('cfg', 'servicedefs', 0);
    $scope.v_srvComLink = false;
    $scope.v_srvComApm = false;
    $scope.v_srvComUrl = false;
    $scope.v_srvComLogs = false;
    $scope.v_srvComCli = false;
    $scope.v_srvComServ = true;
    $scope.v_srvComProc = false;
    var updateSubnnet = false;
    $scope.serviceDef.geolat = 0;
    $scope.serviceDef.geolon = 0;
    $scope.serviceDef.teams = [];
    $scope.serviceDef.teamId = null;
    $scope.subnetM = null;
    $scope.subnetC = null;
    $scope.changedSubnet = new Map();
    $scope.isEditing = false;
    $scope.init = () => {
      if ($routeParams.id) {
        promiseToDigest($scope)($scope.loadServiceDef($routeParams.id));
      } else {
        $scope.loadTeams();
        if ($routeParams.subnet) {
          $scope.serviceDef.subnets = $routeParams.subnet;
        }
      }
      this.setFocusToServiceName();
    };

    $scope.loadServiceDef = (id: string) => {
      return backendSrv.get('/api/config/service-def/' + id).then(async (serviceDef: ServiceDef) => {
        $scope.serviceDef = serviceDef;
        if ($scope.serviceDef.community === 'client') {
          $scope.v_srvComCli = true;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'server') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = true;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'host') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = true;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'link') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = true;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'apm') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = true;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'url') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = true;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'logs') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = true;
          $scope.v_srvComProc = false;
        } else if ($scope.serviceDef.community === 'process') {
          $scope.v_srvComCli = false;
          $scope.v_srvComServ = false;
          $scope.v_srvComHost = false;
          $scope.v_srvComLink = false;
          $scope.v_srvComApm = false;
          $scope.v_srvComUrl = false;
          $scope.v_srvComLogs = false;
          $scope.v_srvComProc = true;
        }
        if ($scope.serviceDef.subnets) {
          $scope.serviceDef.subnets = $scope.serviceDef.subnets.filter((elem: any, index: any, self: any) => {
            return index === self.indexOf(elem);
          });
          $scope.$digest();
          $scope.serviceDef.subnets.forEach((subnet: string, index: any) => {
            var textbox: any = document.getElementById('input' + index);
            if (textbox !== null) {
              textbox.hidden = true;
            }
          });
        }
        $scope.serviceDef.teamId = serviceDef.teamId;
        // $scope.loadTeams();
        const res = await backendSrv.get('/api/teams/search');
        $scope.serviceDef.teams = res.teams;
        $scope.selectedTeam = '';
        $scope.selectedTeam = $scope.serviceDef.teams.find((team: { id: any }) => {
          return team.id === serviceDef.teamId;
        });
      });
    };
    if ($scope.serviceDef.context === undefined || $scope.serviceDef.context === '') {
      $scope.serviceDef.context = 'default';
    }
    $scope.loadTeams = async () => {
      const res = await backendSrv.get('/api/teams/search');
      $scope.serviceDef.teams = res.teams;
      // $scope.selectedTeam = '';
    };

    $scope.create = () => {
      if (!$scope.serviceDefForm.$valid) {
        return;
      }

      if ($scope.serviceDef.service.indexOf(' ') >= 0) {
        this.showErrorMessage('Invalid Service Name:' + $scope.serviceDef.service);
        return;
      }

      if ($scope.serviceDef.subnets) {
        var subnetsValidated = true;
        if (!Array.isArray($scope.serviceDef.subnets)) {
          if ($scope.serviceDef.subnets.includes(',')) {
            $scope.serviceDef.subnets = $scope.serviceDef.subnets.split(',');
          } else {
            $scope.serviceDef.subnets = [$scope.serviceDef.subnets];
          }
        }

        $scope.serviceDef.subnets.forEach((subnet: any, index: any) => {
          $scope.serviceDef.subnets[index] = subnet.trim();
          if (!this.validateSubnets(subnet)) {
            this.showErrorMessage('invalid subnet:  ' + subnet);
            subnetsValidated = false;
          }
        });

        if ($scope.serviceDef.community === undefined || $scope.serviceDef.community === '') {
          $scope.serviceDef.community = 'server';
        }
        if ($scope.serviceDef.context === undefined || $scope.serviceDef.context === '') {
          $scope.serviceDef.context = 'default';
        }
        if (subnetsValidated) {
          promiseToDigest($scope)(
            backendSrv
              .post('/api/config/service-def', $scope.serviceDef)
              .then(() => {
                this.showSuccessMessage('Service Definition Added');
                $location.path('/servicedefs');
              })
              .catch((err: any) => {
                this.showErrorMessage(err);
              })
          );
        }
      } else if ($scope.serviceDef.pattern) {
        $scope.serviceDef.subnets = [];
        if ($scope.serviceDef.community === undefined || $scope.serviceDef.community === '') {
          $scope.serviceDef.community = 'server';
        }
        if ($scope.serviceDef.context === undefined || $scope.serviceDef.context === '') {
          $scope.serviceDef.context = 'default';
        }
        promiseToDigest($scope)(
          backendSrv
            .post('/api/config/service-def', $scope.serviceDef)
            .then(() => {
              this.showSuccessMessage('Service Definition Added');
              $location.path('/servicedefs');
            })
            .catch((err: any) => {
              this.showErrorMessage(err);
            })
        );
      } else {
        this.setFocusToSubnet();
        return;
      }
      // }
    };

    $scope.update = () => {
      if (!$scope.serviceDefForm.$valid) {
        return;
      }

      if ($scope.serviceDef.service.indexOf(' ') >= 0) {
        this.showErrorMessage('Invalid Service Name:' + $scope.serviceDef.service);
        return;
      }

      if ($scope.serviceDef.subnets || $scope.subnetM) {
        var subnetsValidated = true;

        if (updateSubnnet) {
          if ($scope.serviceDef.subnets && !Array.isArray($scope.serviceDef.subnets)) {
            if ($scope.serviceDef.subnets.includes(',')) {
              $scope.serviceDef.subnets = $scope.serviceDef.subnets.split(',');
            } else {
              $scope.serviceDef.subnets = [$scope.serviceDef.subnets];
            }
          }
          if ($scope.subnetM) {
            if (!Array.isArray($scope.subnetM)) {
              if ($scope.subnetM.includes(',')) {
                $scope.subnetM = $scope.subnetM.split(',');
              } else {
                $scope.subnetM = [$scope.subnetM];
              }
            }

            if (!$scope.serviceDef.subnets) {
              $scope.serviceDef.subnets = [];
            }

            $scope.subnetM.forEach((subnet: any) => {
              subnet = subnet.trim();
              $scope.serviceDef.subnets.push(subnet);
              // subnetCommand(false, $scope.serviceDef.subnets.length - 1);
            });
          }
        }

        $scope.changedSubnet.forEach((subnet: any, index: any) => {
          subnet = subnet.trim();
          $scope.serviceDef.subnets[index] = subnet;
        });

        $scope.serviceDef.subnets.forEach((subnet: any) => {
          if (!this.validateSubnets(subnet)) {
            this.showErrorMessage('invalid subnet:  ' + subnet);
            subnetsValidated = false;
          }
        });
        if (subnetsValidated) subnetsValidated = !hasDuplicateSubnet();
        if (!subnetsValidated) {
          $scope.serviceDef.subnets.forEach((subnet: string, index: any) => {
            var textbox: any = document.getElementById('input' + index);
            if (textbox !== null) {
              textbox.hidden = true;
            } else {
              setTimeout(() => {
                subnetCommand(false, index);
              }, 100);
            }
          });
        }
        // subnetCommand(false, $scope.serviceDef.subnets.length);
        if (subnetsValidated) {
          promiseToDigest($scope)(
            backendSrv
              .put('/api/config/service-def/' + $scope.serviceDef.id, $scope.serviceDef)
              .then(() => {
                this.showSuccessMessage('Service Definition Updated');
                $location.path('/servicedefs');
              })
              .catch((err: any) => {
                this.showErrorMessage(err);
              })
          );
        }
      } else if ($scope.serviceDef.pattern) {
        $scope.serviceDef.subnets = null;
        promiseToDigest($scope)(
          backendSrv
            .put('/api/config/service-def/' + $scope.serviceDef.id, $scope.serviceDef)
            .then(() => {
              this.showSuccessMessage('Service Definition Updated');
              $location.path('/servicedefs');
            })
            .catch((err: any) => {
              this.showErrorMessage(err);
            })
        );
      } else {
        this.setFocusToSubnet();
        return;
      }
    };

    const hasDuplicateSubnet = (): boolean => {
      var duplicate = $scope.serviceDef.subnets.filter((item: any, index: any) => {
        return $scope.serviceDef.subnets.indexOf(item) !== index;
      });
      if (duplicate.length > 0) {
        for (let index = 0; index < duplicate.length; index++) {
          this.showErrorMessage('duplicate subnet: ' + duplicate[index]);
        }
        return true;
      }
      return false;
    };

    const subnetCommand = (editable: boolean, index: number) => {
      var span: any = document.getElementById('span' + index);
      if (span !== null) {
        span.hidden = editable;
      }
      var textbox: any = document.getElementById('input' + index);
      if (textbox !== null) {
        textbox.hidden = !editable;
      }
    };

    const subnetEventHandler = (e: any, index: any) => {
      var clickfind: any = document.getElementById('input' + index);
      if (!clickfind) {
        return;
      }
      if (clickfind.contains(e.target)) {
        // Clicked in box
        return;
      } else {
        // Clicked outside the box
        window.removeEventListener('click', event => subnetEventHandler(event, index));
        eventListner = false;
        if ($scope.changedSubnet.get(index)) {
          $scope.serviceDef.subnets[index] = $scope.changedSubnet.get(index);
        }
        $scope.$digest();
        subnetCommand(false, index);
      }
    };

    $scope.changes_in_subnet = () => {
      updateSubnnet = true;
    };

    $scope.changes_in_teams = (index: any) => {
      if (index != null) {
        $scope.serviceDef.teamId = index.id;
      } else {
        $scope.serviceDef.teamId = null;
      }
    };

    $scope.delete_subnet = (index: any) => {
      appEvents.emit(CoreEvents.showConfirmModal, {
        title: 'Delete',
        text: 'Are you sure you want to delete ' + $scope.serviceDef.subnets[index] + '?',
        yesText: 'Delete',
        icon: 'fa-warning',
        onConfirm: () => {
          $scope.serviceDef.subnets.splice(index, 1);
          $scope.changedSubnet.delete(index);
        },
      });
    };

    var eventListner = false;

    $scope.edit_subnet = (index: any) => {
      if (!eventListner) {
        window.addEventListener('click', event => subnetEventHandler(event, index));
        eventListner = true;
      }
      subnetCommand(true, index);
    };

    $scope.change_subnet = (index: any, value: any) => {
      $scope.changedSubnet.set(index, value);
    };

    $scope.cancel = () => {
      $location.path('/servicedefs');
    };

    $scope.init();

    $scope.changeV_srvCom = (community: string) => {
      $scope.serviceDef.community = community;
      if (community === 'client') {
        $scope.v_srvComCli = true;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'server') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = true;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'host') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = true;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'link') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = true;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'apm') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = true;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'url') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = true;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = false;
      } else if (community === 'logs') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = true;
        $scope.v_srvComProc = false;
      } else if (community === 'process') {
        $scope.v_srvComCli = false;
        $scope.v_srvComServ = false;
        $scope.v_srvComHost = false;
        $scope.v_srvComLink = false;
        $scope.v_srvComApm = false;
        $scope.v_srvComUrl = false;
        $scope.v_srvComLogs = false;
        $scope.v_srvComProc = true;
      }
      $scope.$digest();
    };
  }

  setFocusToSubnet() {
    var textbox: any = document.getElementById('subnet');
    textbox.focus();
    textbox.scrollIntoView();
  }

  setFocusToServiceName() {
    var textbox: any = document.getElementById('service-name');
    textbox.focus();
    textbox.scrollIntoView();
  }

  validateIP(ip: string) {
    const regexIpv4 = /^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$/gi;
    // const regexExpIpv6 = /^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$/gi;
    const regexIpv6 = /^(?:^|(?<=\s))(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))(?=\s|$)$/gi;

    if (ip.includes('[') && ip.includes(']')) {
      ip = ip.substring(1, ip.length - 1);
    }
    return regexIpv4.test(ip) || regexIpv6.test(ip);
  }

  validatePort(port: string) {
    if (port.includes('[') && port.includes(']')) {
      port = port.substring(1, port.length - 1);
      let ports = port.split('-');
      if (ports.length > 2) {
        return false;
      }
      if (ports.length === 1) {
        let iport = Number(ports[0]);
        if (iport) {
          if (iport >= 1 && iport <= 4294967295) {
            return true;
          }
        }
        return false;
      }
      let min = Number(ports[0]);
      let max = Number(ports[1]);
      if (min && max) {
        if (min >= 1 && max <= 4294967295) {
          if (max >= 1 && min <= 4294967295) {
            return true;
          }
        }
      }
      return false;
    } else {
      let iport = Number(port);
      if (iport) {
        if (iport >= 1 && iport <= 4294967295) {
          return true;
        }
      }
      return false;
    }
  }

  validateSubnet(subnet: string) {
    if (Number(subnet)) {
      return true;
    }
    return false;
  }

  validateSubnets(subnet: string) {
    subnet = subnet.trim();

    if (subnet.includes('/')) {
      let combo = subnet.split('/');
      if (combo.length > 2) {
        return false;
      }
      if (combo[1].includes(':')) {
        let combo2 = combo[1].split(':');
        if (combo2.length > 2) {
          return false;
        }
        return this.validateIP(combo[0]) && this.validatePort(combo2[1]) && this.validateSubnet(combo2[0]);
      } else {
        return this.validateIP(combo[0]) && this.validateSubnet(combo[1]);
      }
    } else {
      if (subnet.includes(':[')) {
        let combo3 = subnet.split(':[');
        if (combo3.length > 2) {
          return false;
        }
        return this.validateIP(combo3[0]) && this.validatePort('[' + combo3[1]);
      } else {
        if (subnet.includes(':')) {
          let combo4 = subnet.split(':');
          if (combo4.length === 2) {
            return this.validateIP(combo4[0]) && this.validatePort(combo4[1]);
          }
        }
        return this.validateIP(subnet);
      }
    }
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

coreModule.controller('EditServiceDefCtrl', EditServiceDefCtrl);
