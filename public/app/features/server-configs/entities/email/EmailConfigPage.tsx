import React, { PureComponent } from 'react';
// import { hot } from 'react-hot-loader';
// import { connect } from 'react-redux';
// import { getNavModel } from 'app/core/selectors/navModel';
import { getBackendSrv } from '@grafana/runtime';
// import { NavModel } from '@grafana/data';
import { SmtpConfig } from '../../serverConfigTypes';
import { AppEvents } from '@grafana/data';
import { appEvents } from 'app/core/core';
// import { Checkbox, Field } from '@grafana/ui';
import { EmailConfig } from './components/EmailConfigEdit';
// import Page from 'app/core/components/Page/Page';

export interface Props {
  // navModel: NavModel;
}

export interface State {
  smtp: SmtpConfig;
  isNew: boolean;
  isGmail: boolean;
  c_gmailAPI: boolean;
}

export class EmailConfigPage extends PureComponent<Props, State> {
  state: State = {
    smtp: {} as any,
    isNew: false,
    isGmail: false,
    c_gmailAPI: false,
  };

  async componentDidMount() {
    await this.getGmailAPIstatus();
    // await this.loadSmtpConfig();
  }

  async getGmailAPIstatus() {
    await getBackendSrv()
      .get(`api/configs/gmailAPI/status`)
      .then(async res => {
        if (res) {
          this.setState({ isGmail: true, c_gmailAPI: true });
        } else {
          await this.loadSmtpConfig();
        }
      });
  }

  setGmail(status: boolean) {
    this.setState({ isGmail: status });
  }

  // removeSmtpId() {
  //   this.state.smtp.id = '';
  //   this.setState({ smtp: this.state.smtp });
  // }

  async loadSmtpConfig() {
    await getBackendSrv()
      .get('api/configs/smtp')
      .then(item => {
        if (item !== null) {
          if (item.id === null) {
            this.setState({ isNew: true });
          }
          this.setState({ smtp: item });
        } else {
          this.setState({ isNew: true });
        }
      });
  }

  async updateSmtpConfig(smtp: SmtpConfig) {
    await getBackendSrv()
      .put('api/configs/smtp', smtp)
      .then(item => {
        if (item !== null) {
          this.setState({ smtp: item });
          appEvents.emit(AppEvents.alertSuccess, ['Configuration Updated']);
        }
      });
  }

  async addSmtpConfig(smtp: SmtpConfig) {
    await getBackendSrv()
      .post('api/configs/smtp', smtp)
      .then(item => {
        if (item !== null) {
          this.setState({ smtp: item });
          appEvents.emit(AppEvents.alertSuccess, ['Configuration Added']);
        }
      });
  }

  onSubmitConfig(smtp: SmtpConfig, isnew: boolean) {
    // console.log('smtp, isnew', smtp, isnew);
    if (isnew || !smtp.id) {
      this.addSmtpConfig(smtp);
    } else {
      this.updateSmtpConfig(smtp);
    }
  }

  render() {
    return (
      <div>
        {this.state.smtp && (
          <EmailConfig
            smtp={this.state.smtp}
            isGMail={this.state.isGmail}
            c_gmailAPI={this.state.c_gmailAPI}
            setGmail={(e: any) => this.setGmail(e)}
            isNew={this.state.isNew}
            onSubmitConfig={(e: any) => this.onSubmitConfig(e, this.state.isNew)}
            // removeSmtpId={() => this.removeSmtpId()}
          />
        )}
        {/* test */}
      </div>
    );
  }
}
