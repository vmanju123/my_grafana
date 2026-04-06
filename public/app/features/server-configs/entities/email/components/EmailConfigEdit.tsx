import React, { FC, useState, useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { SmtpConfig } from 'app/features/server-configs/serverConfigTypes';
// import { GmailAPIConfig } from './GmailAPIConfig';
import { Checkbox, Field } from '@grafana/ui';
import { Select, Icon, CollapsableSection } from '@grafana/ui';
import { getBackendSrv } from '@grafana/runtime';
import { AppEvents } from '@grafana/data';
import { appEvents } from 'app/core/core';

interface Props {
  smtp: SmtpConfig;
  isNew: boolean;
  isGMail: boolean;
  c_gmailAPI: boolean;
  onSubmitConfig: any;
  setGmail: any;
  // removeSmtpId: () => void;
}

export const EmailConfig: FC<Props> = props => {
  const { register, handleSubmit, reset } = useForm<SmtpConfig>();
  const { smtp: smtplcl, isGMail } = props;
  const [smtp, setSmtp] = useState(smtplcl);
  const [status, setStatus] = useState(smtp.status);
  // const [gmailAPI, setGmailAPI] = useState(isGMail);
  const [provider, setProvider] = useState({ value: '' });
  const [isLoading, setLoading] = useState(false);
  const [certFile, setCertfile] = useState('');
  const [keyFile, setKeyfile] = useState('');
  const [skipVerify, setSkipVerify] = useState(smtp.skip_verify);
  const [tlsPolicy, setTlsPolicy] = useState(smtp.start_tls_policy);

  useEffect(() => {
    setSmtp(props.smtp);
  }, [props.smtp]);

  useEffect(() => {
    if (!props.isNew) {
      if (isGMail) {
        setStatus(true);
        if (provider.value !== 'Gmail') {
          setProvider({ value: 'Gmail' });
        }
      } else {
        if (smtp === null) {
          setSmtp(props.smtp);
        }
        if (certFile === '') setCertfile(props.smtp.cert_file);
        if (keyFile === '') setKeyfile(props.smtp.key_file);
        setSkipVerify(smtp.skip_verify);
        setStatus(smtp.status);
        setTlsPolicy(smtp.start_tls_policy);
        if (getProvider(smtp.hostname) !== provider.value) {
          setProvider({ value: getProvider(smtp.hostname) });
        }
      }
    }
  });

  const getProvider = (host: string) => {
    if (host === 'smtp.gmail.com:587') {
      return 'Gmail';
    } else if (host === 'smtp-mail.outlook.com:587') {
      return 'Outlook';
    } else if (host === 'smtp.mail.yahoo.com:587') {
      return 'Yahoo Mail';
    } else {
      return 'Others';
    }
  };

  const onToggleStatus = () => {
    smtp.status = !status;
    setStatus(!status);
  };

  const handleSubmitConf = (smtplcl: SmtpConfig, tlsPolicy: string) => {
    if (!props.isNew) smtplcl.id = props.smtp.id;
    smtplcl.cert_file = smtp.cert_file;
    smtplcl.cert_file_name = smtp.cert_file_name;

    smtplcl.key_file = smtp.key_file;
    smtplcl.key_file_name = smtp.key_file_name;

    smtplcl.start_tls_policy = tlsPolicy;

    props.onSubmitConfig(smtplcl);
    reset();
  };

  const onProviderChange = (name: any) => {
    if (name.value) {
      name = name.value;
    }
    if (name === 'Gmail') {
      // smtp.gmailAPI = true;
      smtp.hostname = 'smtp.gmail.com:587';
      if (props.c_gmailAPI) {
        props.setGmail(true);
      }
    } else if (name === 'Outlook') {
      smtp.hostname = 'smtp-mail.outlook.com:587';
      // smtp.gmailAPI = false;
      // setGmailAPI(false);
      props.setGmail(false);
    } else if (name === 'Yahoo Mail') {
      smtp.hostname = 'smtp.mail.yahoo.com:587';
      // smtp.gmailAPI = false;
      // setGmailAPI(false);
      props.setGmail(false);
    } else if (name === 'Zoho Mail') {
      smtp.hostname = 'smtp.zoho.in:587';
      // smtp.gmailAPI = false;
      // setGmailAPI(false);
      props.setGmail(false);
    } else if (name === 'Others') {
      smtp.hostname = '';
      // smtp.gmailAPI = false;
      // setGmailAPI(false);
      props.setGmail(false);
    }
    setProvider({ value: name });
  };

  const onTLSPolicyChange = (name: any) => {
    if (name.value) {
      name = name.value;
    }
    smtp.start_tls_policy = name;
    setTlsPolicy(name);
  };

  const providerList: any = [
    { value: 'Gmail' },
    { value: 'Outlook' },
    { value: 'Yahoo Mail' },
    { value: 'Zoho Mail' },
    { value: 'Others' },
  ];
  // const providerList: any = [{ value: 'Gmail' }, { value: 'Outlook' }, { value: 'Others' }];
  const selectProvider = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: providerList,
    value: provider,
    disabled: false,
    width: 38,
  };

  const TLSList: any = [{ value: 'OpportunisticStartTLS' }, { value: 'MandatoryStartTLS' }, { value: 'NoStartTLS' }];
  const selectTLSPolicy = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.value,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: TLSList,
    value: tlsPolicy,
    disabled: false,
    width: 38,
  };

  // const onEmailChange = (email: any) => {
  //   smtp.email = email;
  // };

  const dial = async (smtp: SmtpConfig) => {
    setLoading(true);
    await getBackendSrv()
      .post(`api/configs/smtp/dial`, smtp)
      .then(async res => {
        appEvents.emit(AppEvents.alertSuccess, [res]);
      })
      .finally(() => {
        setLoading(false);
      });
  };

  const setFileCert = (e: any) => {
    const file = e.target.files[0];
    if (file.size > 1024 * 1024) {
      appEvents.emit(AppEvents.alertError, ['File size exceeds limit']);
      const input: any = document.getElementById('certfile');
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
        smtp.cert_file_name = file.name;
        smtp.cert_file = encoded;
        setSmtp(smtp);
        setCertfile(encoded);
        // setCertfile(encoded);
      }
    };
    reader.onerror = (error: any) => {
      const input: any = document.getElementById('certfile');
      if (input) input.value = '';
      // alert error
      appEvents.emit(AppEvents.alertError, [error]);
      return;
    };
  };

  const removefileCert = () => {
    const input: any = document.getElementById('certfile');
    if (input) input.value = '';
    smtp.cert_file_name = '';
    smtp.cert_file = '';
    setSmtp(smtp);
    // setStatus(status);
    // console.log('removefileCert', smtp);
    setCertfile('');
  };

  const getInputCert = () => {
    if (smtp.cert_file_name !== '') {
      return (
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-12">{smtp.cert_file_name}</span>
          <div onClick={() => removefileCert()} className="btn btn-danger width-2">
            <i className="fa fa-remove" />
          </div>
        </div>
      );
    } else {
      return <input id="certfile" type="file" onChange={e => setFileCert(e)} />;
    }
  };

  const setFileKey = (e: any) => {
    const file = e.target.files[0];
    if (file.size > 1024 * 1024) {
      appEvents.emit(AppEvents.alertError, ['File size exceeds limit']);
      const input: any = document.getElementById('keyfile');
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
        smtp.key_file_name = file.name;
        smtp.key_file = encoded;
        setSmtp(smtp);
        setKeyfile(encoded);
        // setCertfile(encoded);
      }
    };
    reader.onerror = (error: any) => {
      const input: any = document.getElementById('keyfile');
      if (input) input.value = '';
      // alert error
      appEvents.emit(AppEvents.alertError, [error]);
      return;
    };
  };

  const removefileKey = () => {
    const input: any = document.getElementById('keyfile');
    if (input) input.value = '';
    smtp.key_file_name = '';
    smtp.key_file = '';
    setSmtp(smtp);
    // setStatus(status);
    // console.log('removefileCert', smtp);
    setKeyfile('');
  };

  const getInputKey = () => {
    if (smtp.key_file_name !== '') {
      return (
        <div className="gf-form gf-form-inline">
          <span className="gf-form-label width-12">{smtp.key_file_name}</span>
          <div onClick={() => removefileKey()} className="btn btn-danger width-2">
            <i className="fa fa-remove" />
          </div>
        </div>
      );
    } else {
      return <input id="keyfile" type="file" onChange={e => setFileKey(e)} />;
    }
  };

  const onToggleSkipVerify = () => {
    smtp.skip_verify = !skipVerify;
    setSkipVerify(!skipVerify);
  };

  return (
    <div>
      <h2>Email Configuration</h2>
      <br></br>
      {/* {isGMail && (
        <GmailAPIConfig
          smtp={props.smtp}
          status={status}
          selectProvider={selectProvider}
          onProviderChange={onProviderChange}
          onEmailChange={onEmailChange}
          onToggleStatus={onToggleStatus}
          register={register}
          removeSmtpId={removeSmtpId}
        />
      )} */}
      {!isGMail && (
        <div>
          <form id="edit-smtp" onSubmit={handleSubmit(data => handleSubmitConf(data, tlsPolicy))}>
            {/* <div className="gf-form-group"></div> */}
            <div className="gf-form-group">
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Status</span>
                <span className="width-2"></span>
                <Field>
                  <Checkbox
                    name="status"
                    value={status === true}
                    onChange={onToggleStatus}
                    label={status ? ' Enabled' : ' Disabled'}
                    ref={register({ required: false })}
                  />
                </Field>
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Service Provider</span>
                <span className="width-2"></span>
                <Select
                  {...selectProvider}
                  className="provider"
                  onChange={e => onProviderChange(e)}
                  prefix={<Icon name="robot" />}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Host</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="hostname"
                  className="gf-form-input width-18"
                  defaultValue={smtp.hostname ? smtp.hostname : ''}
                  required={true}
                  placeholder="(example: smtp-mail.outlook.com:587)"
                  // onChange={e => onHostChange(e)}
                  ref={register({ required: true })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Email Id</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="email"
                  className="gf-form-input width-18"
                  defaultValue={smtp ? smtp.email : ''}
                  required={true}
                  // onChange={e => onEmailChange(e)}
                  ref={register({ required: true })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">User name/User ID</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="username"
                  className="gf-form-input width-18"
                  defaultValue={smtp ? smtp.username : ''}
                  required={false}
                  ref={register({ required: false })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Password</span>
                <span className="width-2"></span>
                <input
                  type="password"
                  name="password"
                  className="gf-form-input width-18"
                  defaultValue={smtp ? smtp.password : ''}
                  placeholder="**********"
                  required={false}
                  // onChange={e => onPasswordChange(e)}
                  ref={register({ required: false })}
                />
              </div>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">From Name</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="from_name"
                  className="gf-form-input width-18"
                  defaultValue={smtp.from_name ? smtp.from_name : ''}
                  required={false}
                  // placeholder="(example: smtp-mail.outlook.com:587)"
                  // onChange={e => onHostChange(e)}
                  ref={register({ required: false })}
                />
              </div>
              <div className="gf-form gf-form-inline"></div>
              {/* {provider.value === 'Others' && ( */}
              <>
                <CollapsableSection label={`Additional Settings`} isOpen={true}>
                  <div className="gf-form-group">
                    <div className="gf-form gf-form-inline">
                      {/* <span className="width-12"></span> */}
                      <span className="gf-form-label width-8">Cert File</span>
                      <span className="width-1"></span>
                      {getInputCert()}
                    </div>
                    <div className="gf-form gf-form-inline">
                      {/* <span className="width-12"></span> */}
                      <span className="gf-form-label width-8">Key File</span>
                      <span className="width-1"></span>
                      {getInputKey()}
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-8">Skip Verify</span>
                      <span className="width-2"></span>
                      <Field>
                        <Checkbox
                          name="skip_verify"
                          value={skipVerify === true}
                          onChange={onToggleSkipVerify}
                          label={skipVerify ? ' True' : ' False'}
                          ref={register({ required: false })}
                        />
                      </Field>
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-8">Ehlo Identity</span>
                      <span className="width-2"></span>
                      <input
                        type="text"
                        name="ehlo_identity"
                        className="gf-form-input width-18"
                        defaultValue={smtp.ehlo_identity ? smtp.ehlo_identity : ''}
                        ref={register({ required: false })}
                      />
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-8">Start TLS Policy</span>
                      <span className="width-2"></span>
                      <Select
                        {...selectTLSPolicy}
                        className="start_tls_policy"
                        onChange={e => onTLSPolicyChange(e)}
                        prefix={<Icon name="robot" />}
                      />
                    </div>
                  </div>
                </CollapsableSection>
              </>
              {/* )} */}
            </div>
            <div className="gf-form">
              <div className="gf-form-inline">
                <div>
                  <button type="submit" className="btn btn-primary mr-1 width-7">
                    Save
                  </button>
                </div>
                <span className="width-2"></span>
                <div>
                  {isLoading && (
                    // <div className={styles.modalBackdrop} />
                    <div className="gf-form-group">
                      <Icon name="fa fa-spinner" className="fa-spin" /> dialing.....
                    </div>
                  )}
                  {!isLoading && (
                    <button
                      type="button"
                      onClick={handleSubmit(data => dial(data))}
                      className="btn btn-secondary gf-form-btn width-8"
                    >
                      Dial
                    </button>
                  )}
                </div>
                <span className="width-3"></span>
              </div>
            </div>
          </form>
        </div>
      )}
    </div>
  );
};
