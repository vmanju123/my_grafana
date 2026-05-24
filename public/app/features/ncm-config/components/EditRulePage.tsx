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
  rule_name: string;
  rule_description: string;
  rule_pattern: string;
  rule_pattern_type: string;
  rule_grouping: string;
  loading: boolean;
  submitting: boolean;
}

export class EditRulePage extends PureComponent<Props, State> {
  state: State = {
    id: '',
    rule_name: '',
    rule_description: '',
    rule_pattern: '',
    rule_pattern_type: '',
    rule_grouping: '',
    loading: true,
    submitting: false,
  };

  async componentDidMount() {
    const parts = window.location.pathname.split('/');
    const id = parts[parts.length - 2];
    this.setState({ id });
    try {
      const data = await getBackendSrv().get(`/api/configs/ncm/rules/${id}`);
      this.setState({
        rule_name: data['rule_name'] || '',
        rule_description: data['rule_description'] || '',
        rule_pattern: data['rule_pattern'] || '',
        rule_pattern_type: data['rule_pattern_type'] || '',
        rule_grouping: data['rule_grouping'] || '',
        loading: false,
      });
    } catch {
      appEvents.emit(AppEvents.alertError, ['Failed to load rule']);
      this.setState({ loading: false });
    }
  }

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    this.setState({ submitting: true });
    try {
      await getBackendSrv().put(`/api/configs/ncm/rules/${this.state.id}`, {
        rule_name: this.state.rule_name,
        rule_description: this.state.rule_description,
        rule_pattern: this.state.rule_pattern,
        rule_pattern_type: this.state.rule_pattern_type,
        rule_grouping: this.state.rule_grouping,
      });
      appEvents.emit(AppEvents.alertSuccess, ['Rule updated successfully']);
      window.location.href = '/ncm-config';
    } catch {
      appEvents.emit(AppEvents.alertError, ['Failed to update Rule']);
      this.setState({ submitting: false });
    }
  };

  render() {
    const { navModel } = this.props;
    const {
      rule_name,
      rule_description,
      rule_pattern,
      rule_pattern_type,
      rule_grouping,
      loading,
      submitting,
    } = this.state;

    return (
      <Page navModel={navModel}>
        <Page.Contents>
          <div className="page-action-bar">
            <h3 className="page-sub-heading">Edit Rule</h3>
          </div>
          {loading ? (
            <p>Loading...</p>
          ) : (
            <form onSubmit={this.onSubmit} style={{ maxWidth: '600px' }}>
              <div className="gf-form-group">
                <div className="gf-form">
                  <label className="gf-form-label width-10">Rule Name</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    required
                    value={rule_name}
                    onChange={e => this.setState({ rule_name: e.target.value })}
                    placeholder="Enter rule name"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Description</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={rule_description}
                    onChange={e => this.setState({ rule_description: e.target.value })}
                    placeholder="Enter description"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Pattern</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={rule_pattern}
                    onChange={e => this.setState({ rule_pattern: e.target.value })}
                    placeholder="Enter pattern"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Pattern Type</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={rule_pattern_type}
                    onChange={e => this.setState({ rule_pattern_type: e.target.value })}
                    placeholder="Enter pattern type"
                  />
                </div>
                <div className="gf-form">
                  <label className="gf-form-label width-10">Grouping</label>
                  <input
                    className="gf-form-input"
                    type="text"
                    value={rule_grouping}
                    onChange={e => this.setState({ rule_grouping: e.target.value })}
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

export default hot(module)(connect(mapStateToProps)(EditRulePage));
