import React, { FC, useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { Select, Icon, LinkButton, CollapsableSection } from '@grafana/ui';
import { DiscoveryConfig } from 'app/features/server-configs/serverConfigTypes';
import { Checkbox, Field } from '@grafana/ui';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

interface Props {
  discoveryConfig: DiscoveryConfig;
  newPage: boolean;
  onSubmit: any;
  sensorList: string[];
}

export const DiscoveryConfEdit: FC<Props> = props => {
  const { register, handleSubmit, reset } = useForm<DiscoveryConfig>();
  const { onSubmit, discoveryConfig, sensorList } = props;
  const [sensorName, setSensorName] = useState(props.discoveryConfig.sensor_name);
  const [schedule, setSchedule] = useState(props.discoveryConfig.schedule);
  const [discoveryType, setdiscoveryType] = useState(props.discoveryConfig.discovery_type);
  const [dns_resolve, setDns_resolve] = useState(props.discoveryConfig.dns_resolve);
  const [dns_serverip, setdns_serverip] = useState(props.discoveryConfig.dns_serverip);
  const [top_ports, setTopPorts] = useState(props.discoveryConfig.top_ports);
  const [host_timeout_value, setTimeout] = useState(props.discoveryConfig.host_timeout_value);
  const [protocol, setProtocol] = useState(props.discoveryConfig.protocol);
  const [instrumentation, setinstrumentation] = useState(props.discoveryConfig.instrumentation);
  // const [host_username, sethost_username] = useState(props.discoveryConfig.host_username);
  // const [host_password, sethost_password] = useState('');
  const [ssh_username, setssh_username] = useState(props.discoveryConfig.ssh_username);
  const [ssh_password, setssh_password] = useState('');
  const [wmi_username, setwmi_username] = useState(props.discoveryConfig.wmi_username);
  const [wmi_password, setwmi_password] = useState('');
  const [snmp_community, setsnmp_community] = useState(props.discoveryConfig.snmp_community);
  const [snmp_version, setsnmp_version] = useState(props.discoveryConfig.snmp_version);
  const [authentication_protocol, setauthentication_protocol] = useState(
    props.discoveryConfig.snmp_authentication_protocol
  );
  const [encryption_protocol, setencryption_protocol] = useState(props.discoveryConfig.snmp_encryption_protocol);
  const [polling_interval, setpolling_interval] = useState(props.discoveryConfig.polling_interval_string);
  const [sensortype, setSensorType] = useState('');
  const [insConf, setInsConf] = useState(false);
  let sensornames: any = [];

  useEffect(() => {
    if (!props.newPage) {
      setSensorName(discoveryConfig.sensor_name);
      setSchedule(discoveryConfig.schedule);
      setdiscoveryType(discoveryConfig.discovery_type);
      setDns_resolve(discoveryConfig.dns_resolve);
      setProtocol(discoveryConfig.protocol);
      setinstrumentation(discoveryConfig.instrumentation);
      // if (host_username === undefined) sethost_username(props.discoveryConfig.host_username);
      if (ssh_username === undefined) setssh_username(props.discoveryConfig.ssh_username);
      if (wmi_username === undefined) setwmi_username(props.discoveryConfig.wmi_username);
      if (dns_serverip === undefined) setdns_serverip(props.discoveryConfig.dns_serverip);
      // sethost_password(discoveryConfig.host_password);
      if (snmp_community === undefined) setsnmp_community(props.discoveryConfig.snmp_community);
      // setpolling_interval(discoveryConfig.polling_interval);
      if (!encryption_protocol) setencryption_protocol(props.discoveryConfig.snmp_encryption_protocol);
      if (!authentication_protocol) setauthentication_protocol(props.discoveryConfig.snmp_authentication_protocol);
      if (!snmp_version) setsnmp_version(props.discoveryConfig.snmp_version);
    } else {
      if (discoveryType === undefined) setdiscoveryType('TCP');
      if (schedule === undefined) setSchedule('Daily');
      if (dns_resolve === undefined) setDns_resolve(true);
      // if (instrumentation === undefined) setinstrumentation('');
      if (!encryption_protocol) setencryption_protocol('None');
      if (!authentication_protocol) setauthentication_protocol('None');
    }
    if (encryption_protocol === '') setencryption_protocol('None');
    if (authentication_protocol === '') setauthentication_protocol('None');
  });
  useEffect(() => {
    setInstrumentation();
  }, [sensortype, discoveryType]);

  useEffect(() => {
    if (sensorName) {
      setSensorType(getSensorType(sensorName));
    }
  }, [sensorName]);

  useEffect(() => {
    if (!insConf) {
      setinstrumentation('');
    }
  }, [instrumentation]);

  const getSensorType = (sensorName: string) => {
    let sensorArr: string[] = sensorName.split('-');
    return sensorArr[sensorArr.length - 2];
  };

  const onSensorChange = (name: any) => {
    if (name.value) {
      name = name.value;
    }
    discoveryConfig.sensor_name = name;
    discoveryConfig.instrumentation = '';
    discoveryConfig.host_username = '';
    discoveryConfig.host_password = '';
    discoveryConfig.snmp_community = '';
    setSensorName(discoveryConfig.sensor_name);
    setinstrumentation(discoveryConfig.instrumentation);
    setInstrumentation();
  };

  const onScheduleChange = (name: any) => {
    if (name.value === '') {
      discoveryConfig.schedule = name;
    } else {
      discoveryConfig.schedule = name.value;
    }
    setSchedule(discoveryConfig.schedule);
  };

  const onToggleDiscoveryType = (type: string) => {
    discoveryConfig.discovery_type = type;
    setTopPorts(parseInt(getDefaultTopPorts(type), 10));
    setdiscoveryType(type);
  };

  const onSNMPVerionChange = (name: any) => {
    if (name.value === '') {
      discoveryConfig.snmp_version = name;
    } else {
      discoveryConfig.snmp_version = name.value;
    }
    setsnmp_version(discoveryConfig.snmp_version);
  };

  const onAuthProtocolChange = (protocol: any) => {
    if (!(protocol.value === '' || protocol.value === undefined)) {
      protocol = protocol.value;
    }
    if (protocol === 'None') {
      setencryption_protocol(protocol);
    }
    setauthentication_protocol(protocol);
    // setRouterConfig(routerConfig);
  };

  const onEncProtocolChange = (protocol: any) => {
    if (!(protocol.value === '' || protocol.value === undefined)) {
      protocol = protocol.value;
    }
    setencryption_protocol(protocol);
    // setRouterConfig(routerConfig);
  };

  const setInstrumentation = () => {
    if (discoveryType === 'TCP' && sensortype === 'SNMP') {
      setInsConf(false);
      if (instrumentation === 'SNMP') {
        setinstrumentation('');
      }
      return;
    } else if (discoveryType === 'UDP' && sensortype === 'LOG') {
      setInsConf(false);
      if (instrumentation === 'WMI' || instrumentation === 'SSH' || instrumentation === 'WMI/SSH') {
        setinstrumentation('');
      }
      return;
    }
    setInsConf(true);
    return;
  };

  const onToggleDnsResolve = (dns_resolve: boolean) => {
    discoveryConfig.dns_resolve = !dns_resolve;
    setDns_resolve(!dns_resolve);
  };

  const onToggleProtocol = (protocol: boolean) => {
    discoveryConfig.protocol = !protocol;
    setProtocol(!protocol);
  };

  const getInstrumentationStatus = (type: string) => {
    if (type === 'WMI') {
      if (instrumentation === 'WMI' || instrumentation === 'WMI/SSH') {
        return ' Enabled';
      } else {
        return ' Disabled';
      }
    } else if (type === 'SSH') {
      if (instrumentation === 'SSH' || instrumentation === 'WMI/SSH') {
        return ' Enabled';
      } else {
        return ' Disabled';
      }
    }
    return;
  };

  const onToggleInstrumentation = (type: string) => {
    if (type === 'SNMP' && discoveryType === 'TCP') {
      appEvents.emit(AppEvents.alertError, ['Please select UDP to Instrument in SNMP']);
    } else if ((type === 'WMI' || type === 'SSH' || type === 'WMI/SSH') && discoveryType === 'UDP') {
      appEvents.emit(AppEvents.alertError, ['Please select TCP to Instrument in WMI/SSH']);
    }

    if (!insConf) {
      setinstrumentation('');
      return;
    }
    // console.log(instrumentation, type);
    if (instrumentation === 'WMI/SSH') {
      if (type === 'WMI') {
        discoveryConfig.instrumentation = 'SSH';
        setinstrumentation('SSH');
      } else if (type === 'SSH') {
        discoveryConfig.instrumentation = 'WMI';
        setinstrumentation('WMI');
      }
    } else if (instrumentation === 'SSH') {
      if (type === 'WMI') {
        discoveryConfig.instrumentation = 'WMI/SSH';
        setinstrumentation('WMI/SSH');
      } else if (type === 'SSH') {
        discoveryConfig.instrumentation = '';
        setinstrumentation('');
      }
    } else if (instrumentation === 'WMI') {
      if (type === 'WMI') {
        discoveryConfig.instrumentation = '';
        setinstrumentation('');
      } else if (type === 'SSH') {
        discoveryConfig.instrumentation = 'WMI/SSH';
        setinstrumentation('WMI/SSH');
      }
    } else if (instrumentation === 'SNMP') {
      if (type === 'SNMP') {
        discoveryConfig.instrumentation = '';
        setinstrumentation('');
      }
    } else {
      discoveryConfig.instrumentation = type;
      setinstrumentation(type);
    }

    // if (instrumentation === type) {
    //   discoveryConfig.instrumentation = '';
    //   setinstrumentation('');
    //   return;
    // }
    // discoveryConfig.instrumentation = type;
    // setinstrumentation(type);
  };

  if (sensorList) {
    sensorList.forEach(sensor => {
      sensornames.push({ value: sensor });
    });
  }

  const selectSensorName = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: sensornames,
    value: sensorName,
    disabled: false,
    width: 38,
  };

  const snmpVersions: any = [{ value: 'v1' }, { value: 'v2c' }, { value: 'v3' }];
  const selectSNMPVersion = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: snmpVersions,
    value: snmp_version,
    disabled: false,
    width: 38,
  };

  const authProtocols: any = [{ value: 'None' }, { value: 'MD5' }, { value: 'SHA1' }, { value: 'SHA256' }];
  const selectAuthProtocol = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: authProtocols,
    // value: { value: routerConfig.version },
    value: authentication_protocol ? authentication_protocol : authProtocols[0],
    disabled: false,
    width: 38,
  };

  const encProtocols: any = [
    { value: 'None' },
    { value: 'DES56' },
    { value: 'AES128' },
    { value: 'AES192' },
    { value: 'AES256' },
  ];
  const selectEncProtocols = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: encProtocols,
    // value: { value: routerConfig.version },
    value: encryption_protocol ? encryption_protocol : encProtocols[0],
    disabled: false,
    width: 38,
  };

  const scheduleList: any = [{ value: 'Daily' }, { value: 'Weekly' }, { value: 'Monthly' }];
  const selectSchedule = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: scheduleList,
    value: schedule,
    disabled: false,
    width: 38,
  };

  const validateAndSubmit = (
    newdiscoveryConfig: any,
    id: string,
    sensorName: string,
    schedule: string,
    dns_resolve: boolean,
    discoveryType: string
  ) => {
    if (sensorName === '' || sensorName === undefined) {
      appEvents.emit(AppEvents.alertError, ['Please select Sensor Name']);
    } else if (schedule === '' || schedule === undefined) {
      appEvents.emit(AppEvents.alertError, ['Please select schedule']);
    } else if (newdiscoveryConfig.top_ports > 15000) {
      appEvents.emit(AppEvents.alertError, ['Top Ports should not exceed 15000']);
    } else if (newdiscoveryConfig.host_timeout_value > 300) {
      appEvents.emit(AppEvents.alertError, ['Timeout Value should not exceed 300seconds']);
    } else {
      if (instrumentation === 'SSH') {
        if (newdiscoveryConfig.ssh_username === undefined) {
          if (ssh_username === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter ssh username']);
            return;
          } else {
            newdiscoveryConfig.ssh_username = ssh_username;
          }
        }
        if (newdiscoveryConfig.ssh_password === '' || newdiscoveryConfig.ssh_password === undefined) {
          if (ssh_password === '') {
            appEvents.emit(AppEvents.alertError, ['Please enter ssh password']);
            return;
          } else {
            newdiscoveryConfig.ssh_password = ssh_password;
          }
        }
      } else if (instrumentation === 'WMI') {
        if (newdiscoveryConfig.wmi_username === undefined) {
          if (wmi_username === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter wmi username']);
            return;
          } else {
            newdiscoveryConfig.wmi_username = wmi_username;
          }
        }
        if (newdiscoveryConfig.wmi_password === '' || newdiscoveryConfig.wmi_password === undefined) {
          if (wmi_password === '') {
            appEvents.emit(AppEvents.alertError, ['Please enter wmi password']);
            return;
          } else {
            newdiscoveryConfig.wmi_password = wmi_password;
          }
        }
      } else if (instrumentation === 'WMI/SSH') {
        if (newdiscoveryConfig.ssh_username === undefined) {
          if (ssh_username === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter ssh username']);
            return;
          } else {
            newdiscoveryConfig.ssh_username = ssh_username;
          }
        }
        if (newdiscoveryConfig.ssh_password === '' || newdiscoveryConfig.ssh_password === undefined) {
          if (ssh_password === '') {
            appEvents.emit(AppEvents.alertError, ['Please enter ssh password']);
            return;
          } else {
            newdiscoveryConfig.ssh_password = ssh_password;
          }
        }
        if (newdiscoveryConfig.wmi_username === undefined) {
          if (wmi_username === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter wmi username']);
            return;
          } else {
            newdiscoveryConfig.wmi_username = wmi_username;
          }
        }
        if (newdiscoveryConfig.wmi_password === '' || newdiscoveryConfig.wmi_password === undefined) {
          if (wmi_password === '') {
            appEvents.emit(AppEvents.alertError, ['Please enter wmi password']);
            return;
          } else {
            newdiscoveryConfig.wmi_password = wmi_password;
          }
        }
      } else if (instrumentation === 'SNMP') {
        newdiscoveryConfig.snmp_version = snmp_version;
        if (newdiscoveryConfig.snmp_version === undefined) {
          appEvents.emit(AppEvents.alertError, ['Please select snmp version']);
          return;
        }

        if (snmp_version === 'v3') {
          newdiscoveryConfig.snmp_authentication_protocol = authentication_protocol;
          newdiscoveryConfig.snmp_encryption_protocol = encryption_protocol;

          if (newdiscoveryConfig.snmp_user_name === '' || newdiscoveryConfig.snmp_user_name === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter snmp username']);
            return;
          }

          if (authentication_protocol === '' || authentication_protocol === undefined) {
            newdiscoveryConfig.snmp_authentication_protocol = 'None';
          }
          if (encryption_protocol === '' || encryption_protocol === undefined) {
            newdiscoveryConfig.snmp_encryption_protocol = 'None';
          }
          if (newdiscoveryConfig.snmp_authentication_protocol !== 'None') {
            if (
              newdiscoveryConfig.snmp_authentication_password === '' ||
              newdiscoveryConfig.snmp_authentication_password === undefined
            ) {
              appEvents.emit(AppEvents.alertError, ['Please enter snmp authentication password']);
              return;
            }
            if (newdiscoveryConfig.snmp_encryption_protocol !== 'None') {
              if (
                newdiscoveryConfig.snmp_encryption_password === '' ||
                newdiscoveryConfig.snmp_encryption_password === undefined
              ) {
                appEvents.emit(AppEvents.alertError, ['Please enter snmp encryption password']);
                return;
              }
            }
          }
        } else {
          if (snmp_community === undefined) {
            appEvents.emit(AppEvents.alertError, ['Please enter SNMP community']);
            return;
          } else {
            newdiscoveryConfig.snmp_community = snmp_community;
          }
        }
      }
      if (newdiscoveryConfig.top_ports === undefined) {
        newdiscoveryConfig.top_ports = parseInt(getDefaultTopPorts(discoveryType), 10);
      }
      if (newdiscoveryConfig.host_timeout_value === undefined) {
        newdiscoveryConfig.host_timeout_value = parseInt(getTimeoutVal(), 10);
      }
      if (dns_resolve === undefined) {
        newdiscoveryConfig.dns_resolve = false;
      } else {
        newdiscoveryConfig.dns_resolve = dns_resolve;
      }

      if (newdiscoveryConfig.dns_resolve) {
        if (newdiscoveryConfig.dns_serverip === undefined) {
          if (dns_serverip !== undefined) {
            newdiscoveryConfig.dns_serverip = dns_serverip;
          }
        }
      }

      if (protocol === undefined) {
        newdiscoveryConfig.protocol = false;
      } else {
        newdiscoveryConfig.protocol = protocol;
      }
      if (getPollingInterval() === '') {
        appEvents.emit(AppEvents.alertError, ['Please enter polling interval']);
        return;
      }
      // else {
      //   newdiscoveryConfig.polling_interval_string = parseInt(getPollingInterval(), 10);
      //   if (newdiscoveryConfig.polling_interval % 5 !== 0) {
      //     appEvents.emit(AppEvents.alertError, ['polling interval should be in 5 minutes interval']);
      //     return;
      //   }
      //   if (newdiscoveryConfig.polling_interval_string > '60') {
      //     appEvents.emit(AppEvents.alertError, ['polling interval should not exceed 60 minutes']);
      //     return;
      //   }
      // }
      newdiscoveryConfig.discovery_type = discoveryType;
      newdiscoveryConfig.schedule = schedule;
      newdiscoveryConfig.sensor_name = sensorName;
      newdiscoveryConfig.instrumentation = instrumentation;
      // console.log('newdiscoveryConfig', newdiscoveryConfig);
      onSubmit(newdiscoveryConfig, id);
    }
  };

  const getPassROnly = () => {
    if (discoveryConfig.instrumentation === 'SNMP' && (instrumentation === 'WMI' || instrumentation === 'SSH')) {
      return true;
    }
    return false;
  };

  const getDefaultTopPorts = (discoveryType: string) => {
    if (top_ports !== undefined) {
      return top_ports.toString();
    }
    if (props.newPage) {
      if (discoveryType === 'TCP' || discoveryType === undefined) {
        return '200';
      } else if (discoveryType === 'UDP') {
        return '100';
      }
    } else {
      if (discoveryConfig.top_ports) {
        return discoveryConfig.top_ports.toString();
      }
    }
    return '';
  };

  const getDnsServerIPVal = () => {
    if (dns_serverip !== undefined) {
      return dns_serverip;
    }
    if (props.newPage) {
      return '';
    } else if (discoveryConfig.dns_serverip) {
      return discoveryConfig.dns_serverip;
    }
    return '';
  };

  const getTimeoutVal = () => {
    if (host_timeout_value !== undefined) {
      return host_timeout_value.toString();
    }
    if (props.newPage) {
      return '300';
    } else if (discoveryConfig.host_timeout_value) {
      return discoveryConfig.host_timeout_value.toString();
    }
    return '300';
  };

  // const getUserNameVal = () => {
  //   if (host_username !== undefined) {
  //     return host_username;
  //   }
  //   if (props.newPage) {
  //     return '';
  //   } else if (discoveryConfig.host_username) {
  //     return discoveryConfig.host_username;
  //   }
  //   return '';
  // };

  const getSSHUserName = () => {
    if (ssh_username !== undefined) {
      return ssh_username;
    }
    if (props.newPage) {
      return '';
    } else if (discoveryConfig.ssh_username) {
      return discoveryConfig.ssh_username;
    }
    return '';
  };

  const getWMIUserName = () => {
    if (wmi_username !== undefined) {
      return wmi_username;
    }
    if (props.newPage) {
      return '';
    } else if (discoveryConfig.wmi_username) {
      return discoveryConfig.wmi_username;
    }
    return '';
  };

  const getSnmpCommunityVal = () => {
    if (snmp_community !== undefined) {
      return snmp_community;
    }
    if (props.newPage) {
      return '';
    } else if (discoveryConfig.snmp_community) {
      return discoveryConfig.snmp_community;
    }
    return '';
  };

  const getPollingInterval = () => {
    if (polling_interval !== undefined) {
      return polling_interval;
    }
    if (props.newPage) {
      return '5';
    } else if (discoveryConfig.polling_interval_string) {
      return discoveryConfig.polling_interval_string;
    }
    return '5';
  };

  const getDNSResolve = () => {
    if (props.newPage) {
      if (dns_resolve === undefined) {
        return true;
      } else {
        return dns_resolve;
      }
    } else {
      return dns_resolve;
    }
  };

  const getAuthPassEditIcon = (): boolean => {
    if (authentication_protocol === 'None' || props.discoveryConfig.snmp_authentication_protocol === 'None') {
      return false;
    }
    if (discoveryConfig.snmp_version !== 'v3' && snmp_version === 'v3') {
      return false;
    }
    return true;
  };

  const getAuthPassRO = (): boolean => {
    if (authentication_protocol === 'None') {
      return true;
    }
    // if (props.newPage) {
    //   if (props.discoveryConfig.snmp_authentication_protocol === 'None') {
    //     return true;
    //   }
    // } else {
    //   if (props.discoveryConfig.snmp_authentication_protocol !== 'None') {
    //     if (discoveryConfig.snmp_version !== 'v3' && snmp_version === 'v3') {
    //       return false;
    //     }
    //     return true;
    //   }
    // }
    return false;
  };

  const getEncPassEditIcon = (): boolean => {
    if (encryption_protocol === 'None' || props.discoveryConfig.snmp_encryption_protocol === 'None') {
      return false;
    }
    if (discoveryConfig.snmp_version !== 'v3' && snmp_version === 'v3') {
      return false;
    }
    return true;
  };

  const getEncPassRO = (): boolean => {
    if (encryption_protocol === 'None') {
      return true;
    }
    // if (props.newPage) {
    //   if (props.discoveryConfig.snmp_encryption_protocol === 'None') {
    //     return true;
    //   }
    // } else {
    //   if (props.discoveryConfig.snmp_encryption_protocol !== 'None') {
    //     if (discoveryConfig.snmp_version !== 'v3' && snmp_version === 'v3') {
    //       return false;
    //     }
    //     return true;
    //   }
    // }
    return false;
  };

  const getVersionThreeFields = () => {
    return (
      <div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">User Name</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="snmp_user_name"
            className="gf-form-input width-18"
            defaultValue={discoveryConfig ? discoveryConfig.snmp_user_name : ''}
            ref={register({ required: true })}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Context</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="snmp_context"
            className="gf-form-input width-18"
            defaultValue={discoveryConfig ? discoveryConfig.snmp_context : ''}
            // value={discoveryConfig.trapPort}
            ref={register({ required: false })}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Authentication Protocol</span>
          <span className="width-2"></span>
          <Select
            {...selectAuthProtocol}
            onChange={e => onAuthProtocolChange(e)}
            prefix={<Icon name="exchange-alt" />}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Authentication Password</span>
          <span className="width-2"></span>
          <input
            type="password"
            name="snmp_authentication_password"
            className="gf-form-input width-18"
            ref={register({ required: props.newPage && discoveryConfig == null })}
            placeholder={getAuthPassEditIcon() ? '*********' : ''}
            readOnly={getAuthPassRO()}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Encryption Protocol</span>
          <span className="width-2"></span>
          <Select
            {...selectEncProtocols}
            // isOptionDisabled={() => true}
            disabled={authentication_protocol === 'None'}
            onChange={e => onEncProtocolChange(e)}
            prefix={<Icon name="exchange-alt" />}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Encryption Password</span>
          <span className="width-2"></span>
          <input
            type="password"
            name="snmp_encryption_password"
            className="gf-form-input width-18"
            ref={register({ required: props.newPage && discoveryConfig == null })}
            placeholder={getEncPassEditIcon() ? '*********' : ''}
            readOnly={getEncPassRO()}
          />
        </div>
      </div>
    );
  };

  return (
    <div>
      <h2>Discovery and Instrumentation</h2>
      <br></br>
      <form
        id="edit-discovery"
        onSubmit={handleSubmit(data =>
          validateAndSubmit(data, discoveryConfig.id, sensorName, schedule, dns_resolve, discoveryType)
        )}
      >
        <h4>Discovery Configuration</h4>
        {/* <h4 style={{ marginLeft: '5%' }}>Discovery Configuration</h4> */}
        {/* <br></br> */}
        <div className="gf-form-group">
          {/* <div className="gf-form-group" style={{ marginLeft: '10%' }}> */}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Sensor Name</span>
            <span className="width-2"></span>
            <Select {...selectSensorName} onChange={e => onSensorChange(e)} prefix={<Icon name="robot" />} />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Subnets</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="subnets"
              className="gf-form-input width-18"
              defaultValue={discoveryConfig ? discoveryConfig.subnets : ''}
              ref={register({ required: true })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Schedule</span>
            <span className="width-2"></span>
            <Select
              {...selectSchedule}
              className="schedule"
              onChange={e => onScheduleChange(e)}
              prefix={<Icon name="robot" />}
            />
          </div>
          <br></br>
          <div style={{ marginLeft: '5%', marginRight: '30%' }}>
            <CollapsableSection label={`Choose Extra Options`} isOpen={false}>
              <div>
                {/* <div style={{ marginLeft: '10%' }}> */}
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-10">Port Discovery</span>
                  <span className="width-2"></span>
                  <span className="gf-form-label width-3">TCP</span>
                  <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                    <Field>
                      <Checkbox
                        name="discovery_type"
                        value={discoveryType === 'TCP'}
                        onChange={() => onToggleDiscoveryType('TCP')}
                        label={discoveryType === 'TCP' ? ' Enabled' : ' Disabled'}
                      />
                    </Field>
                  </div>
                  <span className="width-4"></span>
                  <span className="gf-form-label width-3">UDP</span>
                  <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                    <Field>
                      <Checkbox
                        name="discovery_type"
                        value={discoveryType === 'UDP'}
                        onChange={() => onToggleDiscoveryType('UDP')}
                        label={discoveryType === 'UDP' ? ' Enabled' : ' Disabled'}
                      />
                    </Field>
                  </div>
                </div>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-10">Top Ports</span>
                  <span className="width-2"></span>
                  <input
                    type="number"
                    name="top_ports"
                    value={getDefaultTopPorts(discoveryType)}
                    onChange={e => setTopPorts(parseInt(e.target.value, 10))}
                    className="gf-form-input width-18"
                    ref={register({ required: true })}
                  />
                </div>
                <br></br>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-10">Protocol Discovery</span>
                  <span className="width-2"></span>
                  <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                    <Field>
                      <Checkbox
                        name="protocol"
                        value={props.discoveryConfig.protocol === true}
                        onChange={() => onToggleProtocol(protocol)}
                        label={protocol ? ' Enabled' : ' Disabled'}
                      />
                    </Field>
                  </div>
                </div>
                {/* <br></br> */}
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-10">DNS Resolve</span>
                  <span className="width-2"></span>
                  <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                    <Field>
                      <Checkbox
                        name="dns_resolve"
                        value={getDNSResolve()}
                        onChange={() => onToggleDnsResolve(dns_resolve)}
                        label={getDNSResolve() ? ' Enabled' : ' Disabled'}
                      />
                    </Field>
                  </div>
                </div>
                {getDNSResolve() && (
                  <div className="gf-form gf-form-inline">
                    <span className="gf-form-label width-10">DNS Server IP</span>
                    <span className="width-2"></span>
                    <input
                      type="text"
                      name="dns_serverip"
                      className="gf-form-input width-18"
                      value={getDnsServerIPVal()}
                      onChange={e => setdns_serverip(e.target.value)}
                      ref={register({ required: false })}
                    />
                  </div>
                )}
                <br></br>
                <div className="gf-form gf-form-inline">
                  <span className="gf-form-label width-12">Host Timeout Value(seconds)</span>
                  <span className="width-1"></span>
                  <input
                    type="number"
                    name="host_timeout_value"
                    className="gf-form-input width-18"
                    value={getTimeoutVal()}
                    onChange={e => setTimeout(parseInt(e.target.value, 10))}
                    // defaultValue={
                    //   discoveryConfig.host_timeout_value ? discoveryConfig.host_timeout_value.toString() : '300'
                    // }
                    ref={register({ required: true })}
                  />
                </div>
              </div>
            </CollapsableSection>
            {/* <br></br> */}
          </div>
        </div>
        <div className="gf-form-group">
          {/* <div className="gf-form-group" style={{ marginLeft: '5%' }}> */}
          <div style={{ marginRight: '28%' }}>
            <CollapsableSection label={`Instrumentation Settings`} isOpen={false}>
              <div>
                {/* <div style={{ marginLeft: '5%' }}> */}
                {!sensortype && (
                  <div style={{ marginLeft: '5%' }}>
                    <h6>Please select Sensor to configure Instrumentation</h6>
                  </div>
                )}
                <div className="gf-form gf-form-inline">
                  {sensortype === 'LOG' && (
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">Instrumentation</span>
                      <span className="width-2"></span>
                      <span className="gf-form-label width-3">WMI</span>
                      <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                        <Field>
                          <Checkbox
                            name="instrumentation"
                            value={instrumentation === 'WMI' || instrumentation === 'WMI/SSH'}
                            onChange={() => onToggleInstrumentation('WMI')}
                            // label={instrumentation === 'WMI' || 'WMI/SSH' ? ' Enabled' : ' Disabled'}
                            label={getInstrumentationStatus('WMI')}
                          />
                        </Field>
                      </div>
                      <span className="width-4"></span>
                      <span className="gf-form-label width-3">SSH</span>
                      <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                        <Field>
                          <Checkbox
                            name="instrumentation"
                            value={instrumentation === 'SSH' || instrumentation === 'WMI/SSH'}
                            onChange={() => onToggleInstrumentation('SSH')}
                            // label={instrumentation === 'SSH' || 'WMI/SSH' ? ' Enabled' : ' Disabled'}
                            label={getInstrumentationStatus('SSH')}
                          />
                        </Field>
                      </div>
                    </div>
                    // <div className="gf-form gf-form-inline">
                    //   <span className="gf-form-label width-10">Instrumentation</span>
                    //   <span className="width-2"></span>
                    //   <span className="gf-form-label width-5">WMI/SSH</span>
                    //   <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                    //     <Field>
                    //       <Checkbox
                    //         name="instrumentation"
                    //         value={instrumentation === 'WMI/SSH' && insConf}
                    //         onChange={() => onToggleInstrumentation('WMI/SSH')}
                    //         label={instrumentation === 'WMI/SSH' ? ' Enabled' : ' Disabled'}
                    //       />
                    //     </Field>
                    //   </div>
                    // </div>
                  )}
                  {/* <span className="width-3"></span> */}
                  {sensortype === 'SNMP' && (
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">Instrumentation</span>
                      <span className="width-2"></span>
                      <span className="gf-form-label width-4">SNMP</span>
                      <div style={{ paddingTop: '5px', marginBottom: '-8px' }}>
                        <Field>
                          <Checkbox
                            name="instrumentation"
                            value={instrumentation === 'SNMP' && insConf}
                            onChange={() => onToggleInstrumentation('SNMP')}
                            label={instrumentation === 'SNMP' ? ' Enabled' : ' Disabled'}
                          />
                        </Field>
                      </div>
                    </div>
                  )}
                </div>
                {instrumentation === 'SNMP' && (
                  <>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">SNMP Version</span>
                      <span className="width-2"></span>
                      <Select
                        {...selectSNMPVersion}
                        onChange={e => onSNMPVerionChange(e)}
                        prefix={<Icon name="robot" />}
                      />
                    </div>
                    {(snmp_version === 'v1' || snmp_version === 'v2c') && (
                      <>
                        <div className="gf-form gf-form-inline">
                          <span className="gf-form-label width-10">Community(read)</span>
                          <span className="width-2"></span>
                          <input
                            type="text"
                            name="snmp_community"
                            className="gf-form-input width-18"
                            value={getSnmpCommunityVal()}
                            // defaultValue={discoveryConfig.snmp_community ? discoveryConfig.snmp_community : ''}
                            ref={register({ required: true })}
                            onChange={e => setsnmp_community(e.target.value)}
                          />
                        </div>
                      </>
                    )}
                    {snmp_version === 'v3' && getVersionThreeFields()}
                  </>

                  // <div className="gf-form gf-form-inline">
                  //   <span className="gf-form-label width-10">Community(read)</span>
                  //   <span className="width-2"></span>
                  //   <input
                  //     type="text"
                  //     name="snmp_community"
                  //     className="gf-form-input width-18"
                  //     value={getSnmpCommunityVal()}
                  //     // defaultValue={discoveryConfig.snmp_community ? discoveryConfig.snmp_community : ''}
                  //     ref={register({ required: true })}
                  //     onChange={e => setsnmp_community(e.target.value)}
                  //   />
                  // </div>
                )}
                {instrumentation === 'SSH' && (
                  <div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">SSH Username</span>
                      <span className="width-2"></span>
                      <input
                        type="text"
                        name="ssh_username"
                        className="gf-form-input width-18"
                        value={getSSHUserName()}
                        onChange={e => setssh_username(e.target.value)}
                        // defaultValue={discoveryConfig.host_username ? discoveryConfig.host_username : ''}
                        ref={register({ required: props.newPage })}
                      />
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">SSH Password</span>
                      <span className="width-2"></span>
                      <input
                        type="password"
                        name="ssh_password"
                        value={ssh_password}
                        className="gf-form-input width-18"
                        placeholder={props.newPage ? '' : '*********'}
                        ref={register({ required: props.newPage })}
                        readOnly={getPassROnly()}
                        onChange={e => setssh_password(e.target.value)}
                      />
                      {getPassROnly() && (
                        <Icon
                          name="pen"
                          size="xl"
                          // onClick={editPwd}
                          style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                        />
                      )}
                    </div>
                  </div>
                )}
                {instrumentation === 'WMI' && (
                  <div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">WMI Username</span>
                      <span className="width-2"></span>
                      <input
                        type="text"
                        name="wmi_username"
                        className="gf-form-input width-18"
                        value={getWMIUserName()}
                        onChange={e => setwmi_username(e.target.value)}
                        // defaultValue={discoveryConfig.host_username ? discoveryConfig.host_username : ''}
                        ref={register({ required: props.newPage })}
                      />
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-10">WMI Password</span>
                      <span className="width-2"></span>
                      <input
                        type="password"
                        name="wmi_password"
                        value={wmi_password}
                        className="gf-form-input width-18"
                        placeholder={props.newPage ? '' : '*********'}
                        ref={register({ required: props.newPage })}
                        readOnly={getPassROnly()}
                        onChange={e => setwmi_password(e.target.value)}
                      />
                      {getPassROnly() && (
                        <Icon
                          name="pen"
                          size="xl"
                          // onClick={editPwd}
                          style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                        />
                      )}
                    </div>
                  </div>
                )}
                {instrumentation === 'WMI/SSH' && (
                  <div>
                    <div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-10">WMI Username</span>
                        <span className="width-2"></span>
                        <input
                          type="text"
                          name="wmi_username"
                          className="gf-form-input width-18"
                          value={getWMIUserName()}
                          onChange={e => setwmi_username(e.target.value)}
                          // defaultValue={discoveryConfig.host_username ? discoveryConfig.host_username : ''}
                          ref={register({ required: props.newPage })}
                        />
                      </div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-10">WMI Password</span>
                        <span className="width-2"></span>
                        <input
                          type="password"
                          name="wmi_password"
                          value={wmi_password}
                          className="gf-form-input width-18"
                          placeholder={props.newPage ? '' : '*********'}
                          ref={register({ required: props.newPage })}
                          readOnly={getPassROnly()}
                          onChange={e => setwmi_password(e.target.value)}
                        />
                        {getPassROnly() && (
                          <Icon
                            name="pen"
                            size="xl"
                            // onClick={editPwd}
                            style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                          />
                        )}
                      </div>
                    </div>
                    <div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-10">SSH Username</span>
                        <span className="width-2"></span>
                        <input
                          type="text"
                          name="ssh_username"
                          className="gf-form-input width-18"
                          value={getSSHUserName()}
                          onChange={e => setssh_username(e.target.value)}
                          // defaultValue={discoveryConfig.host_username ? discoveryConfig.host_username : ''}
                          ref={register({ required: props.newPage })}
                        />
                      </div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-10">SSH Password</span>
                        <span className="width-2"></span>
                        <input
                          type="password"
                          name="ssh_password"
                          value={ssh_password}
                          className="gf-form-input width-18"
                          placeholder={props.newPage ? '' : '*********'}
                          ref={register({ required: props.newPage })}
                          readOnly={getPassROnly()}
                          onChange={e => setssh_password(e.target.value)}
                        />
                        {getPassROnly() && (
                          <Icon
                            name="pen"
                            size="xl"
                            // onClick={editPwd}
                            style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                          />
                        )}
                      </div>
                    </div>
                  </div>
                  // <div>
                  //   <div className="gf-form gf-form-inline">
                  //     <span className="gf-form-label width-10">Username</span>
                  //     <span className="width-2"></span>
                  //     <input
                  //       type="text"
                  //       name="host_username"
                  //       className="gf-form-input width-18"
                  //       value={getUserNameVal()}
                  //       onChange={e => sethost_username(e.target.value)}
                  //       // defaultValue={discoveryConfig.host_username ? discoveryConfig.host_username : ''}
                  //       ref={register({ required: props.newPage })}
                  //     />
                  //   </div>
                  //   <div className="gf-form gf-form-inline">
                  //     <span className="gf-form-label width-10">Password</span>
                  //     <span className="width-2"></span>
                  //     <input
                  //       type="password"
                  //       name="host_password"
                  //       value={host_password}
                  //       className="gf-form-input width-18"
                  //       placeholder={props.newPage ? '' : '*********'}
                  //       ref={register({ required: props.newPage })}
                  //       readOnly={getPassROnly()}
                  //       onChange={e => sethost_password(e.target.value)}
                  //     />
                  //     {getPassROnly() && (
                  //       <Icon
                  //         name="pen"
                  //         size="xl"
                  //         // onClick={editPwd}
                  //         style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                  //       />
                  //     )}
                  //   </div>
                  // </div>
                )}
                {sensortype && (
                  <div className="gf-form gf-form-inline">
                    <span className="gf-form-label width-10">Polling Interval(minutes)</span>
                    <span className="width-2"></span>
                    <input
                      type="text"
                      name="polling_interval_string"
                      className="gf-form-input width-18"
                      value={getPollingInterval()}
                      // defaultValue={discoveryConfig.polling_interval ? discoveryConfig.polling_interval.toString() : '5'}
                      ref={register({ required: false })}
                      onChange={e => setpolling_interval(e.target.value)}
                    />
                  </div>
                )}
              </div>
            </CollapsableSection>
          </div>
          <br></br>
          {/* <br></br> */}
        </div>
        <div className="gf-form" style={{ marginLeft: 'auto', marginRight: '6%', width: '50%', display: 'block' }}>
          <div className="gf-form-inline">
            <div>
              <button type="submit" className="btn btn-primary mr-1 width-7">
                Save
              </button>
            </div>
            <span className="width-3"></span>
            <LinkButton onClick={() => reset()} size="xs" href="/entityconfig">
              Back
            </LinkButton>
          </div>
        </div>
      </form>
    </div>
  );
};
