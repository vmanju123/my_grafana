import { NavModel } from '@grafana/data';
import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { EntityList } from '../../serverConfigTypes';
import { loadAllMenuItems, addUrlConfig } from '../../state/actions';
import { getallMenuItems } from '../../state/selectors';
import { UrlConfigForm } from './components/UrlConfigForm';

export interface Props {
  navModel: NavModel;
  entityList: EntityList;
  loadAllMenuItems: typeof loadAllMenuItems;
  addUrlConfig: typeof addUrlConfig;
}

export interface State {}

export class NewUrlConfigPage extends PureComponent<Props, State> {
  async componentDidMount() {
    this.props.loadAllMenuItems();
  }

  getSensorList = () => {
    if (this.props.entityList.entities) {
      if (this.props.entityList.entities.length > 4) {
        let sensorNames: string[] = this.props.entityList.entities[4].sensornames;
        return sensorNames;
      }
    }
    return [] as string[];
  };

  onSubmit = async (urlConfig: any) => {
    await this.props.addUrlConfig(urlConfig);
  };

  render() {
    return (
      <Page navModel={this.props.navModel}>
        <Page.Contents>
          <div>
            <UrlConfigForm
              urlConfig={{} as any}
              newPage={true}
              onSubmit={this.onSubmit}
              sensorList={this.getSensorList()}
            />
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
  };
}

const mapDispatchToProps = {
  loadAllMenuItems,
  addUrlConfig,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(NewUrlConfigPage));
