import React, { PureComponent } from 'react';
import { hot } from 'react-hot-loader';
import { connect } from 'react-redux';
import Page from 'app/core/components/Page/Page';
import { getNavModel } from 'app/core/selectors/navModel';
import { NavModel, AppEvents } from '@grafana/data';
import { loadSilences, newSilences, updateSilences } from './state/actions';
import { getSilences } from './state/selectors';
import { Checkbox, Field, TimeZonePicker, Icon, Select } from '@grafana/ui';
import { appEvents } from 'app/core/core';
import { Silences } from './silencesType';
import { MaintenanceSection } from './MaintenancePage';

export interface Props {
  navModel: NavModel;
  isNew: boolean;
  silences: Silences;
  hasFetched: boolean;
  $scope: any;
  $injector: any;
  loadSilences: typeof loadSilences;
  newSilences: typeof newSilences;
  updateSilences: typeof updateSilences;
}

export interface State {
  isNew: boolean;
  active: boolean;
  timezone: string;
  start_minute: string;
  start_hour: string;
  end_minute: string;
  end_hour: string;
  day_week: string;
  activeTab: string;
}

export class SilencesPage extends PureComponent<Props, State> {
  constructor(props: any) {
    super(props);

    this.state = {
      isNew: false,
      active: false,
      timezone: '',
      day_week: '',
      start_minute: '',
      start_hour: '',
      end_minute: '',
      end_hour: '',
      activeTab: 'silence',
    };
  }

  setStateSilences = (silences: Silences) => {
    this.setState({
      isNew: this.isEmptyObject(this.props.silences),
      active: silences.active,
      timezone: silences.timezone,
      day_week: silences.day_week,
      start_minute: silences.start_minute,
      start_hour: silences.start_hour,
      end_minute: silences.end_minute,
      end_hour: silences.end_hour,
    });
  };

  async componentDidMount() {
    this.props.loadSilences();
    if (this.isEmptyObject(this.props.silences)) {
      this.setState({ isNew: true });
    }
  }
  isEmptyObject = (obj: object): boolean => {
    return Object.keys(obj).length === 0;
  };

  componentDidUpdate(prevProps: Props) {
    if (!this.props.hasFetched) {
      this.props.loadSilences();
    }
    if (prevProps.silences !== this.props.silences) {
      this.setStateSilences(this.props.silences);
    }
    if (this.isEmptyObject(this.props.silences)) {
      this.setState({ isNew: true });
    }
  }

  DayweekValues: any = [
    { key: 'Daily', value: '*' },
    { key: 'SUN-SAT', value: 'SUN-SAT' },
    { key: 'MON-FRI', value: 'MON-FRI' },
    { key: 'SUN-THU', value: 'SUN-THU' },
    { key: 'FRI-SAT', value: 'FRI-SAT' },
  ];

