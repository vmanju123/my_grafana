import React, { FC, useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { HostConfig, ServerConfig } from '../../../serverConfigTypes';
import { Select, Icon, LinkButton, TextArea } from '@grafana/ui';
import { HostPwdPopup } from './HostPwdPopup';
import '../../../style/host_popup.css';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
// import { Checkbox, Field } from '@grafana/ui';

interface Props {
  serverConfig: ServerConfig;
  newPage: boolean;
  selectedProtocol: any;
  selectedSensor: any;
  onSubmit: any;
  sensorList: string[];
  has_KeyOnStart: boolean;
}

export const HostConfigEdit: FC<Props> = props => {
  const [selectedProtocol, setselectedProtocol] = useState(props.selectedProtocol);
  const [selectedSensor, setselectedSensor] = useState(props.selectedSensor);
  const [serverConfig, setserverConfig] = useState(props.serverConfig);
  const [type, setType] = useState(props.serverConfig.name);
  const [platform, setPlatform] = useState(props.serverConfig.ncm_platform);
  const [pwdPopup, setPwdPopup] = useState(false);
  const { register, handleSubmit, reset } = useForm<HostConfig>();
  const [port, setPort] = useState('');
  const [fileData, setFileData] = useState({} as any);
  const [editNcmCred, setEditNcmCred] = useState(props.newPage);
  const [editHostCred, setEditHostCred] = useState(props.newPage);
  const [aliasName, setAliasName] = useState(props.serverConfig.alias_name);

  const { onSubmit, sensorList, has_KeyOnStart } = props;
  let sensornames: any = [];

  const isEmptyObject = (obj: unknown): boolean => {
    return typeof obj === 'object' && obj !== null && Object.keys(obj).length === 0;
  };

  useEffect(() => {
    if (!props.newPage) {
      if (!serverConfig.id && props.serverConfig) {
        setserverConfig(props.serverConfig);
      }
      if (serverConfig.id !== props.serverConfig.id) {
        setserverConfig(props.serverConfig);
      }
      if (props.serverConfig) {
        setPort(props.serverConfig.accessport);
      }
    } else {
      if (type === undefined) {
        setType('host');
        serverConfig.name = 'host';
      }
      if (isEmptyObject(selectedProtocol)) {
        setselectedProtocol({ value: 'ssh' });
        serverConfig.protocol = 'ssh';
      }
      setserverConfig(serverConfig);
    }
    if (type === 'ncm-device' && selectedProtocol.value === 'wmi') {
      setselectedProtocol({ value: 'ssh' });
    }
    if (type === 'host' && selectedProtocol.value === 'telnet') {
      setselectedProtocol({ value: 'ssh' });
    }

    if (selectedProtocol === undefined && props.selectedProtocol) {
      setselectedProtocol({ value: props.selectedProtocol });
    }
    if (selectedSensor === undefined && props.selectedSensor) {
      setselectedSensor({ value: props.selectedSensor });
    }
  }, [type, selectedProtocol]);

  const onProtocolChange = (protocol: any) => {
    // reset();
    setselectedProtocol(protocol);
    serverConfig.protocol = protocol.value;
    setPortForProtocol(serverConfig.protocol);
    setserverConfig(serverConfig);
  };

  const onTypeChange = (type: any) => {
    if (selectedProtocol === 'wmi') {
      setselectedProtocol('ssh');
      serverConfig.protocol = 'ssh';
      setPortForProtocol(serverConfig.protocol);
      // setserverConfig(serverConfig);
    }
    setType(type.value);
    serverConfig.name = type.value;
    setserverConfig(serverConfig);
  };

  const onPlatformChange = (platform: any) => {
    setPlatform(platform.value);
    serverConfig.ncm_platform = platform.value;
    setserverConfig(serverConfig);
    setAliasName(getaliasName(platform.value));
  };

  const onToggleEditNcmCred = () => {
    // serverConfig.ncm_platform = platform.value;
    setEditNcmCred(!editNcmCred);
  };

  const onToggleEditHostCred = () => {
    // serverConfig.ncm_platform = platform.value;
    setEditHostCred(!editHostCred);
  };

  const setPortForProtocol = (protocol: string) => {
    if (protocol === 'ssh') {
      setPort('22');
    } else if (protocol === 'wmi') {
      setPort('135');
    } else if (protocol === 'winrm') {
      setPort('5986');
    } else if (protocol === 'telnet') {
      setPort('23');
    }
  };

  const onSensorChange = (sensorname: any) => {
    // reset();
    setselectedSensor(sensorname);
    serverConfig.host_sensor_name = sensorname.value;
    setserverConfig(serverConfig);
  };

  // const editPwd = () => {
  //   if (pwdPopup) setPwdPopup(false);
  //   setPwdPopup(true);
  // };

  const closePopUp = () => {
    setPwdPopup(false);
  };

  const changeHostname = (hostname: any) => {
    serverConfig.hostname = hostname;
    setserverConfig(serverConfig);
  };

  const changeAliasName = (alias_name: any) => {
    serverConfig.alias_name = alias_name;
    setserverConfig(serverConfig);
  };

  const changeAliasNameGroup = (event: any) => {
    setAliasName(event.target.value);
  };

  const changeAccessport = (port: any) => {
    serverConfig.accessport = port;
    setserverConfig(serverConfig);
  };

  // const protocols: any = [{ value: 'ssh' }, { value: 'wmi' }, { value: 'winrm' }];
  const protocols: any = [{ value: 'ssh' }, { value: 'wmi' }];
  const selectProtocol = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: protocols,
    value: selectedProtocol,
    disabled: false,
    width: 38,
  };

  const protocolsNCM: any = [{ value: 'ssh' }, { value: 'telnet' }];
  const selectProtocolNCM = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: protocolsNCM,
    value: selectedProtocol,
    disabled: false,
    width: 38,
  };

  const types: any = [{ value: 'host' }, { value: 'ncm-device' }];
  const selectType = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: types,
    value: type,
    disabled: false,
    width: 38,
    isOptionDisabled: () => !props.newPage,
    onBlur: () => !props.newPage,
  };

  const platforms: any = [
    { value: 'a10' },
    { value: 'accedian' },
    { value: 'adtran_os' },
    { value: 'adva_fsp150f2' },
    { value: 'adva_fsp150f3' },
    { value: 'alcatel_aos' },
    { value: 'alcatel_sros' },
    { value: 'allied_telesis_awplus' },
    { value: 'apresia_aeos' },
    { value: 'arista_eos' },
    { value: 'arris_cer' },
    { value: 'aruba_aoscx' },
    { value: 'aruba_os' },
    { value: 'aruba_osswitch' },
    { value: 'aruba_procurve' },
    { value: 'audiocode_66' },
    { value: 'audiocode_72' },
    { value: 'audiocode_shell' },
    { value: 'autodetect' },
    { value: 'avaya_ers' },
    { value: 'avaya_vsp' },
    { value: 'broadcom_icos' },
    { value: 'brocade_fastiron' },
    { value: 'brocade_fos' },
    { value: 'brocade_netiron' },
    { value: 'brocade_nos' },
    { value: 'brocade_vdx' },
    { value: 'brocade_vyos' },
    { value: 'calix_b6' },
    { value: 'casa_cmts' },
    { value: 'cdot_cros' },
    { value: 'centec_os' },
    { value: 'checkpoint_gaia' },
    { value: 'ciena_saos' },
    { value: 'cisco_asa' },
    { value: 'cisco_ftd' },
    { value: 'cisco_ios' },
    { value: 'cisco_ios_serial' },
    { value: 'cisco_nxos' },
    { value: 'cisco_s200' },
    { value: 'cisco_s300' },
    { value: 'cisco_tp' },
    { value: 'cisco_viptela' },
    { value: 'cisco_wlc' },
    { value: 'cisco_xe' },
    { value: 'cisco_xr' },
    { value: 'cloudgenix_ion' },
    { value: 'coriant' },
    { value: 'dell_dnos9' },
    { value: 'dell_force10' },
    { value: 'dell_isilon' },
    { value: 'dell_os10' },
    { value: 'dell_os6' },
    { value: 'dell_os9' },
    { value: 'dell_powerconnect' },
    { value: 'dell_sonic' },
    { value: 'digi_transport' },
    { value: 'dlink_ds' },
    { value: 'eltex' },
    { value: 'eltex_esr' },
    { value: 'endace' },
    { value: 'enterasys' },
    { value: 'eos' },
    { value: 'ericsson_ipos' },
    { value: 'ericsson_mltn63' },
    { value: 'ericsson_mltn66' },
    { value: 'extreme' },
    { value: 'extreme_ers' },
    { value: 'extreme_exos' },
    { value: 'extreme_netiron' },
    { value: 'extreme_nos' },
    { value: 'extreme_slx' },
    { value: 'extreme_tierra' },
    { value: 'extreme_vdx' },
    { value: 'extreme_vsp' },
    { value: 'extreme_wing' },
    { value: 'f5_linux' },
    { value: 'f5_ltm' },
    { value: 'f5_tmsh' },
    { value: 'fiberstore_fsos' },
    { value: 'flexvnf' },
    { value: 'fortinet' },
    { value: 'generic' },
    { value: 'generic_termserver' },
    { value: 'hillstone_stoneos' },
    { value: 'hp_comware' },
    { value: 'hp_procurve' },
    { value: 'huawei' },
    { value: 'huawei_olt' },
    { value: 'huawei_smartax' },
    { value: 'huawei_vrp' },
    { value: 'huawei_vrpv8' },
    { value: 'ios' },
    { value: 'iosxr' },
    { value: 'ipinfusion_ocnos' },
    { value: 'juniper' },
    { value: 'juniper_junos' },
    { value: 'juniper_screenos' },
    { value: 'junos' },
    { value: 'keymile' },
    { value: 'keymile_nos' },
    { value: 'linux' },
    { value: 'maipu' },
    { value: 'mellanox' },
    { value: 'mellanox_mlnxos' },
    { value: 'mikrotik_routeros' },
    { value: 'mikrotik_switchos' },
    { value: 'mrv_lx' },
    { value: 'mrv_optiswitch' },
    { value: 'netapp_cdot' },
    { value: 'netgear_prosafe' },
    { value: 'netscaler' },
    { value: 'nokia_srl' },
    { value: 'nokia_sros' },
    { value: 'nxos' },
    { value: 'nxos_ssh' },
    { value: 'oneaccess_oneos' },
    { value: 'ovs_linux' },
    { value: 'paloalto_panos' },
    { value: 'pluribus' },
    { value: 'quanta_mesh' },
    { value: 'rad_etx' },
    { value: 'raisecom_roap' },
    { value: 'ruckus_fastiron' },
    { value: 'ruijie_os' },
    { value: 'sixwind_os' },
    { value: 'sophos_sfos' },
    { value: 'supermicro_smis' },
    { value: 'teldat_cit' },
    { value: 'terminal_server' },
    { value: 'tplink_jetstream' },
    { value: 'ubiquiti_edge' },
    { value: 'ubiquiti_edgerouter' },
    { value: 'ubiquiti_edgeswitch' },
    { value: 'ubiquiti_unifiswitch' },
    { value: 'vyatta_vyos' },
    { value: 'vyos' },
    { value: 'watchguard_fireware' },
    { value: 'yamaha' },
    { value: 'zte_zxros' },
    { value: 'zyxel_os' },
  ];
  const selectPlatform = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: platforms,
    value: platform,
    disabled: false,
    width: 38,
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
    value: selectedSensor,
    disabled: false,
    width: 38,
  };

  const getaliasName = (platform: string): string => {
    return platform + '_cfg_bkup';
  };

  const setFile = (e: any) => {
    const file = e.target.files[0];
    if (file.size > 1024 * 1024) {
      appEvents.emit(AppEvents.alertError, ['File size exceeds limit']);
      const input: any = document.getElementById('file');
      if (input) input.value = '';
      return;
      // alert max size 1MB
    }
    var reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onload = () => {
      let encoded = reader.result?.toString().replace(/^data:(.*,)?/, '');

      if (encoded) {
        if (encoded.length % 4 > 0) {
          encoded += '='.repeat(4 - (encoded.length % 4));
        }
      }
      if (encoded) {
        serverConfig.has_keyfile = true;
        serverConfig.file_name = file.name;
        setserverConfig(serverConfig);
        setFileData(encoded);
        if (editHostCred) {
          onToggleEditHostCred();
        }
      }
    };
    reader.onerror = (error: any) => {
      const input: any = document.getElementById('file');
      if (input) input.value = '';
      // alert error
      appEvents.emit(AppEvents.alertError, [error]);
      return;
    };
  };

  // const getPasswordROConfig = (): boolean => {
  //   if (props.newPage) {
  //     return false;
  //   } else if (serverConfig && has_KeyOnStart) {
  //     return false;
  //   } else if (serverConfig) {
  //     return true;
  //   } else {
  //     return false;
  //   }
  // };

  // const getPasswordConf = (): boolean => {
  //   if (props.newPage) {
  //     if (serverConfig.has_keyfile) {
  //       return false;
  //     }
  //     return true;
  //   } else {
  //     if (!serverConfig.has_keyfile && has_KeyOnStart) {
  //       return true;
  //     }
  //     return false;
  //   }
  // };

  const removefile = () => {
    const input: any = document.getElementById('file');
    if (input) input.value = '';
    serverConfig.has_keyfile = false;
    serverConfig.file_name = '';
    setserverConfig(serverConfig);
    setFileData('');
    onToggleEditHostCred();
  };

  const getInputComponent = () => {
    if (!props.newPage && has_KeyOnStart) {
      if (serverConfig.has_keyfile) {
        return (
          <div>
            {serverConfig.has_keyfile && (
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-12">{serverConfig.file_name}</span>
                <div onClick={() => removefile()} className="btn btn-danger width-2">
                  <i className="fa fa-remove" />
                </div>
              </div>
            )}
          </div>
        );
      } else {
        return <input id="file" type="file" onChange={e => setFile(e)} accept=".pem" />;
      }
    } else {
      return <input id="file" type="file" onChange={e => setFile(e)} accept=".pem" />;
    }
    // if (props.newPage) {
    //   return <input id="file" type="file" onChange={e => setFile(e)} accept=".pem,.ppk,.txt" />;
    // } else if (!props.newPage && (!has_KeyOnStart || !serverConfig.has_keyfile)) {
    //   return <input id="file" type="file" onChange={e => setFile(e)} accept=".pem,.ppk,.txt" />;
    // }
  };
  return (
    <div>
      <h2>Host Configuration</h2>
      <div
        className="fullscreen-container-host"
        style={{ display: serverConfig && !props.newPage && pwdPopup ? 'block' : 'none' }}
      >
        {serverConfig && !props.newPage && pwdPopup && <HostPwdPopup closePopUp={closePopUp} id={serverConfig.id} />}
      </div>
      <form
        id="edit-host"
        onSubmit={handleSubmit(data => onSubmit(data, selectedProtocol, selectedSensor, fileData, serverConfig))}
      >
        <div className="gf-form-group"></div>
        <div className="gf-form-group">
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Config Type</span>
            <span className="width-2"></span>
            <Select {...selectType} onChange={e => onTypeChange(e)} prefix={<Icon name="exchange-alt" />} />
          </div>
          {type === 'host' && (
            <>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Protocol</span>
                <span className="width-2"></span>
                <Select {...selectProtocol} onChange={e => onProtocolChange(e)} prefix={<Icon name="exchange-alt" />} />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Sensor Name</span>
                <span className="width-2"></span>
                <Select {...selectSensorName} onChange={e => onSensorChange(e)} prefix={<Icon name="robot" />} />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Hostname/IP</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="hostname"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.hostname : ''}
                  ref={register({ required: true })}
                  onChange={e => changeHostname(e)}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Description</span>
                <span className="width-2"></span>
                <TextArea
                  type="text"
                  name="description"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.description : ''}
                  ref={register({ required: false })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Alias Name</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="alias_name"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.alias_name : ''}
                  ref={register({ required: false })}
                  onChange={e => changeAliasName(e)}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Access Port</span>
                <span className="width-2"></span>
                <input
                  type="number"
                  name="accessport"
                  placeholder="(optional)"
                  className="gf-form-input width-18"
                  // defaultValue={serverConfig.accessport ? serverConfig.accessport : port}
                  defaultValue={port}
                  ref={register({ required: false })}
                  onChange={e => changeAccessport(e)}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Username</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="username"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.host_username : ''}
                  ref={register({ required: props.newPage })}
                />
              </div>
              <div>
                <div className="gf-form">
                  <span className="gf-form-label width-10">Credential</span>
                  <span className="width-2"></span>
                  <div className="gf-form gf-form-inline">
                    <span className="gf-form-label width-6">Password</span>
                    <span className="width-1"></span>
                    <input
                      type="password"
                      name="password"
                      className="gf-form-input width-14"
                      placeholder={props.newPage || has_KeyOnStart ? '' : '*********'}
                      ref={register({ required: editHostCred })}
                      readOnly={!editHostCred}
                    />
                    {!editHostCred && (
                      <Icon
                        name="pen"
                        size="xl"
                        onClick={onToggleEditHostCred}
                        style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                      />
                    )}
                  </div>
                </div>
                <div className="gf-form">
                  <span className="width-20"></span>
                  (or)
                </div>
                <div className="gf-form">
                  <span className="width-12"></span>
                  <span className="gf-form-label width-6">Choose file</span>
                  <span className="width-1"></span>
                  {getInputComponent()}
                </div>
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Domain</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="domain"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.host_domain : ''}
                  ref={register()}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Polling Interval(minutes)</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="polling_interval_string"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig.polling_interval_string ? serverConfig.polling_interval_string : '5'}
                  ref={register()}
                />
              </div>
            </>
          )}
          {type === 'ncm-device' && (
            <>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Protocol</span>
                <span className="width-2"></span>
                <Select
                  {...selectProtocolNCM}
                  onChange={e => onProtocolChange(e)}
                  prefix={<Icon name="exchange-alt" />}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Hostname/IP</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="hostname"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.hostname : ''}
                  ref={register({ required: true })}
                  onChange={e => changeHostname(e)}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Description</span>
                <span className="width-2"></span>
                <TextArea
                  type="text"
                  name="description"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.description : ''}
                  ref={register({ required: false })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Access Port</span>
                <span className="width-2"></span>
                <input
                  type="number"
                  name="accessport"
                  placeholder="(optional)"
                  className="gf-form-input width-18"
                  // defaultValue={serverConfig.accessport ? serverConfig.accessport : port}
                  defaultValue={port}
                  ref={register({ required: false })}
                  onChange={e => changeAccessport(e)}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Username</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="username"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.host_username : ''}
                  ref={register({ required: true })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Credential</span>
                <span className="width-2"></span>
                <input
                  type="password"
                  name="password"
                  className="gf-form-input width-18"
                  placeholder={props.newPage ? '' : '*********'}
                  // defaultValue={props.newPage ? '' : '*********'}
                  ref={register({ required: editNcmCred })}
                  readOnly={!editNcmCred}
                />
                {!editNcmCred && (
                  <Icon
                    name="pen"
                    size="xl"
                    onClick={onToggleEditNcmCred}
                    style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
                  />
                )}
                <span className="width-1"></span>
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Secret Password</span>
                <span className="width-2"></span>
                <input
                  type="password"
                  name="ncm_secret_password"
                  className="gf-form-input width-18"
                  defaultValue={serverConfig ? serverConfig.ncm_secret_password : ''}
                  ref={register({ required: false })}
                  readOnly={!editNcmCred}
                />
                <span className="width-1"></span>
                {/* <Field>
                  <Checkbox
                    name="status"
                    value={credUseOld}
                    onChange={onToggleCred}
                    label={credUseOld ? 'Use previous secret if exist' : ''}
                    ref={register({ required: false })}
                  />
                </Field> */}
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Platform</span>
                <span className="width-2"></span>
                <Select {...selectPlatform} onChange={e => onPlatformChange(e)} prefix={<Icon name="exchange-alt" />} />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-10">Device Profile</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="alias_name"
                  className="gf-form-input width-18"
                  // defaultValue={getaliasName(platform)}
                  value={aliasName}
                  ref={register({ required: false })}
                  onChange={changeAliasNameGroup}
                />
              </div>
            </>
          )}
        </div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div>
              <button onClick={() => reset} type="submit" className="btn btn-primary mr-1 width-7">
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
