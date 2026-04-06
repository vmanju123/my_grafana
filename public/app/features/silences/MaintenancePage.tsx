import React, { PureComponent } from 'react';
import { getBackendSrv } from '@grafana/runtime';
import { Button, Input, Select, Icon, TimeZonePicker } from '@grafana/ui';
import moment from 'moment-timezone';

export interface Maintenance {
  id: number;
  orgId: number;
  name: string;
  startTime: number;
  endTime: number;
  endpoints: string;
  endpointType: string;
  alertsImpacted: string;
  team: string;
  resolvedEndpoints: string;
}

interface State {
  maintenanceList: Maintenance[];
  alertsList: any[];
  newName: string;
  newStartTime: string;
  newEndTime: string;
  newEndpoints: string;
  newEndpointType: string;
  newAlerts: any[];
  newTeam: string;
  newResolvedEndpoints: string;
  timezone: string;
  loading: boolean;
}

export class MaintenanceSection extends PureComponent<any, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      maintenanceList: [],
      alertsList: [],
      newName: '',
      newStartTime: '',
      newEndTime: '',
      newEndpoints: '',
      newEndpointType: 'Endpoints',
      newAlerts: [],
      newTeam: '',
      newResolvedEndpoints: '',
      timezone: '',
      loading: false,
    };
  }

  componentDidMount() {
    this.loadMaintenance();
    this.loadAlerts();
  }

  loadAlerts = async () => {
    try {
      const res = await getBackendSrv().get('/api/alerts');
      const options = res.map((a: any) => ({ label: a.name, value: a.id }));
      this.setState({ alertsList: options });
    } catch (err) {
      console.error('Failed to load alerts', err);
    }
  };

  loadMaintenance = async () => {
    this.setState({ loading: true });
    try {
      const res = await getBackendSrv().get('/api/maintenance');
      this.setState({ maintenanceList: res || [] });
    } catch (err) {
      console.error(err);
    } finally {
      this.setState({ loading: false });
    }
  };

  handleDelete = async (id: number) => {
    try {
      await getBackendSrv().delete(`/api/maintenance/${id}`);
      this.loadMaintenance();
    } catch (err) {
      console.error(err);
    }
  };

  handleCreate = async () => {
    const {
      newName,
      newStartTime,
      newEndTime,
      newEndpoints,
      newEndpointType,
      newAlerts,
      newTeam,
      newResolvedEndpoints,
      timezone,
    } = this.state;

    if (!newName || !newStartTime || !newEndTime || !newEndpoints) {
      alert('Please fill all fields');
      return;
    }

    let startUnix: number;
    let endUnix: number;

    const tz = timezone || moment.tz.guess();

    if (timezone) {
      startUnix = moment.tz(newStartTime, tz).unix();
      endUnix = moment.tz(newEndTime, tz).unix();
    } else {
      startUnix = moment(newStartTime).unix();
      endUnix = moment(newEndTime).unix();
    }

    const alertsImpacted = newAlerts && newAlerts.length > 0 ? newAlerts.map((a: any) => a.value).join(',') : '*';

    const payload = {
      name: newName,
      startTime: startUnix,
      endTime: endUnix,
      endpoints: newEndpoints,
      endpointType: newEndpointType,
      alertsImpacted,
      team: newTeam,
      resolvedEndpoints: newResolvedEndpoints,
    };

    try {
      await getBackendSrv().post('/api/maintenance', payload);
      this.loadMaintenance();
      this.setState({ newName: '', newEndpoints: '' });
    } catch (err) {
      console.error(err);
      alert('Failed to create maintenance');
    }
  };

  onTimeZoneChange = (tz: any) => {
    if (typeof tz === 'string') {
      this.setState({ timezone: tz });
    }
  };

  render() {
    const {
      maintenanceList,
      newName,
      newStartTime,
      newEndTime,
      newEndpoints,
      newEndpointType,
      newAlerts,
      newTeam,
      timezone,
    } = this.state;

    return (
      <div className="maintenance-section" style={{ marginTop: '30px' }}>
        <div className="gf-form-group">
          <div className="gf-form">
            <span className="gf-form-label width-12">Team</span>
            <Input
              value={newTeam}
              onChange={e => this.setState({ newTeam: e.currentTarget.value })}
              placeholder="Team Name"
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Activity Name</span>
            <Input
              value={newName}
              onChange={e => this.setState({ newName: e.currentTarget.value })}
              placeholder="Maintenance Name"
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Timezone</span>
            <TimeZonePicker includeInternal={true} value={timezone} onChange={this.onTimeZoneChange} width={30} />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Start Time</span>
            <Input
              type="datetime-local"
              value={newStartTime}
              onChange={e => this.setState({ newStartTime: e.currentTarget.value })}
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">End Time</span>
            <Input
              type="datetime-local"
              value={newEndTime}
              onChange={e => this.setState({ newEndTime: e.currentTarget.value })}
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Type</span>
            <Select
              options={[
                { label: 'Unresolved Endpoints', value: 'Unresolved Endpoints' },
                { label: 'Endpoints', value: 'Endpoints' },
                { label: 'Custom Query', value: 'Custom Query' },
              ]}
              value={{ label: newEndpointType, value: newEndpointType }}
              onChange={(v: any) => this.setState({ newEndpointType: v.value })}
              width={30}
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Endpoints</span>
            <Input
              value={newEndpoints}
              onChange={e => this.setState({ newEndpoints: e.currentTarget.value })}
              placeholder={'IPs or Names (comma separated)'}
            />
          </div>

          <div className="gf-form">
            <span className="gf-form-label width-12">Alerts</span>
            <Select
              isMulti={true}
              options={this.state.alertsList}
              value={newAlerts}
              onChange={(v: any) => this.setState({ newAlerts: v })}
              placeholder="Select Alerts (Optional, default *)"
              width={40}
            />
          </div>

          <Button onClick={this.handleCreate}>Schedule Maintenance</Button>
        </div>

        <h4 style={{ marginTop: '20px' }}>Upcoming Maintenance</h4>
        <table className="filter-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Start</th>
              <th>End</th>
              <th>Type</th>
              <th>Endpoints</th>
              <th>Team</th>
              <th>Alerts</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {maintenanceList &&
              maintenanceList.map(m => (
                <tr key={m.id}>
                  <td>{m.name}</td>
                  <td>{new Date(m.startTime * 1000).toLocaleString()}</td>
                  <td>{new Date(m.endTime * 1000).toLocaleString()}</td>
                  <td>{m.endpointType}</td>
                  <td>{m.endpoints}</td>
                  <td>{m.team}</td>
                  <td>{m.alertsImpacted}</td>
                  <td>
                    <Button variant="destructive" size="sm" onClick={() => this.handleDelete(m.id)}>
                      <Icon name="trash-alt" />
                    </Button>
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    );
  }
}
