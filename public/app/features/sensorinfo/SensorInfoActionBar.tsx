import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
// import classNames from 'classnames';
import { setSensorInfosSearchQuery } from './state/actions';
import { getSensorInfosSearchQuery } from './state/selectors';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';

export interface Props {
  searchQuery: string;
  setSensorInfosSearchQuery: typeof setSensorInfosSearchQuery;
}

export class SensorInfosActionBar extends PureComponent<Props> {
  render() {
    const { searchQuery, setSensorInfosSearchQuery } = this.props;

    return (
      <div className="page-action-bar">
        <div className="gf-form gf-form--grow">
          <FilterInput
            labelClassName="gf-form--has-input-icon"
            inputClassName="gf-form-input width-20"
            value={searchQuery}
            onChange={setSensorInfosSearchQuery}
            placeholder="Filter by id, name, ip, online, or other attributes"
          />
          <div className="page-action-bar__spacer" />
        </div>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    searchQuery: getSensorInfosSearchQuery(state.sensorInfos),
  };
}

const mapDispatchToProps = {
  setSensorInfosSearchQuery,
};

export default connect(mapStateToProps, mapDispatchToProps)(SensorInfosActionBar);
