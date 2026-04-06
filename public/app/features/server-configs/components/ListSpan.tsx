import React, { FC, useState, useEffect } from 'react';
import { CoreEvents } from 'app/types';
import appEvents from 'app/core/app_events';
import { Icon } from '@grafana/ui';
import '../style/list_span.css';

interface Props {
  Items: any[];
  fieldName: string;
  fieldNamewidth: number;
  sethasChanges: (value: boolean) => void;
  addItem: (value: any) => void;
  editItem: (index: number, value: any) => void;
  deleteItem: (index: number) => void;
}

export const ListSpan: FC<Props> = props => {
  let [list, setList] = useState(props.Items);
  let [newItem, setNewItem] = useState('');

  useEffect(() => {
    setList(props.Items);
  }, [props.Items]);

  let deleteItem = (index: number) => {
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: 'Are you sure you want to delete ' + list[index] + '?',
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: () => {
        props.deleteItem(index);
      },
    });
  };

  let addNew = () => {
    props.addItem(newItem);
    props.sethasChanges(false);
  };

  let changeNew = (e: any) => {
    setNewItem(e.target.value);
    props.sethasChanges(true);
  };

  let editItem = (event: any, index: number) => {
    var span: any = document.getElementById('spanId' + index);
    if (span !== null) {
      span.hidden = false;
    }
    list[index] = event.currentTarget.textContent.split(' ')[0].trim();
    // props.sethasChanges(true);
  };

  let appyEditedItem = (index: number) => {
    var span: any = document.getElementById('spanId' + index);
    if (span !== null) {
      span.hidden = true;
    }
    props.editItem(index, list[index]);
    // props.sethasChanges(false);
  };

  return (
    <div>
      <div className="gf-form">
        <div className="gf-form-group">
          <div className="gf-form-inline">
            <span className={'gf-form-label width-' + props.fieldNamewidth}>{props.fieldName}</span>
            <span className="width-2"></span>
            <input type="text" onChange={e => changeNew(e)} className="gf-form-input width-10" />
            <button type="button" onClick={addNew} className="btn btn-secondary mr-1 width-5">
              <Icon name="plus" size="lg" /> &nbsp; Add &nbsp;
            </button>
          </div>
          <div className="gf-form gf-form-inline" style={{ marginTop: '3px' }}>
            {list.length > 0 &&
              list[0] !== '' &&
              list.map((item, index) => {
                return (
                  <div key={item + index} className="gf-form gf-form-inline">
                    <span
                      className="gf-form-label"
                      onInput={e => editItem(e, index)}
                      contentEditable={true}
                      suppressContentEditableWarning={true}
                    >
                      <div style={{ marginRight: '20px' }}>{item}</div>
                      <span
                        id={'spanId' + index}
                        className="edit"
                        contentEditable={false}
                        style={{ fontSize: '20px' }}
                        onClick={() => appyEditedItem(index)}
                        hidden
                      >
                        &nbsp;&nbsp; &#x2713;
                      </span>
                      <span
                        className="delete"
                        contentEditable={false}
                        style={{ fontSize: '30px' }}
                        onClick={() => deleteItem(index)}
                      >
                        &nbsp;&nbsp; &#215;
                      </span>
                    </span>
                  </div>
                );
              })}
          </div>
        </div>
      </div>
    </div>
  );
};
