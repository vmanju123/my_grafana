import React, { FC, useState, useEffect } from 'react';
import {
  CronExp,
  ScheduleCustomDuration,
  ScheduleConfig,
  Hour,
  HourScheduleDuration,
  DayWeek,
  Month,
  DayMonth,
  ReportTypeList,
  DurationConfig,
  DayWeekScheduleDuration,
} from './CronComponent';
import { Select } from '@grafana/ui';
import { Checkbox, Field } from '@grafana/ui';

interface Props {
  setCron: (cron: CronExp) => void;
  cronExp: CronExp;
  setScheduleCustomDuration: (sscd: any) => void;
  scheduleCustomDuration: ScheduleCustomDuration;
  hasReport?: boolean;
  schedule: string;
  setSchedule: (schedule: any) => void;
  duration: string;
  setDuration: (durarion: any) => void;
  reportType: string;
  setReportType: (reportType: string) => void;

  hasRange: boolean;
  setHasRange: (range: any) => void;
  startTime: string;
  setStartTime: (start: any) => void;
  endTime: string;
  setEndTime: (end: any) => void;
}

export const CronBuild: FC<Props> = props => {
  let { cronExp, scheduleCustomDuration, schedule, duration, reportType, hasRange, startTime, endTime } = props;
  const {
    setCron,
    setScheduleCustomDuration,
    setSchedule,
    setDuration,
    setReportType,
    setHasRange,
    setStartTime,
    setEndTime,
  } = props;
  const [Ad_hoc_duration, setAd_hoc_duration] = useState('');

  useEffect(() => {
    setAd_hoc_duration(schedule);
  });

  const setReportTypelcl = (type: any) => {
    if (type === 'schedule') {
      setAd_hoc_duration('');
    }
    setReportType(type);
  };

  const selectPanel = {
    autoFocus: false,
    backspaceRemovesValue: false,
    onInputChange: (string: any, s: any) => string,
    isSearchable: true,
    disabled: false,
    width: 38,
  };

  const selectreportType = () => {
    return (
      <div className="gf-form">
        <div className="gf-form-label width-8">Report Type</div>
        <span className="width-2"></span>
        <Select
          {...selectPanel}
          width={25}
          getOptionLabel={(i: any) => i.key}
          getOptionValue={(i: any) => i.value}
          value={reportType}
          options={ReportTypeList}
          onChange={e => setReportTypelcl(e.value)}
        />
      </div>
    );
  };

  const setAd_hoc_durationlcl = (duration: any) => {
    setAd_hoc_duration(duration);
    setSchedule(duration);
  };

  const SelectAdhoc = () => {
    return (
      <div>
        <div className="gf-form-inline">
          <span className="gf-form-label width-8">Custom Duration</span>
          <span className="width-2"></span>
          <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
            <Field>
              <Checkbox
                name="Range"
                value={hasRange}
                onChange={e => setHasRange(!hasRange)}
                label={'Custom Time Range'}
              />
            </Field>
          </div>
        </div>
        {hasRange && (
          <div>
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-8">Start Time</span>
              <span className="width-2"></span>
              <input
                type="text"
                name="StartTime"
                className="gf-form-input width-18"
                placeholder="2006-01-02 15:04:05"
                onChange={e => setStartTime(e.target.value)}
                defaultValue={startTime ? startTime : ''}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="gf-form-label width-8">End Time</span>
              <span className="width-2"></span>
              <input
                type="text"
                name="EndTime"
                placeholder="2006-01-02 15:04:05"
                className="gf-form-input width-18"
                onChange={e => setEndTime(e.target.value)}
                defaultValue={endTime ? endTime : ''}
              />
            </div>
          </div>
        )}
        {!hasRange && SelectAdHocDuration()}
      </div>
    );
  };

  const SelectAdHocDuration = () => {
    let DurationForAdhoc: any = [];

    if (Ad_hoc_duration === 'Day') {
      DurationForAdhoc = [{ key: 'last 1 hour', value: '1' }];

      for (let i = 2; i < 25; i++) {
        let obj = { key: 'last ' + i + ' hours', value: String(i) };
        DurationForAdhoc.push(obj);
      }
    } else if (Ad_hoc_duration === 'Week') {
      DurationForAdhoc = [{ key: 'last 1 day', value: '1' }];

      for (let i = 2; i < 8; i++) {
        let obj = { key: 'last ' + i + ' days', value: String(i) };
        DurationForAdhoc.push(obj);
      }
    } else if (Ad_hoc_duration === 'Month') {
      DurationForAdhoc = [{ key: 'last 1 Month', value: '1' }];

      for (let i = 2; i < 13; i++) {
        let obj = { key: 'last ' + i + ' Months', value: String(i) };
        DurationForAdhoc.push(obj);
      }
    } else {
      DurationForAdhoc = [{ key: 'No Options', value: '' }];
    }
    return (
      <div className="gf-form-inline">
        <div className="gf-form">
          <div className="gf-form-label width-8">Duration </div>
          <span className="width-2"></span>
          <Select
            {...selectPanel}
            getOptionLabel={(i: any) => i.value}
            value={Ad_hoc_duration ? Ad_hoc_duration : 'Choose'}
            options={DurationConfig}
            width={20}
            onChange={e => setAd_hoc_durationlcl(e.value)}
          />
        </div>
        {Ad_hoc_duration && (
          <div className="gf-form">
            <span className="width-2"></span>
            <div className="gf-form-label width-3">For </div>
            <span className="width-0"></span>
            <Select
              {...selectPanel}
              getOptionValue={(i: any) => i.value}
              getOptionLabel={(i: any) => i.key}
              width={20}
              value={duration ? duration : 'Choose'}
              options={DurationForAdhoc}
              onChange={e => setDuration(e.value)}
            />
          </div>
        )}
      </div>
    );
  };

  const Schedule = () => {
    if (reportType === 'schedule') {
      return (
        <div className="gf-form-inline">
          <div className="gf-form">
            <span className="gf-form-label width-8">Schedule</span>
            <span className="width-2"></span>
            <Select
              {...selectPanel}
              getOptionLabel={(i: any) => i.value}
              getOptionValue={(i: any) => i.value}
              value={schedule ? schedule : 'Choose'}
              options={ScheduleConfig}
              width={20}
              onChange={e => setSchedule(e.value)}
            />
          </div>
          {String(schedule) === 'Hourly' && (
            <div className="gf-form-inline">
              <span className="width-2"></span>
              <div className="gf-form">
                <div className="gf-form-label width-3">For</div>
                <span className="width-0"></span>
                {getHourlyOptions()}
              </div>
            </div>
          )}
        </div>
      );
    }
    return;
  };

  const getCustomScheduleDuration = () => {
    if (schedule === 'Monthly') {
      return getCustomDurationMonthly();
    }
    if (schedule === 'Weekly') {
      return getCustomDurationWeekly();
    }
    if (schedule === 'Daily') {
      return getCustomDurationDaily();
    }
    return;
  };

  const getCustomDurationMonthly = () => {
    var DayMonthOptions: any = [];
    // var DayHourOptions: any = [];
    var DayMinuteOptions: any = [];

    for (let i = 1; i <= 31; i++) {
      DayMonthOptions.push({ key: String(i), value: i });
    }
    // for (let i = 1; i <= 24; i++) {
    //   DayHourOptions.push({ key: String(i), value: String(i) });
    // }
    for (let i = 0; i < 60; i++) {
      DayMinuteOptions.push({ key: String(i), value: i });
    }
    return (
      <div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration Start Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Day </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMonthOptions}
                value={scheduleCustomDuration.StartDay ? scheduleCustomDuration.StartDay : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 2)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.StartHour >= 0 ? scheduleCustomDuration.StartHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 1)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.StartMinute >= 0 ? scheduleCustomDuration.StartMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 0)}
              />
            </div>
          </div>
        </div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration End Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Day </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMonthOptions}
                value={scheduleCustomDuration.EndDay ? scheduleCustomDuration.EndDay : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 5)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.EndHour >= 0 ? scheduleCustomDuration.EndHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 4)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.EndMinute >= 0 ? scheduleCustomDuration.EndMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 3)}
              />
            </div>
          </div>
        </div>
      </div>
    );
  };

  const getCustomDurationWeekly = () => {
    var DayMinuteOptions: any = [];

    for (let i = 0; i < 60; i++) {
      DayMinuteOptions.push({ key: String(i), value: i });
    }
    return (
      <div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration Start Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Day </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayWeekScheduleDuration}
                value={scheduleCustomDuration.StartDay ? scheduleCustomDuration.StartDay : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 2)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.StartHour >= 0 ? scheduleCustomDuration.StartHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 1)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.StartMinute >= 0 ? scheduleCustomDuration.StartMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 0)}
              />
            </div>
          </div>
        </div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration End Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Day </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayWeekScheduleDuration}
                value={scheduleCustomDuration.EndDay ? scheduleCustomDuration.EndDay : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 5)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.EndHour >= 0 ? scheduleCustomDuration.EndHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 4)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.EndMinute >= 0 ? scheduleCustomDuration.EndMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 3)}
              />
            </div>
          </div>
        </div>
      </div>
    );
  };

  const getCustomDurationDaily = () => {
    var DayMinuteOptions: any = [];

    for (let i = 0; i < 60; i++) {
      DayMinuteOptions.push({ key: String(i), value: i });
    }
    return (
      <div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration Start Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.StartHour >= 0 ? scheduleCustomDuration.StartHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 1)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.StartMinute >= 0 ? scheduleCustomDuration.StartMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 0)}
              />
            </div>
          </div>
        </div>
        <div className="gf-form">
          <div className="gf-form-inline">
            <div className="gf-form-label width-8">Duration End Time </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Hour </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={HourScheduleDuration}
                value={scheduleCustomDuration.EndHour >= 0 ? scheduleCustomDuration.EndHour : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 4)}
              />
            </div>
            <span className="width-2"></span>
            <div className="gf-form">
              <div className="gf-form-label width-4">Minute </div>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={10}
                options={DayMinuteOptions}
                value={scheduleCustomDuration.EndMinute >= 0 ? scheduleCustomDuration.EndMinute : 'Choose'}
                onChange={e => OnchangeScheduleDuration(e.value, 3)}
              />
            </div>
          </div>
        </div>
      </div>
    );
  };

  const SelectDuration = (durationList: any) => {
    if (schedule === 'Hourly') {
      setHasRange(false);
    }
    return (
      <div>
        {schedule !== 'Hourly' && (
          <div>
            <div className="gf-form-inline">
              <span className="gf-form-label width-8">Custom Duration</span>
              <span className="width-2"></span>
              <div style={{ paddingTop: '5px', marginBottom: '-10px' }}>
                <Field>
                  <Checkbox
                    name="Range"
                    value={hasRange}
                    onChange={e => setHasRange(!hasRange)}
                    label={'Custom Time Range'}
                  />
                </Field>
              </div>
            </div>
            {hasRange && getCustomScheduleDuration()}
          </div>
        )}

        {!hasRange && (
          <div className="gf-form">
            <div className="gf-form-label width-8">Duration </div>
            <span className="width-2"></span>
            <Select
              {...selectPanel}
              getOptionValue={(i: any) => i.value}
              getOptionLabel={(i: any) => i.key}
              width={20}
              options={durationList}
              value={duration ? duration : 'Choose'}
              onChange={e => setDuration(e.value)}
            />
          </div>
        )}
      </div>
    );
  };

  const getDuration = () => {
    if (reportType === 'schedule') {
      let Duration: any = [];
      // if (String(schedule) === 'Hourly') {
      //   for (let i = 15; i <= 60; i = i + 15) {
      //     Duration.push({ key: 'Last ' + i + ' Minutes', value: String(i) });
      //   }
      //   return SelectDuration(Duration);
      // } else
      if (String(schedule) === 'Daily') {
        Duration = [{ key: 'last 1 hour', value: '1' }];

        for (let i = 2; i < 25; i++) {
          Duration.push({ key: 'last ' + i + ' hours', value: String(i) });
        }
        return SelectDuration(Duration);
      } else if (String(schedule) === 'Weekly') {
        Duration = [{ key: 'last 1 day', value: '1' }];

        for (let i = 2; i < 8; i++) {
          Duration.push({ key: 'last ' + i + ' days', value: String(i) });
        }
        return SelectDuration(Duration);
      } else if (String(schedule) === 'Monthly') {
        Duration = [{ key: 'last 1 Month', value: '1' }];

        for (let i = 2; i < 13; i++) {
          Duration.push({ key: 'last ' + i + ' Months', value: String(i) });
        }
        return SelectDuration(Duration);
      }
    } else if (reportType === 'ad-hoc') {
      return SelectAdhoc();
    }
    return;
  };

  const getHourlyOptions = () => {
    if (reportType === 'schedule') {
      let Duration: any = [];
      if (String(schedule) === 'Hourly') {
        for (let i = 15; i <= 60; i = i + 15) {
          Duration.push({ key: 'Every ' + i + ' Minutes', value: '*/' + String(i) });
        }
        return (
          <Select
            {...selectPanel}
            getOptionValue={(i: any) => i.value}
            getOptionLabel={(i: any) => i.key}
            width={20}
            options={Duration}
            value={cronExp.Minute ? cronExp.Minute : 'Choose'}
            onChange={e => OnchangeSchedule(e.value, 0)}
          />
        );
      }
    }
    return;
  };

  let OnchangeSchedule = (selection: any, index: number) => {
    switch (index) {
      case 0: {
        cronExp.Minute = selection;
        break;
      }
      case 1: {
        cronExp.Hour = selection;
        break;
      }
      case 2: {
        cronExp.DayMonth = selection;
        break;
      }
      case 3: {
        cronExp.Month = selection;
        break;
      }
      case 4: {
        cronExp.DayWeek = selection;
        break;
      }
    }
    if (String(schedule) === 'Hourly') {
      setDuration(selection.split('/')[1]);
    }
    setCron(cronExp);
  };

  let OnchangeScheduleDuration = (selection: any, index: number) => {
    switch (index) {
      case 0: {
        scheduleCustomDuration.StartMinute = selection;
        break;
      }
      case 1: {
        scheduleCustomDuration.StartHour = selection;
        break;
      }
      case 2: {
        scheduleCustomDuration.StartDay = selection;
        break;
      }
      case 3: {
        scheduleCustomDuration.EndMinute = selection;
        break;
      }
      case 4: {
        scheduleCustomDuration.EndHour = selection;
        break;
      }
      case 5: {
        scheduleCustomDuration.EndDay = selection;
        break;
      }
    }
    scheduleCustomDuration.DurationType = schedule;
    setScheduleCustomDuration(scheduleCustomDuration);
  };

  const getHour = () => {
    return (
      <Select
        {...selectPanel}
        getOptionValue={(i: any) => i.value}
        getOptionLabel={(i: any) => i.key}
        width={10}
        options={Hour}
        value={cronExp ? cronExp.Hour : 'Choose'}
        onChange={e => OnchangeSchedule(e.value, 1)}
      />
    );
  };

  const getMinute = () => {
    var tempDuration: any = [];
    for (let i = 0; i < 59; i++) {
      tempDuration.push({ value: String(i) });
    }
    return (
      <Select
        {...selectPanel}
        getOptionLabel={(i: any) => i.value}
        value={cronExp ? cronExp.Minute : 'Choose'}
        allowCustomValue={true}
        width={10}
        options={tempDuration}
        // options={Minute}
        onChange={e => OnchangeSchedule(e.value, 0)}
      />
    );
  };

  const renderInputs = () => {
    if (reportType === 'schedule') {
      if (String(schedule) === 'Daily') {
        return (
          <div className="gf-form-inline">
            <div className="gf-form">
              <div className="gf-form-label width-8">Hour</div>
              <span className="width-2"></span>
              {getHour()}
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-4">Minute</div>
              <span className="width-0"></span>
              {getMinute()}
            </div>
          </div>
        );
      } else if (String(schedule) === 'Weekly') {
        return (
          <div className="gf-form-inline">
            <div className="gf-form">
              <div className="gf-form-label width-8">DayWeek</div>
              <span className="width-2"></span>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={15}
                value={cronExp ? cronExp.DayWeek : 'Choose'}
                options={DayWeek}
                onChange={e => OnchangeSchedule(e.value, 4)}
              />
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-4">Hour</div>
              <span className="width-0"></span>
              {getHour()}
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-4">Minute</div>
              <span className="width-0"></span>
              {getMinute()}
            </div>
          </div>
        );
      } else if (String(schedule) === 'Monthly') {
        return (
          <div className="gf-form-inline">
            <div className="gf-form">
              <div className="gf-form-label width-8">Month</div>
              <span className="width-2"></span>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={15}
                options={Month}
                value={cronExp ? cronExp.Month : 'Choose'}
                onChange={e => OnchangeSchedule(e.value, 3)}
              />
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-5">DayMonth</div>
              <span className="width-0"></span>
              <Select
                {...selectPanel}
                getOptionValue={(i: any) => i.value}
                getOptionLabel={(i: any) => i.key}
                width={18}
                options={DayMonth}
                value={cronExp ? cronExp.DayMonth : 'Choose'}
                onChange={e => OnchangeSchedule(e.value, 2)}
              />
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-3">Hour</div>
              <span className="width-0"></span>
              {getHour()}
            </div>
            <div className="gf-form">
              <span className="width-1"></span>
              <div className="gf-form-label width-4">Minute</div>
              <span className="width-0"></span>
              {getMinute()}
            </div>
          </div>
        );
      }
    }
    return;
  };

  return (
    <div>
      <div>{selectreportType()}</div>
      <div>{Schedule()}</div>
      <div>{renderInputs()}</div>
      <div>{getDuration()}</div>
    </div>
  );
};
