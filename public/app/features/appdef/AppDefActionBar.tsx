import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
// import classNames from 'classnames';
import { setAppDefsSearchQuery } from './state/actions';
import { getAppDefsSearchQuery } from './state/selectors';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  searchQuery: string;
  setAppDefsSearchQuery: typeof setAppDefsSearchQuery;
}

export class AppDefsActionBar extends PureComponent<Props> {
  render() {
    const { searchQuery, setAppDefsSearchQuery } = this.props;

    return (
      <div className="page-action-bar">
        <div className="gf-form gf-form--grow">
          <FilterInput
            labelClassName="gf-form--has-input-icon"
            inputClassName="gf-form-input width-20"
            value={searchQuery}
            onChange={setAppDefsSearchQuery}
            placeholder="Filter by appId, description, server port or ip"
          />
          <div className="page-action-bar__spacer" />
          <a className="btn btn-primary" href="/appdefs/new">
            <span>Add New</span>
          </a>
        </div>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    searchQuery: getAppDefsSearchQuery(state.appDefs),
  };
}

const mapDispatchToProps = {
  setAppDefsSearchQuery,
};

export default connect(mapStateToProps, mapDispatchToProps)(AppDefsActionBar);
