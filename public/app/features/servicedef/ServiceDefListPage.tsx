import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import ServiceDefsActionBar from './ServiceDefActionBar';
import ServiceDefsTable from './ServiceDefsTable';
import { ServiceDef } from './ServiceDefTypes';
import appEvents from 'app/core/app_events';
import { loadServiceDefs, setServiceDefsSearchQuery, removeServiceDef } from './state/actions';
import { getNavModel } from 'app/core/selectors/navModel';
import { getServiceDefs, getServiceDefsSearchQuery } from './state/selectors';
import { NavModel } from '@grafana/data';
import { CoreEvents } from 'app/types';

export interface Props {
  navModel: NavModel;
  serviceDefs: ServiceDef[];
  searchQuery: string;
  hasFetched: boolean;
  loadServiceDefs: typeof loadServiceDefs;
  setServiceDefsSearchQuery: typeof setServiceDefsSearchQuery;
  removeServiceDef: typeof removeServiceDef;
}

export class ServiceDefsListPage extends PureComponent<Props> {
  constructor(props: Props) {
    super(props);
  }

  componentDidMount() {
    this.fetchServiceDefs();
  }

  async fetchServiceDefs() {
    return await this.props.loadServiceDefs();
  }

  onRemoveServiceDef = (serviceDef: ServiceDef) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + serviceDef.service + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        this.props.removeServiceDef(serviceDef.id);
      },
    });
  };

  renderTable() {
    const { serviceDefs } = this.props;
    if (serviceDefs) {
      return (
        <ServiceDefsTable
          serviceDefs={serviceDefs}
          onRemoveServiceDef={serviceDef => this.onRemoveServiceDef(serviceDef)}
        />
      );
    }
    return <p className="text-center">Click Add New to Create Service/Group Definitions</p>;
  }

  render() {
    const { navModel, hasFetched } = this.props;
    return (
      <Page navModel={navModel}>
        <Page.Contents isLoading={!hasFetched}>
          <>
            <ServiceDefsActionBar />
            {hasFetched && this.renderTable()}
          </>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'servicedefs'),
    serviceDefs: getServiceDefs(state.serviceDefs),
    searchQuery: getServiceDefsSearchQuery(state.serviceDefs),
    hasFetched: state.serviceDefs.hasFetched,
  };
}

const mapDispatchToProps = {
  loadServiceDefs,
  setServiceDefsSearchQuery,
  removeServiceDef,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(ServiceDefsListPage));
