import React, { FC, useState } from 'react';
import { useForm } from 'react-hook-form';
import { updateServerConfigHostPwd } from '../../../state/actions';
import '../../../style/host_popup.css';

interface Props {
  closePopUp: any;
  id: string;
}
export const HostPwdPopup: FC<Props> = props => {
  const { register, handleSubmit, reset } = useForm<any>();
  const { closePopUp, id } = props;
  const [message, setMessage] = useState('');

  const onSubmit = (data: any) => {
    if (data.newpassword !== data.comfirmpassword) {
      setMessage('New password and confirmation password do not match');
    } else if (data.oldpassword === data.comfirmpassword) {
      setMessage('Old Password and new password cannot be same');
    } else {
      setMessage('');
      updateServerConfigHostPwd(id, data);
      closePopUp();
    }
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
                <button onClick={() => reset} type="submit" className="btn btn-primary mr-1 width-7">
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
