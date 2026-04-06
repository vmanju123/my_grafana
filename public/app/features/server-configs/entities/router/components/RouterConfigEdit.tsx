import React, { FC, useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { RouterConfig } from '../../../serverConfigTypes';
import { Select, Icon, LinkButton, TextArea } from '@grafana/ui';
import { RouterPopup } from './RouterPopup';
import '../../../style/host_popup.css';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

interface Props {
  routerConfig: RouterConfig;
  newPage: boolean;
  onSubmit: any;
  update: any;
  sensorList: string[];
}

export const RouterConfigEdit: FC<Props> = props => {
  const [selectedVersion, setselectedVersion] = useState(props.routerConfig.version);
  const [selectedProfile, setselectedProfile] = useState(props.routerConfig.profile);
  const [authProtocol, setAuthProtocol] = useState(props.routerConfig.authentication_protocol);
  const [encProtocol, setEncProtocol] = useState(props.routerConfig.encryption_protocol);
  const [sensorName, setSensorName] = useState(props.routerConfig.sensor_name);
  // const [routerConfig, setRouterConfig] = useState(props.routerConfig);
  const { register, handleSubmit, reset } = useForm<RouterConfig>();
  const { onSubmit, routerConfig, update, sensorList, newPage } = props;
  const [pwdPopup, setPwdPopup] = useState(false);
  const [popupmode, setPopupmode] = useState('');
  let sensornames: any = [];

  useEffect(() => {
    if (!encProtocol) setEncProtocol(props.routerConfig.encryption_protocol);
    if (!authProtocol) setAuthProtocol(props.routerConfig.authentication_protocol);
    if (sensorName === undefined) setSensorName(props.routerConfig.sensor_name);
    if (newPage && selectedVersion === undefined) setselectedVersion('v1');
    if (newPage && selectedProfile === undefined) setselectedProfile('default');
    if (selectedVersion === 'v3') {
      if (!encProtocol) setEncProtocol('None');
      if (!authProtocol) setAuthProtocol('None');
    }
  });

  const snmpVersions: any = [{ value: 'v1' }, { value: 'v2c' }, { value: 'v3' }];
  // const snmpVersions: any = [{ value: 'v1' }, { value: 'v2c' }];
  const selectVersion = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: snmpVersions,
    // value: { value: routerConfig.version },
    value: selectedVersion,
    disabled: false,
    width: 38,
  };
  const editPwd = (mode: string) => {
    if (pwdPopup) setPwdPopup(false);
    setPopupmode(mode);
    setPwdPopup(true);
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
    value: authProtocol ? authProtocol : authProtocols[0],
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
    value: encProtocol ? encProtocol : encProtocols[0],
    disabled: false,
    width: 38,
  };

  const onVersionChange = (version: any) => {
    if (version.value !== '') {
      version = version.value;
    }
    setselectedVersion(version);
    // setRouterConfig(routerConfig);
  };

  const onProfileChange = (profile: any) => {
    let res = profileOptions.some((el: { value: string }) => el.value === profile.value);
    if (profile.value !== '' && res === true) {
      profile = profile.value;
    } else if (profile.value !== '' && res === false) {
      profile = profile.value;
      let obj = { value: profile.value };
      profileOptions.push(obj);
    }
    setselectedProfile(profile);
    // setRouterConfig(routerConfig);
  };

  const onAuthProtocolChange = (protocol: any) => {
    if (!(protocol.value === '' || protocol.value === undefined)) {
      protocol = protocol.value;
    }
    if (protocol === 'None') {
      setEncProtocol(protocol);
    }
    setAuthProtocol(protocol);
    // setRouterConfig(routerConfig);
  };

  const onEncProtocolChange = (protocol: any) => {
    if (!(protocol.value === '' || protocol.value === undefined)) {
      protocol = protocol.value;
    }
    setEncProtocol(protocol);
    // setRouterConfig(routerConfig);
  };

  const OnSensorChange = (name: any) => {
    if (name.value === '') {
      routerConfig.sensor_name = name;
    } else {
      routerConfig.sensor_name = name.value;
    }
    setSensorName(routerConfig.sensor_name);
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

  const profileOptions: any = [
    { value: 'default' },
    { value: 'server' },
    { value: 'ruckus' },
    { value: 'aruba' },
    { value: 'hpe' },
    { value: 'hpe-nas' },
    { value: 'cisco' },
    { value: 'fortinet' },
    { value: 'versa-sdwan' },
    { value: 'netmap' },
    { value: 'vmware' },
    { value: 'cisco-sdwan' },
    { value: 'checkpoint' },
    { value: 'paloalto' },
    { value: 'netscalar' },
    { value: 'meraki' },
    { value: 'ipsla' },
    { value: 'nutanix' },
    { value: 'netapp' },
    { value: 'dell' },
    { value: 'ups' },
    { value: 'ipsec' },
    { value: 'Profile-1' },
    { value: 'Profile-2' },
    { value: 'Profile-3' },
  ];

  let profileExists = profileOptions.some((el: { value: string }) => el.value === props.routerConfig.profile);
  if (profileExists === false) {
    let obj = { value: props.routerConfig.profile };
    profileOptions.push(obj);
  }

  const selectProfile = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: profileOptions,
    value: selectedProfile,
    disabled: false,
    width: 38,
    allowCustomValue: true,
  };

  const validateAndSubmit = (
    routerConfig: RouterConfig,
    selectedVersion: string,
    sensorName: string,
    selectedProfile: string
  ) => {
    if (sensorName === '' || sensorName === undefined) {
      appEvents.emit(AppEvents.alertError, ['Please select sensor name']);
      return;
    }
    if (props.routerConfig.authentication_protocol === 'None' && authProtocol !== 'None') {
      if (routerConfig.authentication_password === '' || routerConfig.authentication_password === undefined) {
        appEvents.emit(AppEvents.alertError, ['Please enter authentication password']);
        return;
      }
    }
    if (props.routerConfig.encryption_protocol === 'None' && encProtocol !== 'None') {
      if (routerConfig.encryption_password === '' || routerConfig.encryption_password === undefined) {
        appEvents.emit(AppEvents.alertError, ['Please enter encryption password']);
        return;
      }
    }
    if (newPage) {
      if (authProtocol !== 'None' && routerConfig.authentication_password === '') {
        appEvents.emit(AppEvents.alertError, ['Please enter authentication password']);
        return;
      }
      if (encProtocol !== 'None' && routerConfig.encryption_password === '') {
        appEvents.emit(AppEvents.alertError, ['Please enter encryption password']);
        return;
      }
    }
    onSubmit(routerConfig, selectedVersion, authProtocol, encProtocol, sensorName, selectedProfile);
  };

  const getSensorName = () => {
    return (
      <div className="gf-form gf-form-inline">
        <span className="gf-form-label width-10">Sensor Name</span>
        <span className="width-2"></span>
        <Select {...selectSensorName} onChange={e => OnSensorChange(e)} prefix={<Icon name="exchange-alt" />} />
      </div>
    );
  };

  const getTrapPortVal = () => {
    if (!newPage) {
      if (routerConfig.trap_port) {
        return String(routerConfig.trap_port);
      } else {
        return '';
      }
    } else {
      return '162';
    }
  };

  const getTrapPort = () => {
    return (
      <div className="gf-form gf-form-inline">
        <span className="gf-form-label width-10">Trap Port</span>
        <span className="width-2"></span>
        <input
          type="text"
          name="trapport"
          className="gf-form-input width-18"
          defaultValue={getTrapPortVal()}
          // value={routerConfig.trapPort}
          ref={register({ required: false })}
        />
      </div>
    );
  };

  const getVersionOneTwoFields = () => {
    return (
      <div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Community(read)</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="community"
            className="gf-form-input width-18"
            defaultValue={routerConfig.community ? routerConfig.community : 'public'}
            ref={register({ required: true })}
          />
        </div>
        {getTrapPort()}
      </div>
    );
  };

  const getAuthPassRO = (): boolean => {
    if (authProtocol === 'None') {
      return true;
    }
    if (newPage) {
      if (props.routerConfig.authentication_protocol === 'None') {
        return true;
      }
    } else {
      if (props.routerConfig.authentication_protocol !== 'None') {
        if (routerConfig.version !== 'v3' && selectedVersion === 'v3') {
          return false;
        }
        return true;
      }
    }
    return false;
  };

  const getEncPassRO = (): boolean => {
    if (encProtocol === 'None') {
      return true;
    }
    if (newPage) {
      if (props.routerConfig.encryption_protocol === 'None') {
        return true;
      }
    } else {
      if (props.routerConfig.encryption_protocol !== 'None') {
        if (routerConfig.version !== 'v3' && selectedVersion === 'v3') {
          return false;
        }
        return true;
      }
    }
    return false;
  };

  const getAuthPassEditIcon = (): boolean => {
    if (authProtocol === 'None' || props.routerConfig.authentication_protocol === 'None') {
      return false;
    }
    if (routerConfig.version !== 'v3' && selectedVersion === 'v3') {
      return false;
    }
    return true;
  };

  const getEncPassEditIcon = (): boolean => {
    if (encProtocol === 'None' || props.routerConfig.encryption_protocol === 'None') {
      return false;
    }
    if (routerConfig.version !== 'v3' && selectedVersion === 'v3') {
      return false;
    }
    return true;
  };

  const getVersionThreeFields = () => {
    return (
      <div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">User Name</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="user_name"
            className="gf-form-input width-18"
            defaultValue={routerConfig ? routerConfig.user_name : ''}
            ref={register({ required: true })}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Context</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="context"
            className="gf-form-input width-18"
            defaultValue={routerConfig ? routerConfig.context : ''}
            // value={routerConfig.trapPort}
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
            name="authentication_password"
            className="gf-form-input width-18"
            ref={register({ required: newPage && routerConfig == null })}
            placeholder={getAuthPassEditIcon() ? '*********' : ''}
            readOnly={getAuthPassRO()}
          />
          {getAuthPassEditIcon() && (
            <Icon
              name="pen"
              size="xl"
              onClick={() => editPwd('auth')}
              style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
            />
          )}
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Encryption Protocol</span>
          <span className="width-2"></span>
          <Select
            {...selectEncProtocols}
            // isOptionDisabled={() => true}
            disabled={authProtocol === 'None'}
            onChange={e => onEncProtocolChange(e)}
            prefix={<Icon name="exchange-alt" />}
          />
        </div>
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-10">Encryption Password</span>
          <span className="width-2"></span>
          <input
            type="password"
            name="encryption_password"
            className="gf-form-input width-18"
            ref={register({ required: newPage && routerConfig == null })}
            placeholder={getEncPassEditIcon() ? '*********' : ''}
            readOnly={getEncPassRO()}
          />
          {getEncPassEditIcon() && (
            <Icon
              name="pen"
              size="xl"
              onClick={() => editPwd('enc')}
              style={{ marginBottom: 0, marginTop: '5px', marginLeft: '4px' }}
            />
          )}
        </div>
        {getTrapPort()}
      </div>
    );
  };

  const closePopUp = (protocol: string) => {
    update();
    if (protocol) {
      if (popupmode === 'auth') {
        onAuthProtocolChange(protocol);
      } else {
        onEncProtocolChange(protocol);
      }
    }
    setPwdPopup(false);
  };

  return (
    <div>
      <h2>Switch/Router/Device Configuration</h2>
      <br></br>
      <div
        className="fullscreen-container-host"
        style={{ display: routerConfig && !newPage && pwdPopup ? 'block' : 'none' }}
      >
        {routerConfig && !newPage && pwdPopup && (
          <RouterPopup
            closePopUp={closePopUp}
            id={routerConfig.id}
            popupmode={popupmode}
            protocol={popupmode === 'auth' ? authProtocol : encProtocol}
          />
        )}
      </div>
      <form
        id="edit-router"
        onSubmit={handleSubmit(data => validateAndSubmit(data, selectedVersion, sensorName, selectedProfile))}
      >
        <div className="gf-form-group">
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">SNMP Version</span>
            <span className="width-2"></span>
            <Select
              className="version"
              {...selectVersion}
              onChange={e => onVersionChange(e)}
              prefix={<Icon name="exchange-alt" />}
            />
          </div>
          {getSensorName()}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Device IP</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="hostname"
              className="gf-form-input width-18"
              defaultValue={routerConfig ? routerConfig.hostname : ''}
              ref={register({ required: true })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Alias Name</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="alias_name"
              className="gf-form-input width-18"
              defaultValue={routerConfig ? routerConfig.alias_name : ''}
              ref={register({ required: false })}
              // onChange={e => changeAliasName(e)}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Description</span>
            <span className="width-2"></span>
            <TextArea
              type="text"
              name="description"
              className="gf-form-input width-18"
              defaultValue={routerConfig.description ? routerConfig.description : ''}
              ref={register()}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Access Port</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="accessport"
              className="gf-form-input width-18"
              defaultValue={routerConfig.accessport && !newPage ? routerConfig.accessport : '161'}
              ref={register({ required: false })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Polling Interval(minutes)</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="polling_interval_string"
              className="gf-form-input width-18"
              defaultValue={routerConfig.polling_interval_string ? routerConfig.polling_interval_string : '5'}
              ref={register()}
            />
          </div>
          {(selectedVersion === 'v1' || selectedVersion === 'v2c') && getVersionOneTwoFields()}
          {/* {selectedVersion === 'v2c' && getVersionOneTwoFields()} */}
          {selectedVersion === 'v3' && getVersionThreeFields()}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-10">Profile</span>
            <span className="width-2"></span>
            <Select
              className="version"
              {...selectProfile}
              onChange={e => onProfileChange(e)}
              prefix={<Icon name="exchange-alt" />}
            />
          </div>
        </div>
        <div className="gf-form">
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
