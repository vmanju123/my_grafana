export interface Silences {
  id: number;
  org_id: number;
  active: boolean;
  timezone: string;
  start_entry_id: number;
  end_entry_id: number;
  start_minute: string;
  start_hour: string;
  end_minute: string;
  end_hour: string;
  day_month: string;
  month: string;
  day_week: string;
}

export interface SilencesState {
  silences: Silences;
  hasFetched: boolean;
}
