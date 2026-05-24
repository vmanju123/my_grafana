import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import { NavModel } from '@grafana/data';
import { Select, Icon } from '@grafana/ui';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { Compliance } from './components/Compliance';
import { Violation } from './components/Violation';
import { BulkPush } from './components/BulkPush';
import { Upgrade } from './components/Upgrade';

const NCM_OPTIONS = [{ value: 'Compliance' }, { value: 'Violation' }, { value: 'Bulk Push' }, { value: 'Upgrade' }];

interface Props {
  navModel: NavModel;
}

interface State {
  selected: { value: string };
  complianceTab: string;
}

export class NCMConfigPage extends PureComponent<Props, State> {
  state: State = {
    selected: NCM_OPTIONS[0],
    complianceTab: 'policy-reports',
  };

  onOptionChange = (option: { value: string }) => {
    this.setState({ selected: option });
  };

  onComplianceTabChange = (tabId: string) => {
    this.setState({ complianceTab: tabId });
  };

  getContent = () => {
    switch (this.state.selected.value) {
      case 'Compliance':
        return <Compliance onTabChange={this.onComplianceTabChange} />;
      case 'Violation':
        return <Violation />;
      case 'Bulk Push':
        return <BulkPush />;
      case 'Upgrade':
        return <Upgrade />;
      default:
        return null;
    }
  };

  render() {
    const { selected } = this.state;

    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            <div className="gf-form-inline">
              <h3 className="page-sub-heading">{selected.value}</h3>
              <div className="page-action-bar__spacer" />
              <div className="gf-form gf-form-inline">
                <span className="gf-form-label width-6">NCM Type</span>
                <span className="width-1"></span>
                <Select
                  autoFocus={false}
                  backspaceRemovesValue={false}
                  getOptionLabel={(i: any) => i.value}
                  isSearchable={false}
                  options={NCM_OPTIONS}
                  value={selected}
                  onChange={(e: any) => this.onOptionChange(e)}
                  width={20}
                  prefix={<Icon name="object-ungroup" />}
                />
              </div>
            </div>
            <br />
            {this.getContent()}
          </div>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'ncmcnf'),
  };
}

export default hot(module)(connect(mapStateToProps)(NCMConfigPage));
