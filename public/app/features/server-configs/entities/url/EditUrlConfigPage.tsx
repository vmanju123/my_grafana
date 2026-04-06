import { NavModel } from '@grafana/data';
import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { UrlConfig, EntityList } from '../../serverConfigTypes';
import { loadAllMenuItems, loadUrlConfig, updateUrlConfig } from '../../state/actions';
import { getUrlConfig, getallMenuItems } from '../../state/selectors';
import { UrlConfigForm } from './components/UrlConfigForm';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  urlConfig: UrlConfig;
  urlConfigId: string;
  loadAllMenuItems: typeof loadAllMenuItems;
  loadUrlConfig: typeof loadUrlConfig;
  updateUrlConfig: typeof updateUrlConfig;
}

export interface State {
  //
}

export class EditUrlConfigPage extends PureComponent<Props, State> {
  async componentDidMount() {
    this.props.loadAllMenuItems();
    if (this.props.entityList) {
      await this.props.loadUrlConfig(this.props.urlConfigId);
    }
  }

  async componentWillUnmount() {
    await this.props.loadUrlConfig(this.props.urlConfigId);
  }

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length > 4) {
        let sensorNames: string[] = this.props.entityList.entities[4].sensornames;
        sensorNames = sensorNames.filter(sensorName => !sensorName.includes('-SNMP-'));
        return sensorNames;
      }
    }
    return [] as string[];
  };

  onSubmit = async (urlConfig: any) => {
    await this.props.updateUrlConfig(urlConfig);
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            {this.props.entityList && this.props.urlConfig && (
              <UrlConfigForm
                urlConfig={this.props.urlConfig}
                newPage={false}
                onSubmit={this.onSubmit}
                sensorList={this.getSensorList()}
              />
            )}
          </div>
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'entitycnf'),
    entityList: getallMenuItems(state.entities),
    urlConfigId: state.location.routeParams.id,
    urlConfig: getUrlConfig(state.urlConfig),
  };
}

const mapDispatchToProps = {
  loadAllMenuItems,
  loadUrlConfig,
  updateUrlConfig,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(EditUrlConfigPage));
