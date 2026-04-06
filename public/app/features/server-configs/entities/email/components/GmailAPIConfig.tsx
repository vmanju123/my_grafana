import React, { FC, useEffect, useState, useRef } from 'react';
// import { useForm } from 'react-hook-form';
import { SmtpConfig } from 'app/features/server-configs/serverConfigTypes';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';
import { CoreEvents } from 'app/types';
import { Checkbox, Field } from '@grafana/ui';
import { Select, Icon } from '@grafana/ui';
import { getBackendSrv } from '@grafana/runtime';

interface Props {
  smtp: SmtpConfig;
  status: boolean;
  register: any;
  selectProvider: any;
  onToggleStatus: () => void;
  onProviderChange: (name: any) => void;
  onEmailChange: (email: any) => void;
  removeSmtpId: () => void;
}

export const GmailAPIConfig: FC<Props> = props => {
  const { smtp, status, register, selectProvider } = props;
  const { onToggleStatus, onProviderChange, onEmailChange, removeSmtpId } = props;
  const [credentialsJson, setcredentialsJson] = useState('');
  const [authCode, setAuthCode] = useState('');
  const [authUrl, setAuthUrl] = useState('');
  const [gmailStatus, setGmailStatus] = useState(false);
  const didMountRef = useRef(false);

  useEffect(() => {
    if (!didMountRef.current) {
      getGmailAPIstatus();
      didMountRef.current = true;
    }
  });

  const getGmailAPIstatus = async () => {
    await getBackendSrv()
      .get(`api/configs/gmailAPI/getStatus`)
      .then(res => {
        if (res.Status) {
          onEmailChange(res.GmailId);
          setGmailStatus(true);
        } else {
          setGmailStatus(false);
        }
      });
  };

  let deleteGmailAPI = () => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete GmailAPI configuration?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        removeGmailAPIConfig();
      },
    });
  };

  const removeGmailAPIConfig = async () => {
    await getBackendSrv()
      .delete(`api/configs/gmailAPI/removegauth`)
      .then(res => {
        if (res) {
          setGmailStatus(false);
          setAuthCode('');
          setAuthUrl('');
        }
      });
  };

  const handleChangeCred = (event: any) => {
    setcredentialsJson(event.target.value);
  };

  const handleChangeAuthCode = (event: any) => {
    setAuthCode(event.target.value);
  };

  const handleSubmitCred = (event: any) => {
    if (isJSON(credentialsJson)) {
      submitCredentials(credentialsJson);
    } else {
      alert('invalid Json Format');
    }
    event.preventDefault();
  };

  const handleSubmitAuthCode = (event: any) => {
    submitAuthCode(authCode);
    event.preventDefault();
  };

  const alert = (msg: any) => {
    appEvents.emit(AppEvents.alertWarning, [msg]);
  };

  const goToGoogle = (url: string | null) => {
    if (url) {
      window.open(url, '_blank');
    }
  };

  const isJSON = (str: string) => {
    try {
      return JSON.parse(str) && !!str;
    } catch (e) {
      return false;
    }
  };

  const submitCredentials = async (cred: any) => {
    await getBackendSrv()
      .put(`api/configs/gmailAPI/gauthurl/` + smtp.email, cred)
      .then(authUrl => {
        setAuthUrl(authUrl);
      });
  };

  const submitAuthCode = async (auth: any) => {
    await getBackendSrv()
      .put(`api/configs/gmailAPI/setgauthcode/` + smtp.email, auth)
      .then(res => {
        if (res) {
          setGmailStatus(true);
          removeSmtpId();
        }
      });
  };

  const getGmailConf = () => {
    if (authUrl !== '') {
      return (
        <div>
          {/* <p className="text-center">Go to the following link and Paste the authorization code below</p> */}
          <div className="text-center">
            <input
              type="submit"
              value="Link to get Auth Code"
              className="btn btn-primary mr-1 width-12"
              onClick={() => goToGoogle(authUrl)}
            />
          </div>
          <br></br>
          <div className="text-center">
            <form className="gf-form-group" onSubmit={handleSubmitAuthCode}>
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-6">Auth Code</span>
                <span className="width-2"></span>
                <input
                  type="text"
                  name="authCode"
                  className="gf-form-input"
                  style={{ width: '70%' }}
                  onChange={handleChangeAuthCode}
                />
              </div>
              <input type="submit" value="Submit" className="btn btn-primary mr-1 width-7 text-center" />
            </form>
          </div>
        </div>
      );
    } else {
      return (
        <div>
          {/* <p className="text-center">
            Note : To configure reporting in a Gmail account. You have to create OAuth 2.0 credentials in your Google
            Cloud Platform.If already done, Please paste the Credentials in JSON format.
          </p> */}
          <form onSubmit={handleSubmitCred}>
            <div className="gf-form-group">
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-8">Credentials Json</span>
                <span className="width-2"></span>
                <textarea
                  name="credentialsJson"
                  className="gf-form-input"
                  style={{ resize: 'none', width: '81.5%', height: '110px' }}
                  onChange={handleChangeCred}
                />
              </div>
            </div>
            <input type="submit" value="Submit" style={{ float: 'left' }} className="btn btn-primary mr-1 width-7" />
          </form>
        </div>
      );
    }
  };

  const getEmailConfig = () => {
    return (
      <div>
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
          <span className="gf-form-label width-8">Email Id</span>
          <span className="width-2"></span>
          <input
            type="email"
            name="email"
            className="gf-form-input width-18"
            defaultValue={smtp ? smtp.email : ''}
            required={true}
            onChange={e => onEmailChange(e.target.value)}
          />
        </div>
      </div>
    );
  };

  return (
    <div>
      {getEmailConfig()}
      {gmailStatus && (
        <div>
          <br></br>
          <button
            style={{ marginLeft: 'auto', marginRight: '50%', width: '50%', display: 'block' }}
            type="button"
            onClick={() => deleteGmailAPI()}
            className="btn btn-danger pull-center mr-1 width-12"
          >
            Remove Configuration
          </button>
        </div>
      )}
      {!gmailStatus && getGmailConf()}
    </div>
  );
};
