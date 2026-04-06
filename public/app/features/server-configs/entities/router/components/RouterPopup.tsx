import React, { FC, useState } from 'react';
import { useForm } from 'react-hook-form';
import { Select, Icon } from '@grafana/ui';

import '../../../style/host_popup.css';
import { updateRouterConfigEncPwd, updateRouterConfigAuthPwd } from '../../../state/actions';

interface Props {
  closePopUp: any;
  id: string;
  popupmode: string;
  protocol: string;
}
export const RouterPopup: FC<Props> = props => {
  const { register, handleSubmit, reset } = useForm<any>();
  const { closePopUp, id, popupmode } = props;
  const [message, setMessage] = useState('');
  const [selectedProtocol, setEncProtocol] = useState('');

  if (!selectedProtocol && props.protocol) setEncProtocol(props.protocol);

  const onSubmit = (data: any) => {
    if (data.newpassword !== data.comfirmpassword) {
      setMessage('New password and confirmation password do not match');
    } else {
      if (selectedProtocol === '') {
        setMessage('please select protocol');
      } else if (data.newpassword === '') {
        setMessage('please enter password');
      } else if (data.oldpassword === '') {
        setMessage('please enter current password');
      } else {
        setMessage('');
        data.protocol = selectedProtocol;
        if (popupmode === 'auth') {
          updateRouterConfigAuthPwd(id, data);
        } else if (popupmode === 'enc') {
          updateRouterConfigEncPwd(id, data);
        }
        closePopUp(selectedProtocol);
      }
    }
  };
  var protocols: any;
  if (popupmode === 'auth') {
    protocols = [{ value: 'None' }, { value: 'MD5' }, { value: 'SHA1' }, { value: 'SHA256' }];
  } else {
    protocols = [{ value: 'None' }, { value: 'DES56' }, { value: 'AES128' }, { value: 'AES192' }, { value: 'AES256' }];
  }

  const selectEncProtocols = {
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

  const onEncProtocolChange = (protocol: any) => {
    if (protocol.value !== '') {
      protocol = protocol.value;
    }
    setEncProtocol(protocol);
  };

  return (
    <div style={{ marginTop: '7%' }}>
      <div className="modal-host" style={{ float: 'none' }}>
        <h4>Change Password:</h4>
        <form id="edit-host" onSubmit={handleSubmit(data => onSubmit(data))}>
          <div className="gf-form-group">
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-10">Current password</span>
              <span className="width-1"></span>
              <input
                type="password"
                name="oldpassword"
                className="gf-form-input width-22"
                ref={register({ required: true })}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-10">Protocol</span>
              <span className="width-1"></span>
              <Select
                {...selectEncProtocols}
                onChange={e => onEncProtocolChange(e)}
                prefix={<Icon name="exchange-alt" />}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-10">New password</span>
              <span className="width-1"></span>
              <input
                type="password"
                name="newpassword"
                className="gf-form-input width-22"
                ref={register({ required: true })}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-10">Comfirm new password</span>
              <span className="width-1"></span>
              <input
                type="password"
                name="comfirmpassword"
                className="gf-form-input width-22"
                ref={register({ required: true })}
              />
            </div>
            <span style={{ color: 'red' }}>{message}</span>
          </div>
          <div className="gf-form" style={{ float: 'right' }}>
            <div className="gf-form-inline">
              <div>
                <button onClick={() => [closePopUp, reset]} type="submit" className="btn btn-primary mr-1 width-7">
                  Save
                </button>
              </div>
              <span className="width-2"></span>
              <div>
                <button onClick={() => closePopUp()} className="btn btn-danger mr-1 width-7">
                  Cancel
                </button>
              </div>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
};
