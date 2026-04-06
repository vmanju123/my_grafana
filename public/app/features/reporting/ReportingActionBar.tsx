import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
import { setReportSearchQuery } from './state/actions';
import { getReportSearchQuery } from './state/selectors';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  searchQuery: string;
  setReportSearchQuery: typeof setReportSearchQuery;
}

export class ReportingActionBar extends PureComponent<Props> {
  render() {
    const { searchQuery, setReportSearchQuery } = this.props;

    return (
      <div className="page-action-bar">
        <div className="gf-form gf-form--grow">
          <FilterInput
            labelClassName="gf-form--has-input-icon"
            inputClassName="gf-form-input width-20"
            value={searchQuery}
            onChange={setReportSearchQuery}
            placeholder="Filter Report name"
          />
          <div className="page-action-bar__spacer" />
        </div>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    searchQuery: getReportSearchQuery(state.sensorInfos),
  };
}

const mapDispatchToProps = {
  setReportSearchQuery,
};

export default connect(mapStateToProps, mapDispatchToProps)(ReportingActionBar);
