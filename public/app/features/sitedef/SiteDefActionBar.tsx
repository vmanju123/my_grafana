import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
import { setSiteDefsSearchQuery } from './state/actions';
import { getSiteDefsSearchQuery } from './state/selectors';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  searchQuery: string;
  setSiteDefsSearchQuery: typeof setSiteDefsSearchQuery;
}

export class SiteDefsActionBar extends PureComponent<Props> {
  render() {
    const { searchQuery, setSiteDefsSearchQuery } = this.props;

    return (
      <div className="page-action-bar">
        <div className="gf-form gf-form--grow">
          <FilterInput
            labelClassName="gf-form--has-input-icon"
            inputClassName="gf-form-input width-20"
            value={searchQuery}
            onChange={setSiteDefsSearchQuery}
            placeholder="Filter by site, community or subnet"
          />
          <div className="page-action-bar__spacer" />
          <a className="btn btn-primary" href="/sitedefs/new">
            <span>Add New</span>
          </a>
        </div>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    searchQuery: getSiteDefsSearchQuery(state.siteDefs),
  };
}

const mapDispatchToProps = {
  setSiteDefsSearchQuery,
};

export default connect(mapStateToProps, mapDispatchToProps)(SiteDefsActionBar);
