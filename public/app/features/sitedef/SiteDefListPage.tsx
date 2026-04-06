import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import SiteDefsActionBar from './SiteDefActionBar';
import SiteDefsTable from './SiteDefsTable';
import { SiteDef } from './SiteDefTypes';
import appEvents from 'app/core/app_events';
import { loadSiteDefs, setSiteDefsSearchQuery, removeSiteDef } from './state/actions';
import { getNavModel } from 'app/core/selectors/navModel';
import { getSiteDefs, getSiteDefsSearchQuery } from './state/selectors';
import { NavModel } from '@grafana/data';
import { CoreEvents } from 'app/types';

export interface Props {
  navModel: NavModel;
  siteDefs: SiteDef[];
  searchQuery: string;
  hasFetched: boolean;
  loadSiteDefs: typeof loadSiteDefs;
  setSiteDefsSearchQuery: typeof setSiteDefsSearchQuery;
  removeSiteDef: typeof removeSiteDef;
}

export class SiteDefsListPage extends PureComponent<Props> {
  constructor(props: Props) {
    super(props);
  }

  componentDidMount() {
    this.fetchSiteDefs();
  }

  async fetchSiteDefs() {
    return await this.props.loadSiteDefs();
  }

  onRemoveSiteDef = (siteDef: SiteDef) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + siteDef.site + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        this.props.removeSiteDef(siteDef.id);
      },
    });
  };

  renderTable() {
    const { siteDefs } = this.props;

    return <SiteDefsTable siteDefs={siteDefs} onRemoveSiteDef={siteDef => this.onRemoveSiteDef(siteDef)} />;
  }

  render() {
    const { navModel, hasFetched } = this.props;

    return (
      <Page navModel={navModel}>
        <Page.Contents isLoading={!hasFetched}>
          <>
            <SiteDefsActionBar />
            {hasFetched && this.renderTable()}
          </>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'sitedefs'),
    siteDefs: getSiteDefs(state.siteDefs),
    searchQuery: getSiteDefsSearchQuery(state.siteDefs),
    hasFetched: state.siteDefs.hasFetched,
  };
}

const mapDispatchToProps = {
  loadSiteDefs,
  setSiteDefsSearchQuery,
  removeSiteDef,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(SiteDefsListPage));
