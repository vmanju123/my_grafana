import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { getNavModel } from 'app/core/selectors/navModel';
import Page from 'app/core/components/Page/Page';
import { Button, LinkButton } from '@grafana/ui';
import { getBackendSrv } from '@grafana/runtime';
import { appEvents } from 'app/core/core';
import { AppEvents } from '@grafana/data';

interface Props {
  navModel: NavModel;
}

interface State {
  policy_report_name: string;
  policy_report_comment: string;
  policy_report_grouping: string;
  submitting: boolean;
}

export class NewPolicyReportPage extends PureComponent<Props, State> {
  state: State = {
    policy_report_name: '',
    policy_report_comment: '',
    policy_report_grouping: '',
    submitting: false,
  };

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    this.setState({ submitting: true });
    try {
      await getBackendSrv().post('/api/configs/ncm/policy-reports', {
        policy_report_name: this.state.policy_report_name,
        policy_report_comment: this.state.policy_report_comment,
        policy_report_grouping: this.state.policy_report_grouping,
      });
      appEvents.emit(AppEvents.alertSuccess, ['Policy Report created successfully']);
      window.location.href = '/ncm-config';
    } catch {
      appEvents.emit(AppEvents.alertError, ['Failed to create Policy Report']);
      this.setState({ submitting: false });
    }
  };

  render() {
    const { navModel } = this.props;
    const { policy_report_name, policy_report_comment, policy_report_grouping, submitting } = this.state;

    return (
      <Page navModel={navModel}>
        <Page.Contents>
          <div className="page-action-bar">
            <h3 className="page-sub-heading">New Policy Report</h3>
          </div>
          <form onSubmit={this.onSubmit} style={{ maxWidth: '600px' }}>
            <div className="gf-form-group">
              <div className="gf-form">
                <label className="gf-form-label width-10">Report Name</label>
                <input
                  className="gf-form-input"
                  type="text"
                  required
                  value={policy_report_name}
                  onChange={e => this.setState({ policy_report_name: e.target.value })}
                  placeholder="Enter report name"
                />
              </div>
              <div className="gf-form">
                <label className="gf-form-label width-10">Comment</label>
                <input
                  className="gf-form-input"
                  type="text"
                  value={policy_report_comment}
                  onChange={e => this.setState({ policy_report_comment: e.target.value })}
                  placeholder="Enter comment"
                />
              </div>
              <div className="gf-form">
                <label className="gf-form-label width-10">Grouping</label>
                <input
                  className="gf-form-input"
                  type="text"
                  value={policy_report_grouping}
                  onChange={e => this.setState({ policy_report_grouping: e.target.value })}
                  placeholder="Enter grouping"
                />
              </div>
            </div>
            <div className="gf-form-button-row">
              <Button type="submit" variant="primary" disabled={submitting}>
                {submitting ? 'Saving...' : 'Create'}
              </Button>
              <LinkButton variant="secondary" href="/ncm-config">
                Cancel
              </LinkButton>
            </div>
          </form>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return { navModel: getNavModel(state.navIndex, 'ncmcnf') };
}

export default hot(module)(connect(mapStateToProps)(NewPolicyReportPage));
