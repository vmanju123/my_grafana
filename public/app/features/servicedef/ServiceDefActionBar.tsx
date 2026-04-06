import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
import { setServiceDefsSearchQuery } from './state/actions';
import { getServiceDefsSearchQuery } from './state/selectors';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  searchQuery: string;
  setServiceDefsSearchQuery: typeof setServiceDefsSearchQuery;
}

export class ServiceDefsActionBar extends PureComponent<Props> {
  render() {
    const { searchQuery, setServiceDefsSearchQuery } = this.props;

    return (
      <div className="page-action-bar">
        <div className="gf-form gf-form--grow">
          <FilterInput
            labelClassName="gf-form--has-input-icon"
            inputClassName="gf-form-input width-20"
            value={searchQuery}
            onChange={setServiceDefsSearchQuery}
            placeholder="Filter by service, community or subnet"
          />
          <div className="page-action-bar__spacer" />
          <a className="btn btn-primary" href="/servicedefs/import">
            <span>Upload Configurations</span>
          </a>
          <span className="width-2"></span>
          <a className="btn btn-primary" href="/servicedefs/new">
            <span>Add New</span>
          </a>
        </div>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    searchQuery: getServiceDefsSearchQuery(state.serviceDefs),
  };
}

const mapDispatchToProps = {
  setServiceDefsSearchQuery,
};

export default connect(mapStateToProps, mapDispatchToProps)(ServiceDefsActionBar);
