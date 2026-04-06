import React, { FC, useState } from 'react';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

interface Props {
  authUrl: string | null;
  submitCredentials: (cred: any) => void;
  submitAuthCode: (auth: any) => void;
}

export const GmailInitialComp: FC<Props> = props => {
  const [credentialsJson, setcredentialsJson] = useState('');
  const [authCode, setAuthCode] = useState('');

  const handleChangeCred = (event: any) => {
    setcredentialsJson(event.target.value);
  };

  const handleChangeAuthCode = (event: any) => {
    setAuthCode(event.target.value);
  };

  const handleSubmitCred = (event: any) => {
    if (isJSON(credentialsJson)) {
      props.submitCredentials(credentialsJson);
    } else {
      alert('invalid Json Format');
    }
    event.preventDefault();
  };

  const handleSubmitAuthCode = (event: any) => {
    props.submitAuthCode(authCode);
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

  if (props.authUrl !== null) {
    return (
      <div>
        <p className="text-center">Go to the following link and Paste the authorization code below</p>
        <div className="text-center">
          <input
            type="submit"
            value="Link to get Auth Code"
            className="btn btn-primary mr-1 width-12"
            onClick={() => goToGoogle(props.authUrl)}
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
        <p className="text-center">
          Note : To configure reporting in a Gmail account. You have to create OAuth 2.0 credentials in your Google
          Cloud Platform.
        </p>
        <p className="text-center">If already done. Please paste the Credentials in JSON format. </p>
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
          <input type="submit" value="Submit" style={{ float: 'right' }} className="btn btn-primary mr-1 width-7" />
        </form>
      </div>
    );
  }
};
