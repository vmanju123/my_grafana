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
  id: string;
  policy_name: string;
  policy_comment: string;
  policy_config_type: string;
  policy_grouping: string;
  loading: boolean;
  submitting: boolean;
}

export class EditPolicyPage extends PureComponent<Props, State> {
  state: State = {
    id: '',
    policy_name: '',
    policy_comment: '',
    policy_config_type: '',
    policy_grouping: '',
    loading: true,
    submitting: false,
  };

  async componentDidMount() {
    const parts = window.location.pathname.split('/');
    const id = parts[parts.length - 2];
    this.setState({ id });
    try {
      const data = await getBackendSrv().get(`/api/configs/ncm/policies/${id}`);
      this.setState({
        policy_name: data['policy_name'] || '',
        policy_comment: data['policy_comment'] || '',
        policy_config_type: data['policy_config_type'] || '',
        policy_grouping: data['policy_grouping'] || '',
        loading: false,
      });
    } catch {
      appEvents.emit(AppEvents.alertError, ['Failed to load policy']);
      this.setState({ loading: false });
    }
  }

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    this.setState({ submitting: true });
    try {
      await getBackendSrv().put(`/api/configs/ncm/policies/${this.state.id}`, {
        policy_name: this.state.policy_name,
        policy_comment: this.state.policy_comment,
        policy_config_type: this.state.policy_config_type,
        policy_grouping: this.state.policy_grouping,
      });
      appEvents.emit(AppEvents.alertSuccess, ['Policy updated successfully']);
      window.location.href = '/ncm-config';
    } catch {
      appEvents.emit(AppEvents.alertError, ['Failed to update Policy']);
      this.setState({ submitting: false });
    }
  };

  render() {
    const { navModel } = this.props;
    const { policy_name, policy_comment, policy_config_type, policy_grouping, loading, submitting } = this.state;

    return (
      <Page navModel={navModel}>
        <Page.Contents>
          <div className="page-action-bar">
            <h3 className="page-sub-heading">Edit Policy</h3>
          </div>
          {loading ? (
            <p>Loading...</p>
          ) : (
            <form onSubmit={this.onSubmit} style={{ maxWidth: '600px' }}>
              <div className="gf-form-group">
                <div className="gf-form">
                  <label className="gf-form-label width-10">Policy Name</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    required
                    value={policy_name}
                    onChange={e => this.setState({ policy_name: e.target.value })}
                    placeholder="Enter policy name"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Comment</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={policy_comment}
                    onChange={e => this.setState({ policy_comment: e.target.value })}
                    placeholder="Enter comment"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Config Type</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={policy_config_type}
                    onChange={e => this.setState({ policy_config_type: e.target.value })}
                    placeholder="Enter config type"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Grouping</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={policy_grouping}
                    onChange={e => this.setState({ policy_grouping: e.target.value })}
                    placeholder="Enter grouping"
                  />
                </div>
              </div>
              <div className="gf-form-button-row">
                <Button type="submit" variant="primary" disabled={submitting}>
                  {submitting ? 'Saving...' : 'Save'}
                </Button>
                <LinkButton variant="secondary" href="/ncm-config">
                  Cancel
                </LinkButton>
              </div>
            </form>
          )}
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return { navModel: getNavModel(state.navIndex, 'ncmcnf') };
}

export default hot(module)(connect(mapStateToProps)(EditPolicyPage));
