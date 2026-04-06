import React, { FC, useState } from 'react';
import { Select, Icon } from '@grafana/ui';
import { PacketDetails, InterfaceDetails } from '../PacketModel';
import { dateTimeStrict } from '@grafana/data';

interface Props {
  packetDetailsArr: PacketDetails[];
  packetDetails: PacketDetails | null;
  interfaceDetailsArr: InterfaceDetails[];
  interfaceDetails: InterfaceDetails | null;
  startNano: Number | null;
  endNano: Number | null;
  setSensorDetails: (packetDetails: PacketDetails) => void;
  setInterfaceDetails: (interfaceDetails: InterfaceDetails) => void;
  getUrl: (start: string, end: string) => void;
  resetState: () => void;
  setStartNano: (value: any) => void;
  setEndNano: (value: any) => void;
}

export const PktMiningComp: FC<Props> = props => {
  var { packetDetailsArr, interfaceDetailsArr, packetDetails } = props;
  var { startNano, endNano } = props;
  var { setSensorDetails, setInterfaceDetails, getUrl } = props;
  var { setStartNano, setEndNano } = props;

  const [startTimeLcl, setstartTimeLcl] = useState(
    dateTimeStrict(new Date(), 'ddd DD/MMM/YYYY, hh:mm:ss A')
      .subtract(2, 'm')
      .format('DD/MM/YYYY hh:mm:ss A')
      .valueOf()
      .toString()
  );
  const [endTimeLcl, setendTimeLcl] = useState(
    dateTimeStrict(new Date(), 'ddd DD/MMM/YYYY, hh:mm:ss A')
      .format('DD/MM/YYYY hh:mm:ss A')
      .valueOf()
      .toString()
  );

  const selectSensor = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.sensorName,
    getOptionValue: (i: any) => i.sensorName,
    isSearchable: true,
    options: packetDetailsArr,
    placeholder: 'Choose Sensor',
    value: packetDetails,
    width: 38,
    disabled: false,
    showAllSelectedWhenOpen: false,
  };

  const selectInterface = {
    autoFocus: false,
    backspaceRemovesValue: false,
    getOptionLabel: (i: any) => i.interfaceName,
    getOptionValue: (i: any) => i.interfaceName,
    isSearchable: true,
    options: interfaceDetailsArr,
    placeholder: 'Choose Interface',
    // value: null,
    width: 38,
    disabled: false,
    showAllSelectedWhenOpen: false,
  };

  const onSensorChange = (packetDetails: PacketDetails) => {
    setSensorDetails(packetDetails);
  };

  const onInterfaceChange = (interfaceDetails: InterfaceDetails) => {
    setInterfaceDetails(interfaceDetails);
  };

  let changeSTNano = (e: any) => {
    const re = /^[0-9\b]+$/;
    if (e.target.value === '' || re.test(e.target.value)) {
      setStartNano(e.target.value);
    }
  };

  let changeEndNano = (e: any) => {
    const re = /^[0-9\b]+$/;
    if (e.target.value === '' || re.test(e.target.value)) {
      setEndNano(e.target.value);
    }
  };

  return (
    <div>
      {
        <form>
          <div className="gf-form-group">
            <div className="gf-form gf-form-inline">
              <span className="width-8"></span>
              <span className="gf-form-label width-8">Sensor Id</span>
              <span className="width-1"></span>
              <Select
                {...selectSensor}
                onChange={onSensorChange}
                // onInputChange={setSensorSearchQuery}
                prefix={<Icon name="apps" />}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="width-8"></span>
              <span className="gf-form-label width-8">Interface Id</span>
              <span className="width-1"></span>
              <Select
                {...selectInterface}
                onChange={onInterfaceChange}
                // onInputChange={setInterfaceSearchQuery}
                prefix={<Icon name="apps" />}
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="width-8"></span>
              <span className="gf-form-label width-8">Start Time</span>
              <span className="width-1"></span>
              <input
                type="text"
                className="gf-form-input max-width-13"
                value={startTimeLcl ? startTimeLcl : ''}
                onChange={e => setstartTimeLcl(e.target.value)}
              />
              <span className="gf-form-label width-1.3">:</span>
              <input
                // disabled={!startTime}
                type="text"
                value={startNano ? String(startNano) : '000000000'}
                onChange={changeSTNano}
                pattern="\d*"
                maxLength={9}
                placeholder="000000000"
                className="gf-form-input max-width-6"
                required
              />
            </div>
            <div className="gf-form gf-form-inline">
              <span className="width-8"></span>
              <span className="gf-form-label width-8">End Time</span>
              <span className="width-1"></span>
              <input
                type="text"
                className="gf-form-input max-width-13"
                value={endTimeLcl ? endTimeLcl : ''}
                onChange={e => setendTimeLcl(e.target.value)}
              />
              <span className="gf-form-label width-1.3">:</span>
              <input
                // disabled={!endTime}
                type="text"
                value={endNano ? String(endNano) : '000000000'}
                onChange={changeEndNano}
                pattern="\d*"
                maxLength={9}
                placeholder="000000000"
                className="gf-form-input max-width-6"
                required
              />
            </div>
          </div>
          <div className="gf-form">
            <div className="gf-form-inline">
              <span className="width-27"></span>
              <div className="page-action-bar__spacer" />
              <div>
                <button
                  type="button"
                  onClick={() => getUrl(startTimeLcl, endTimeLcl)}
                  className="btn btn-primary mr-1 width-7"
                >
                  Download
                </button>
              </div>
              <span className="width-3"></span>
              {/* <button type="button" onClick={() => [reset(), resetState()]} className="btn btn-primary mr-1 width-7">
                Reset
              </button> */}
            </div>
          </div>
        </form>
      }
    </div>
  );
};
