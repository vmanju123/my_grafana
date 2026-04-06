export interface CronExp {
  Seconds: string;
  Minute: string;
  Hour: string;
  DayMonth: string;
  Month: string;
  DayWeek: string;
}

export interface ScheduleCustomDuration {
  StartMinute: number;
  StartHour: number;
  StartDay: number;
  EndMinute: number;
  EndHour: number;
  EndDay: number;
  DurationType: string;
}

export const ScheduleConfig = [{ value: 'Hourly' }, { value: 'Daily' }, { value: 'Weekly' }, { value: 'Monthly' }];
export const DurationConfig = [{ value: 'Day' }, { value: 'Week' }, { value: 'Month' }];

export const ReportTypeList = [
  { value: 'ad-hoc', key: 'Adhoc' },
  { value: 'schedule', key: 'Scheduled' },
];

export const Seconds = 0;
export const Minute = [{ value: '0' }, { value: '15' }, { value: '30' }, { value: '45' }];
export const Hour = [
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

export const DayMonth = [
  { key: 'day 1 on month', value: '1' },
  { key: 'day 2 on month', value: '2' },
  { key: 'day 3 on month', value: '3' },
  { key: 'day 4 on month', value: '4' },
  { key: 'day 5 on month', value: '5' },
  { key: 'day 6 on month', value: '6' },
  { key: 'day 7 on month', value: '7' },
  { key: 'day 8 on month', value: '8' },
  { key: 'day 9 on month', value: '9' },
  { key: 'day 10 on month', value: '10' },
  { key: 'day 11 on month', value: '11' },
  { key: 'day 12 on month', value: '12' },
  { key: 'day 13 on month', value: '13' },
  { key: 'day 14 on month', value: '14' },
  { key: 'day 15 on month', value: '15' },
  { key: 'day 16 on month', value: '16' },
  { key: 'day 17 on month', value: '17' },
  { key: 'day 18 on month', value: '18' },
  { key: 'day 19 on month', value: '19' },
  { key: 'day 20 on month', value: '20' },
  { key: 'day 21 on month', value: '21' },
  { key: 'day 22 on month', value: '22' },
  { key: 'day 23 on month', value: '23' },
  { key: 'day 24 on month', value: '24' },
  { key: 'day 25 on month', value: '25' },
  { key: 'day 26 on month', value: '26' },
  { key: 'day 27 on month', value: '27' },
  { key: 'day 28 on month', value: '28' },
  { key: 'day 29 on month', value: '29' },
  { key: 'day 30 on month', value: '30' },
  { key: 'day 31 on month', value: '31' },
];

export const Month = [
  { key: 'Every Month', value: '*' },
  { key: 'JAN', value: '1' },
  { key: 'FEB', value: '2' },
  { key: 'MAR', value: '3' },
  { key: 'APR', value: '4' },
  { key: 'MAY', value: '5' },
  { key: 'JUN', value: '6' },
  { key: 'JUL', value: '7' },
  { key: 'AUG', value: '8' },
  { key: 'SEP', value: '9' },
  { key: 'OCT', value: '10' },
  { key: 'NOV', value: '11' },
  { key: 'DEC', value: '12' },
];

export const DayWeek = [
  { key: 'Every DAY', value: '*' },
  { key: 'Every SUN', value: '0' },
  { key: 'Every MON', value: '1' },
  { key: 'Every TUE', value: '2' },
  { key: 'Every WED', value: '3' },
  { key: 'Every THU', value: '4' },
  { key: 'Every FRI', value: '5' },
  { key: 'Every SAT', value: '6' },
  // 'SUN-FRI': '1-5',
  // 'SUN-SAT': '1-6',
];

export const DayWeekScheduleDuration = [
  { key: 'SUN', value: 1 },
  { key: 'MON', value: 2 },
  { key: 'TUE', value: 3 },
  { key: 'WED', value: 4 },
  { key: 'THU', value: 5 },
  { key: 'FRI', value: 6 },
  { key: 'SAT', value: 7 },
];

export const HourScheduleDuration = [
  { key: '12AM', value: 0 },
  { key: '1AM', value: 1 },
  { key: '2AM', value: 2 },
  { key: '3AM', value: 3 },
  { key: '4AM', value: 4 },
  { key: '5AM', value: 5 },
  { key: '6AM', value: 6 },
  { key: '7AM', value: 7 },
  { key: '8AM', value: 8 },
  { key: '9AM', value: 9 },
  { key: '10AM', value: 10 },
  { key: '11AM', value: 11 },
  { key: '12PM', value: 12 },
  { key: '1PM', value: 13 },
  { key: '2PM', value: 14 },
  { key: '3PM', value: 15 },
  { key: '4PM', value: 16 },
  { key: '5PM', value: 17 },
  { key: '6PM', value: 18 },
  { key: '7PM', value: 19 },
  { key: '8PM', value: 20 },
  { key: '9PM', value: 21 },
  { key: '10PM', value: 22 },
  { key: '11PM', value: 23 },
];
