import React, { FC, useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { Select, Icon, LinkButton, CollapsableSection } from '@grafana/ui';
import { UrlConfig } from 'app/features/server-configs/serverConfigTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { Checkbox, Field, TextArea } from '@grafana/ui';
import { ListSpan } from 'app/features/server-configs/components/ListSpan';

interface Props {
  urlConfig: UrlConfig;
  newPage: boolean;
  onSubmit: any;
  sensorList: string[];
}

export const UrlConfigForm: FC<Props> = props => {
  const { register, handleSubmit, reset } = useForm<UrlConfig>();
  const { onSubmit, urlConfig, sensorList } = props;
  const [sensorName, setSensorName] = useState(props.urlConfig.sensorName);
  const [url, setUrl] = useState(props.urlConfig.url);
  const [profile, setprofile] = useState(props.urlConfig.profile);
  const [httpMethod, sethttpMethod] = useState(props.urlConfig.http_method);
  const [isTlsVerified, setTlsAuth] = useState(props.urlConfig.isTlsVerified);
  const [frequency, setFrequency] = useState(props.urlConfig.frequency_string);
  const [webWhitelistStatus, setWebWhitelistStatus] = useState(props.urlConfig.webWhitelistStatus);
  const [hasChanges, sethasChanges] = useState(false);
  const [passwordPlaceholder, setpasswordPlaceholder] = useState('*******');

  let sensornames: any = [];

  useEffect(() => {
    if (!props.newPage) {
      if (sensorName === undefined) setSensorName(urlConfig.sensorName);
      if (url === undefined) setUrl(urlConfig.url);
      if (profile === undefined) setprofile(urlConfig.profile);
      if (isTlsVerified === undefined) setTlsAuth(props.urlConfig.isTlsVerified);
      if (frequency === undefined) setFrequency(props.urlConfig.frequency_string);
      if (webWhitelistStatus === undefined) setWebWhitelistStatus(props.urlConfig.webWhitelistStatus);
      if (httpMethod === undefined) sethttpMethod(props.urlConfig.http_method);
    }
    if (props.newPage) {
      if (profile === undefined) setprofile('web');
    }
  });

  const onSensorChange = (name: any) => {
    if (name.value) {
      name = name.value;
    }
    urlConfig.sensorName = name;
    setSensorName(urlConfig.sensorName);
  };

  const onProfileChange = (name: any) => {
    let res = profiles.some((el: { value: string }) => el.value === name.value);
    if (name.value !== '' && res === true) {
      name = name.value;
    } else if (name.value !== '' && res === false) {
      name = name.value;
      let obj = { value: name.value };
      profiles.push(obj);
    }
    urlConfig.profile = name;
    setprofile(urlConfig.profile);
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

  const profiles: any = [
    { value: 'web' },
    { value: 'elastic' },
    { value: 'proxysql' },
    { value: 'mysql' },
    { value: 'mongodb' },
    { value: 'vcenter' },
    { value: 'threaddump' },
    { value: 'script' },
    { value: 'hdbsql' },
    { value: 'esxi' },
    { value: 'esxtop' },
    { value: 'gcp' },
    { value: 'aws' },
    { value: 'mssql' },
    { value: 'ruckus' },
    { value: 'k8' },
    { value: 'ilo' },
    { value: 'cisco-sdwan' },
    { value: 'versa-sdwan' },
    { value: 'nginx' },
    { value: 'fortinet' },
    { value: 'haproxy' },
    { value: 'apache' },
    { value: 'ftp' },
    { value: 'ping' },
    { value: 'traceroute' },
    { value: 'juniper_mist' },
    { value: 'proxmox' },
    { value: 'iis' },
    { value: 'oracle' },
    { value: 'msteams-call-record' },
    { value: 'versa-sdwan-analytics' },
  ];

  let profileExists = profiles.some((el: { value: string }) => el.value === props.urlConfig.profile);
  if (profileExists === false) {
    let obj = { value: props.urlConfig.profile };
    profiles.push(obj);
  }

  const selectProfile = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: profiles,
    value: profile,
    disabled: false,
    width: 38,
    allowCustomValue: true,
  };

  const httpMethods: any = [{ value: 'GET' }, { value: 'POST' }, { value: 'PUT' }, { value: 'DELETE' }];

  const selectHttpMethod = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: httpMethods,
    value: httpMethod,
    disabled: false,
    width: 14,
  };

  const onHttpMethodChange = (name: any) => {
    if (name.value) {
      name = name.value;
    }
    urlConfig.http_method = name;
    sethttpMethod(urlConfig.http_method);
  };

  const profile_hints = new Map<string, string>([
    ['web', 'http(s)://www.website.com:port/uri'],
    ['elastic', 'http(s)://elastic_host:elastic_port(9200)'],
    ['proxysql', 'serverIp:adminPort(6032)'],
    ['mysql', 'serverIp:mysql_port(3306)'],
    ['mongodb', ''],
    ['vcenter', 'http(s)://vcenter_host:vcenter_port'],
    ['threaddump', 'jar_file_name@TestThread'],
    ['script', 'parameter_to_be_passed_to_the_script'],
    ['hdbsql', 'serverIp:hdbsql_port'],
    ['esxi', 'ESXiHost_IP:ssh_port(22)'],
    ['esxtop', 'ESXiHost_IP:ssh_port(22)'],
    ['gcp', 'url:cloud.google.com, username: service_account, password: service_account json text'],
    ['aws', 'aws'],
    ['mssql', 'serverIp:mssql_port(1433)'],
    ['ruckus', 'http(s)://ruckus_controller:port'],
    ['k8', 'serverIp'],
    ['ilo', 'http(s)://ilo_host:port'],
    ['cisco-sdwan', 'cisco-sdwan'],
    ['versa-sdwan', 'versa-sdwan'],
    ['nginx', 'nginx'],
    ['fortinet', 'fortinet'],
    ['haproxy', 'serverIp:unix_domain_socket_path'],
    ['apache', 'apache'],
    ['ftp', 'ftp'],
    ['ping', 'destination_host'],
    ['traceroute', 'destination_host'],
    ['juniper_mist', 'https://api.ac2.mist.com/api/v1/'],
    ['proxmox', 'proxmox'],
    ['iis', 'http(s)://iis_host:iis_admin_port(55539)'],
    ['oracle', 'oracle_server_ip:server_port'],
    ['msteams-call-record', 'msteams-call-record'],
    ['versa-sdwan-analytics', 'versa-sdwan-analytics'],
  ]);

  const password_hints = new Map<string, string>([
    ['web', 'web-password'],
    ['elastic', 'elastic-password'],
    ['proxysql', '<na>'],
    ['mysql', 'mysql-password'],
    ['mongodb', 'mongodb-password'],
    ['vcenter', 'vcenter-password'],
    ['threaddump', 'threaddump-password'],
    ['script', 'script-password'],
    ['hdbsql', 'hdbsql-password'],
    ['esxi', 'esxi-password'],
    ['esxtop', 'esxtop-password'],
    ['gcp', 'gcp-password'],
    ['aws', 'aws-password'],
    ['mssql', 'mssql-password'],
    ['ruckus', 'ruckus-password'],
    ['k8', '<na>'],
    ['ilo', 'ilo-password'],
    ['cisco-sdwan', 'cisco-sdwan-password'],
    ['versa-sdwan', 'versa-sdwan-password'],
    ['nginx', 'nginx-password'],
    ['fortinet', 'fortinet-password'],
    ['haproxy', 'haproxy-password'],
    ['apache', 'apache-password'],
    ['ftp', 'ftp-password'],
    ['ping', 'ping-password'],
    ['traceroute', 'ignore'],
    ['juniper_mist', 'Authentication Token'],
    ['proxmox', 'proxmox-password'],
    ['iis', 'iis-password'],
    ['oracle', 'oracle-password'],
    ['msteams-call-record', 'msteams-call-record-password'],
    ['versa-sdwan-analytics', 'versa-sdwan-analytics-password'],
  ]);

  const username_hints = new Map<string, string>([
    ['web', 'web-username'],
    ['elastic', 'elastic-username'],
    ['proxysql', '<na>'],
    ['mysql', 'mysql-username'],
    ['mongodb', 'mongodb-username'],
    ['vcenter', 'vcenter-username'],
    ['threaddump', 'threaddump-username'],
    ['script', 'script-username'],
    ['hdbsql', 'hdbsql-username'],
    ['esxi', 'esxi-username'],
    ['esxtop', 'esxtop-username'],
    ['gcp', 'gcp-username'],
    ['aws', 'aws-username'],
    ['mssql', 'mssql-username'],
    ['ruckus', 'ruckus-username'],
    ['k8', '<na>'],
    ['ilo', 'ilo-username'],
    ['cisco-sdwan', 'cisco-sdwan-username'],
    ['versa-sdwan', 'versa-sdwan-username'],
    ['nginx', 'nginx-username'],
    ['fortinet', 'fortinet-username'],
    ['haproxy', 'haproxy-username'],
    ['apache', 'apache-username'],
    ['ftp', 'ftp-username'],
    ['ping', 'ping-username'],
    ['traceroute', 'ignore'],
    ['juniper_mist', 'Org Id'],
    ['proxmox', 'proxmox-username'],
    ['iis', '<username>:<access-key>'],
    ['oracle', 'oracle-username'],
    ['msteams-call-record', 'msteams-call-record-username'],
    ['versa-sdwan-analytics', 'versa-sdwan-analytics-username'],
  ]);

  const onToggleTlsAuth = () => {
    setTlsAuth(!isTlsVerified);
  };

  const onfrequencyChange = (frequency_string: any) => {
    urlConfig.frequency_string = frequency_string;
    setFrequency(urlConfig.frequency_string);
  };

  const validatePollingInterval = (pollingIntv: string): boolean => {
    if (pollingIntv.trim().endsWith('s')) {
      const prefix = pollingIntv.trim().slice(0, -1);
      return /^\d+$/.test(prefix);
    }
    // if (parseInt(pollingIntv, 10) > 60) {
    //   appEvents.emit(AppEvents.alertError, ['polling interval should not exceed 60 minutes']);
    // }
    return /^\d+$/.test(pollingIntv);
  };

  const validateAndSubmit = (newUrlConfig: any, id: string, sensorName: string) => {
    if (sensorName === '' || sensorName === undefined) {
      appEvents.emit(AppEvents.alertError, ['Please select Sensor Name']);
      return;
    }
    if (profile === '' || profile === undefined) {
      appEvents.emit(AppEvents.alertError, ['Please select profile']);
      return;
    }
    if (newUrlConfig.urlvalue === undefined) {
      newUrlConfig.urlvalue = url;
    }
    if (!validatePollingInterval(newUrlConfig.frequency_string)) {
      appEvents.emit(AppEvents.alertError, ['Invalid Polling Interval']);
      return;
    }

    newUrlConfig.id = id;
    newUrlConfig.sensorName = sensorName;
    newUrlConfig.profile = profile;
    newUrlConfig.webWhitelistStatus = webWhitelistStatus;
    newUrlConfig.http_method = httpMethod;
    newUrlConfig.url = newUrlConfig.urlvalue;
    if (newUrlConfig.password === '*******') {
      newUrlConfig.password = '';
    }
    newUrlConfig.connection_timeout = Number(newUrlConfig.connection_timeout);
    if (Number.isNaN(newUrlConfig.connection_timeout)) {
      appEvents.emit(AppEvents.alertError, ['Invalid Connection Timeout']);
      return;
    }
    if (hasChanges) {
      appEvents.emit(AppEvents.alertWarning, ['Please add changes before saving']);
      return;
    }
    onSubmit(newUrlConfig);
  };

  const getInterval = () => {
    if (frequency === undefined) {
      if (urlConfig.frequency_string === undefined) {
        return '5';
      }
      return urlConfig.frequency_string;
    }
    return frequency;
  };

  const getStatusList = (webWhitelistStatus: string): string[] => {
    if (webWhitelistStatus) {
      return webWhitelistStatus.split(',');
    }
    return [];
  };

  const addStatus = (value: string) => {
    var statusList = getStatusList(webWhitelistStatus);
    if (value.includes(',')) {
      let statusArr = value.split(',');
      statusArr.forEach((status: any) => {
        status = status.trim();
        statusList.push(status);
      });
    } else {
      statusList.push(value);
    }
    setWebWhitelistStatus(statusList.join(','));
  };

  const editItem = (index: number, value: any) => {
    var statusList = getStatusList(webWhitelistStatus);
    statusList[index] = value;
    setWebWhitelistStatus(statusList.join(','));
  };

  const deleteItem = (index: number) => {
    var statusList = getStatusList(webWhitelistStatus);
    statusList.splice(index, 1);
    setWebWhitelistStatus(statusList.join(','));
  };

  const getConnectionTimeout = () => {
    if (urlConfig.connection_timeout) {
      return urlConfig.connection_timeout.toString();
    }
    return;
  };

  const getUrlInput = () => {
    // console.log('getUrlInput', urlConfig.url);
    if (profile === 'web') {
      return (
        <div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">URL</span>
            <span className="width-2"></span>
            <div>
              <Select {...selectHttpMethod} onChange={e => onHttpMethodChange(e)} prefix={<Icon name="robot" />} />
            </div>
            <div>
              <input
                type="text"
                name="urlvalue"
                className="gf-form-input width-18"
                defaultValue={urlConfig ? urlConfig.url : ''}
                ref={register({ required: true })}
                onChange={e => setUrl(e.target.value)}
                placeholder={profile_hints.get(profile)}
              />
            </div>
          </div>
          {/* {(httpMethod === 'POST' || httpMethod === 'PUT') && ( */}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Request Payload</span>
            <span className="width-2"></span>
            <TextArea
              type="text"
              name="request_body"
              className="gf-form-input width-25"
              defaultValue={urlConfig ? urlConfig.request_body : ''}
              ref={register({ required: false })}
            />
          </div>
          {/* )} */}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Content-Type</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="content_type"
              className="gf-form-input width-18"
              defaultValue={urlConfig ? urlConfig.content_type : ''}
              ref={register({ required: false })}
            />
          </div>
        </div>
      );
    } else {
      return (
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-12">URL</span>
          <span className="width-2"></span>
          <input
            type="text"
            name="urlvalue"
            className="gf-form-input width-18"
            defaultValue={urlConfig ? urlConfig.url : ''}
            ref={register({ required: true })}
            placeholder={profile_hints.get(profile)}
            onChange={e => setUrl(e.target.value)}
          />
        </div>
      );
    }
  };

  return (
    <div>
      <h2>Misc Configuration</h2>
      <br></br>
      <form id="edit-discovery" onSubmit={handleSubmit(data => validateAndSubmit(data, urlConfig.id, sensorName))}>
        <div className="gf-form-group" style={{ marginLeft: '10%' }}>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Sensor Name</span>
            <span className="width-2"></span>
            <Select {...selectSensorName} onChange={e => onSensorChange(e)} prefix={<Icon name="robot" />} />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Profile</span>
            <span className="width-2"></span>
            <Select {...selectProfile} onChange={e => onProfileChange(e)} prefix={<Icon name="robot" />} />
          </div>
          {getUrlInput()}
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Service Name</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="service_name"
              className="gf-form-input width-18"
              defaultValue={urlConfig ? urlConfig.service_name : ''}
              ref={register({ required: true })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">TLS Verification</span>
            <span className="width-2"></span>
            <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
              <Field>
                <Checkbox
                  name="isTlsVerified"
                  value={isTlsVerified === true}
                  onChange={onToggleTlsAuth}
                  label={isTlsVerified ? ' Enabled' : ' Disabled'}
                  ref={register({ required: false })}
                />
              </Field>
            </div>
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Connection Timeout(seconds)</span>
            <span className="width-2"></span>
            <input
              type="number"
              name="connection_timeout"
              className="gf-form-input width-18"
              defaultValue={urlConfig ? getConnectionTimeout() : '0'}
              ref={register({ required: false })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Interval(minutes)</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="frequency_string"
              className="gf-form-input width-18"
              value={getInterval()}
              onChange={e => onfrequencyChange(e.target.value)}
              ref={register({ required: false })}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Username</span>
            <span className="width-2"></span>
            <input
              type="text"
              name="username"
              className="gf-form-input width-18"
              defaultValue={urlConfig.username ? urlConfig.username : ''}
              ref={register({ required: false })}
              placeholder={username_hints.get(profile)}
            />
          </div>
          <div className="gf-form gf-form-inline">
            <span className="gf-form-label width-12">Password</span>
            <span className="width-2"></span>
            <input
              type="password"
              name="password"
              className="gf-form-input width-18"
              defaultValue={urlConfig.username ? passwordPlaceholder : ''}
              ref={register({ required: false })}
              placeholder={password_hints.get(profile)}
              onClick={() => setpasswordPlaceholder('')}
            />
          </div>
          <div>
            {profile === 'web' && (
              <div>
                <br></br>
                <CollapsableSection label={`Advanced Options`} isOpen={false}>
                  <ListSpan
                    fieldName="Mask Response Codes"
                    fieldNamewidth={11}
                    sethasChanges={sethasChanges}
                    Items={getStatusList(webWhitelistStatus)}
                    addItem={addStatus}
                    editItem={editItem}
                    deleteItem={deleteItem}
                  />
                </CollapsableSection>
              </div>
            )}
          </div>
        </div>
        <div className="gf-form" style={{ marginLeft: '10%', width: '50%', display: 'block' }}>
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
