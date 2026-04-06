import React, { PureComponent } from 'react';
import { connect } from 'react-redux';
import { hot } from 'react-hot-loader';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { NavModel } from '@grafana/data';
import { PacketDetails, InterfaceDetails } from './PacketModel';
import { PktMiningComp } from './components/PktMiningComp';
import { loadsensorDetails } from './state/actions';
import { getPacketDetails } from './state/selectors';
import { dateTimeStrict, AppEvents } from '@grafana/data';
import { appEvents } from 'app/core/core';

export interface Props {
  navModel: NavModel;
  packetDetailsArr: PacketDetails[];
  loadsensorDetails: typeof loadsensorDetails;
}

export interface State {
  packetDetails: PacketDetails | null;
  interfaceDetails: InterfaceDetails | null;
  interfaceDetailsArr: InterfaceDetails[];
  startNano: Number | null;
  endNano: Number | null;
}

export class PacketMiningPage extends PureComponent<Props, State> {
  state: State = {
    packetDetails: null,
    interfaceDetails: null,
    interfaceDetailsArr: [],
    startNano: null,
    endNano: null,
  };

  async componentDidMount() {
    this.fetchDashboards();
  }

  async fetchDashboards() {
    return await this.props.loadsensorDetails();
  }

  resetState = () => {
    this.setState({
      packetDetails: null,
      interfaceDetails: null,
    });
    this.forceUpdate();
  };

  setSensorDetails = (packetDetails: PacketDetails) => {
    this.setState({ packetDetails: packetDetails, interfaceDetailsArr: packetDetails.interfaceDetails });
  };

  setInterfaceDetails = (interfaceDetails: InterfaceDetails) => {
    this.setState({ interfaceDetails: interfaceDetails });
  };

  validateDate = (date: any) => {
    // var formats = ['DD/MM/YYYY h:mm:ss A', 'DD-MM-YYYY h:mm:ss A'];
    var format = 'DD/MM/YYYY hh:mm:ss A';
    return dateTimeStrict(date, format).isValid();
  };

  setStartNano = (value: any) => {
    this.setState({ startNano: value });
  };

  setEndNano = (value: any) => {
    this.setState({ endNano: value });
  };

  showErrorMessage(err: any): void {
    // appEvents.emit(AppEvents.alertError, ['Error', err]);
    appEvents.emit(AppEvents.alertWarning, [err]);
  }

  getUrl = (startTimestr: string, endTimestr: string) => {
    if (this.state.interfaceDetails && this.state.packetDetails) {
      if (this.validateDate(startTimestr) && this.validateDate(endTimestr)) {
        let startTime = dateTimeStrict(startTimestr, 'DD/MM/YYYY hh:mm:ss A').toDate();
        let endTime = dateTimeStrict(endTimestr, 'DD/MM/YYYY hh:mm:ss A').toDate();

        // 15mins validation
        if (Math.abs(endTime.valueOf() - startTime.valueOf()) < 900001) {
          if (this.state.startNano == null) {
            var startNano = '0';
          } else {
            startNano = this.state.startNano.toString();
          }
          if (this.state.endNano == null) {
            var endNano = '0';
          } else {
            endNano = this.state.endNano.toString();
          }

          let strtLen = startNano.length;
          let endLen = endNano.length;

          if (strtLen < 9) {
            startNano = startNano + '0'.repeat(9 - strtLen);
          }
          if (endLen < 9) {
            endNano = endNano + '0'.repeat(9 - endLen);
          }

          nanoDuration = '000000000';
          if (Number(startNano) < Number(endNano)) {
            var nanoDuration = String(Number(endNano) - Number(startNano));
            if (nanoDuration.toString().length < 9) {
              nanoDuration = '0'.repeat(9 - nanoDuration.toString().length) + nanoDuration;
            }
          }
          if (Number(startNano) > Number(endNano)) {
            nanoDuration = String(
              Number(
                Math.abs(new Date(endTime).valueOf() - new Date(startTime).valueOf())
                  .toString()
                  .slice(0, -3) + '000000000'
              ) -
                (Number(startNano) - Number(endNano))
            );
          }

          if (
            startTime < endTime ||
            (startTime.valueOf() === endTime.valueOf() && Number(startNano) < Number(endNano))
          ) {
            var url = new URL(window.location.protocol + '//' + window.location.host);
            url.pathname = '/face/open-packet-download'; //+ this.state.packetDetails?.sensorName;
            url.searchParams.append('sensorId', this.state.packetDetails?.sensorId);
            url.searchParams.append('interfaceId', String(this.state.interfaceDetails?.interfaceId));
            url.searchParams.append(
              'startTime',
              new Date(startTime)
                .valueOf()
                .toString()
                .slice(0, -3) + String(startNano)
            );
            if (Number(startNano) > Number(endNano)) {
              url.searchParams.append('duration', nanoDuration);
            } else {
              url.searchParams.append(
                'duration',
                Math.abs(new Date(endTime).valueOf() - new Date(startTime).valueOf())
                  .toString()
                  .slice(0, -3) + nanoDuration
              );
            }
            window.open(url.toString());
          } else {
            this.showErrorMessage('Start time must be before the End time.');
          }
        } else {
          this.showErrorMessage('Time Duration should not exceed 15 min.');
        }
      } else {
        if (this.validateDate(startTimestr)) {
          this.showErrorMessage('invalid Date: ' + startTimestr);
        } else {
          this.showErrorMessage('invalid Date: ' + endTimestr);
        }
      }
    } else {
      if (!this.state.packetDetails) {
        this.showErrorMessage('Please Select Sensor Id');
      } else if (!this.state.interfaceDetails) {
        this.showErrorMessage('Please Select Interface Id');
      }
    }
  };

  render() {
    const { navModel, packetDetailsArr } = this.props;

    return (
      <Page navModel={navModel}>
        <Page.Contents>
          <PktMiningComp
            packetDetailsArr={packetDetailsArr}
            packetDetails={this.state.packetDetails}
            interfaceDetailsArr={this.state.interfaceDetailsArr}
            interfaceDetails={this.state.interfaceDetails}
            setSensorDetails={this.setSensorDetails}
            setInterfaceDetails={this.setInterfaceDetails}
            getUrl={this.getUrl}
            resetState={this.resetState}
            setStartNano={this.setStartNano}
            setEndNano={this.setEndNano}
            startNano={this.state.startNano}
            endNano={this.state.endNano}
          />
        </Page.Contents>
      </Page>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'packetmining'),
    packetDetailsArr: getPacketDetails(state.packetDetails),
  };
}

const mapDispatchToProps = {
  loadsensorDetails,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(PacketMiningPage));