  selectDayweekValues = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionValue: (i: any) => i.value,
    getOptionLabel: (i: any) => i.key,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: this.DayweekValues,
    disabled: false,
    width: 12,
  };

  Hour = [
    { key: '12AM', value: '0' },
    { key: '1AM', value: '1' },
    { key: '2AM', value: '2' },
    { key: '3AM', value: '3' },
    { key: '4AM', value: '4' },
    { key: '5AM', value: '5' },
    { key: '6AM', value: '6' },
    { key: '7AM', value: '7' },
    { key: '8AM', value: '8' },
    { key: '9AM', value: '9' },
    { key: '10AM', value: '10' },
    { key: '11AM', value: '11' },
    { key: '12PM', value: '12' },
    { key: '1PM', value: '13' },
    { key: '2PM', value: '14' },
    { key: '3PM', value: '15' },
    { key: '4PM', value: '16' },
    { key: '5PM', value: '17' },
    { key: '6PM', value: '18' },
    { key: '7PM', value: '19' },
    { key: '8PM', value: '20' },
    { key: '9PM', value: '21' },
    { key: '10PM', value: '22' },
    { key: '11PM', value: '23' },
  ];

  selectHour = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionValue: (i: any) => i.value,
    getOptionLabel: (i: any) => i.key,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: this.Hour,
    disabled: false,
    width: 12,
  };

  Minute = Array.from({ length: 60 }, (_, i) => {
    return { key: i.toString(), value: i.toString() };
  });

  selectMinute = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionValue: (i: any) => i.value,
    getOptionLabel: (i: any) => i.key,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    options: this.Minute,
    disabled: false,
    width: 12,
  };

  handleSubmit = (event: any) => {
    event.preventDefault();
    // console.log('this.state.isNew', this.state.isNew);
    const silences: Silences = {
      active: this.state.active,
      timezone: this.state.timezone,
      start_minute: this.state.start_minute,
      start_hour: this.state.start_hour,
      end_minute: this.state.end_minute,
      end_hour: this.state.end_hour,
      day_month: '*',
      month: '*',
      day_week: this.state.day_week,
      id: 1,
      org_id: 1,
      start_entry_id: 0,
      end_entry_id: 0,
    };
    // console.log(silences);
    if (this.state.isNew) {
      this.props.newSilences(silences);
    } else {
      this.props.updateSilences(silences);
    }
  };

  onTimeZoneChange = (newtimeZone: any) => {
    if (typeof newtimeZone !== 'string') {
      return;
    }
    if (newtimeZone === 'browser' || newtimeZone === '') {
      this.setState({ timezone: Intl.DateTimeFormat().resolvedOptions().timeZone });
    } else {
      this.setState({ timezone: newtimeZone });
    }
  };

  onActiveToggle = () => {
    this.setState({ active: !this.state.active });
  };

  onDayWeekChange = (day_week: any) => {
    if (day_week.value) {
      day_week = day_week.value;
    }
    this.setState({ day_week: day_week });
  };

  onchangeStartHour = (start_hour: any) => {
    if (start_hour.value) {
      start_hour = start_hour.value;
    }
    this.setState({ start_hour: start_hour });
  };

  onchangeStartMinute = (start_minute: any) => {
    if (start_minute.value) {
      start_minute = start_minute.value;
    }
    this.setState({ start_minute: start_minute });
  };

  onchangeEndHour = (end_hour: any) => {
    if (end_hour.value) {
      end_hour = end_hour.value;
    }
    this.setState({ end_hour: end_hour });
  };

  onchangeEndMinute = (end_minute: any) => {
    if (end_minute.value) {
      end_minute = end_minute.value;
    }
    this.setState({ end_minute: end_minute });
  };

  alert(msg: any) {
    appEvents.emit(AppEvents.alertWarning, [msg]);
  }

  // ... (existing methods)

  render() {
    const { navModel, hasFetched } = this.props;
    const { active, timezone, activeTab } = this.state;
    return (
      <div>
        <Page navModel={navModel}>
          <Page.Contents isLoading={!hasFetched}>
            <div className="gf-tabs">
              <div className="gf-tabs-item">
                <a
                  className={`gf-tabs-link ${activeTab === 'silence' ? 'active' : ''}`}
                  onClick={() => this.setState({ activeTab: 'silence' })}
                >
                  Silence Configuration
                </a>
              </div>
              <div className="gf-tabs-item">
                <a
                  className={`gf-tabs-link ${activeTab === 'maintenance' ? 'active' : ''}`}
                  onClick={() => this.setState({ activeTab: 'maintenance' })}
                >
                  Maintenance
                </a>
              </div>
            </div>
            <div className="clearfix"></div>

            {activeTab === 'silence' && (
              <form onSubmit={this.handleSubmit}>
                <>
                  <div style={{ marginTop: '30px' }}></div>
                  <div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-12">Status</span>
                      <span className="width-2"></span>
                      <Field>
                        <Checkbox
                          name="active"
                          value={active === true}
                          onChange={this.onActiveToggle}
                          label={active ? ' Enabled' : ' Disabled'}
                        />
                      </Field>
                    </div>
                    <div className="gf-form gf-form-inline">
                      <span className="gf-form-label width-12">Timezone</span>
                      <span className="width-2"></span>
                      <TimeZonePicker
                        includeInternal={true}
                        value={timezone}
                        onChange={this.onTimeZoneChange}
                        width={30}
                      />
                    </div>
                    <div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-12">Day Week</span>
                        <span className="width-2"></span>
                        <Select
                          {...this.selectDayweekValues}
                          className="day_week"
                          value={this.state ? this.state.day_week : 'Choose'}
                          onChange={e => this.onDayWeekChange(e)}
                          prefix={<Icon name="robot" />}
                          width={15}
                        />
                      </div>
                    </div>
                    <div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-12">Start Time</span>
                        <span className="width-2"></span>
                        <span className="gf-form-label width-5">Hour</span>
                        <Select
                          {...this.selectHour}
                          className="start_hour"
                          getOptionValue={(i: any) => i.value}
                          getOptionLabel={(i: any) => i.key}
                          width={15}
                          value={this.state ? this.state.start_hour : 'Choose'}
                          onChange={e => this.onchangeStartHour(e)}
                          prefix={<Icon name="robot" />}
                        />
                        <span className="width-2"></span>
                        <span className="gf-form-label width-5">Minute</span>
                        <Select
                          {...this.selectMinute}
                          className="start_minute"
                          getOptionValue={(i: any) => i.value}
                          getOptionLabel={(i: any) => i.key}
                          width={15}
                          value={this.state ? this.state.start_minute : 'Choose'}
                          onChange={e => this.onchangeStartMinute(e)}
                          prefix={<Icon name="robot" />}
                        />
                      </div>
                    </div>
                    <div>
                      <div className="gf-form gf-form-inline">
                        <span className="gf-form-label width-12">End Time</span>
                        <span className="width-2"></span>
                        <span className="gf-form-label width-5">Hour</span>
                        <Select
                          {...this.selectHour}
                          className="end_hour"
                          getOptionValue={(i: any) => i.value}
                          getOptionLabel={(i: any) => i.key}
                          width={15}
                          value={this.state ? this.state.end_hour : 'Choose'}
                          onChange={e => this.onchangeEndHour(e)}
                          prefix={<Icon name="robot" />}
                        />
                        <span className="width-2"></span>
                        <span className="gf-form-label width-5">Minute</span>
                        <Select
                          {...this.selectMinute}
                          className="end_minute"
                          getOptionValue={(i: any) => i.value}
                          getOptionLabel={(i: any) => i.key}
                          width={15}
                          value={this.state ? this.state.end_minute : 'Choose'}
                          onChange={e => this.onchangeEndMinute(e)}
                          prefix={<Icon name="robot" />}
                        />
                      </div>
                    </div>
                  </div>
                </>
                <div className="gf-form-inline" style={{ marginTop: '2%' }}>
                  <button type="submit" className="btn btn-primary mr-1 width-7">
                    Save
                  </button>
                </div>
              </form>
            )}

            {activeTab === 'maintenance' && <MaintenanceSection />}
          </Page.Contents>
        </Page>
      </div>
    );
  }
}

function mapStateToProps(state: any) {
  return {
    navModel: getNavModel(state.navIndex, 'silences'),
    silences: getSilences(state.silences),
    hasFetched: state?.silences?.hasFetched,
  };
}

const mapDispatchToProps = {
  loadSilences,
  updateSilences,
  newSilences,
};

export default hot(module)(connect(mapStateToProps, mapDispatchToProps)(SilencesPage));
