import React, { PureComponent } from 'react';
import { Tab, TabsBar, TabContent, LinkButton, Select } from '@grafana/ui';
import { getBackendSrv } from '@grafana/runtime';
import { FilterInput } from 'app/core/components/FilterInput/FilterInput';
import { SelectableValue } from '@grafana/data';
import { CoreEvents } from 'app/types';
import { appEvents } from 'app/core/core';

type Row = Record<string, string>;

interface State {
  activeTab: string;
  policyReports: Row[];
  policies: Row[];
  rules: Row[];
  loading: boolean;
  error: string | null;
  searchQuery: string;
  visibleCount: number;
  // detail view
  detailType: 'report' | 'policy' | null;
  detailRow: Row | null;
  detailRows: Row[];
  detailLoading: boolean;
  detailError: string | null;
  // pending changes (executed on Save)
  pendingAttach: Row[];
  pendingDetachIds: string[];
  // attach dropdown
  attachOpen: boolean;
  attachOptions: Array<SelectableValue<string>>;
  attachSelected: SelectableValue<string> | null;
}

const PAGE_SIZE = 30;

const TABS = [
  {
    id: 'policy-reports',
    label: 'Policy Report',
    btnLabel: 'Add Report',
    newUrl: '/ncm-config/compliance/policy-reports/new',
    placeholder: 'Filter by name, comment, grouping',
    columns: [
      'policy_report_name',
      'policy_report_grouping',
      'policy_report_comment',
      'policy_report_status',
      'total_policies',
    ],
    idField: 'policy_report_id',
    nameField: 'policy_report_name',
    editBase: '/ncm-config/compliance/policy-reports',
    deleteApi: '/api/configs/ncm/policy-reports',
  },
  {
    id: 'policies',
    label: 'Policies',
    btnLabel: 'Add Policy',
    newUrl: '/ncm-config/compliance/policies/new',
    placeholder: 'Filter by name, comment, grouping',
    columns: ['policy_name', 'policy_grouping', 'policy_comment', 'no_of_rules'],
    idField: 'policy_id',
    nameField: 'policy_name',
    editBase: '/ncm-config/compliance/policies',
    deleteApi: '/api/configs/ncm/policies',
  },
  {
    id: 'rules',
    label: 'Rules',
    btnLabel: 'Add Rule',
    newUrl: '/ncm-config/compliance/rules/new',
    placeholder: 'Filter by name, description, pattern',
    columns: [
      'rule_name',
      'rule_description',
      'rule_pattern',
      'rule_pattern_type',
      'rule_pattern_must_exist',
      'rule_error_level',
      'rule_grouping',
      'rule_adv_mode',
      'rule_config_block_start',
      'rule_config_block_end',
      'rule_config_block_pat_type',
      'rule_config_must_exist',
      'rule_remediate_script',
    ],
    idField: 'rule_id',
    nameField: 'rule_name',
    editBase: '/ncm-config/compliance/rules',
    deleteApi: '/api/configs/ncm/rules',
  },
];

const DETAIL_COLUMNS: Record<string, string[]> = {
  report: ['policy_name', 'policy_grouping', 'policy_comment'],
  policy: ['rule_name', 'rule_description', 'rule_pattern', 'rule_pattern_type', 'rule_grouping'],
};

const DETAIL_ID_FIELD: Record<string, string> = {
  report: 'policy_id',
  policy: 'rule_id',
};

const DETAIL_EDIT_BASE: Record<string, string> = {
  report: '/ncm-config/compliance/policies',
  policy: '/ncm-config/compliance/rules',
};

function formatHeader(key: string): string {
  return key.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase());
}

function DataTable({
  rows,
  columns,
  onNameClick,
  nameField,
  onDelete,
  editHref,
  actionsFirst,
}: {
  rows: Row[];
  columns: string[];
  onNameClick?: (row: Row) => void;
  nameField?: string;
  onDelete?: (row: Row) => void;
  editHref?: (row: Row) => string;
  actionsFirst?: boolean;
}) {
  if (!rows || rows.length === 0) {
    return <p>No data found.</p>;
  }

  const actionCols = (row?: Row) => (
    <>
      {onDelete && (
        <td>
          <span className="close-center" style={{ fontSize: '40px' }} onClick={row ? () => onDelete(row) : undefined}>
            &#215;
          </span>
        </td>
      )}
      {editHref && (
        <td>
          <a className="btn btn-primary btn-small width-5" href={row ? editHref(row) : '#'}>
            Edit
          </a>
        </td>
      )}
    </>
  );

  const actionHeaders = (
    <>
      {onDelete && <th>Delete</th>}
      {editHref && <th>Edit</th>}
    </>
  );

  return (
    <div style={{ overflowX: 'auto', width: '100%' }}>
      <table className="filter-table" style={{ width: '100%', tableLayout: 'auto' }}>
        <thead>
          <tr>
            {actionsFirst && actionHeaders}
            {columns.map(col => (
              <th key={col}>{formatHeader(col)}</th>
            ))}
            {!actionsFirst && actionHeaders}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr key={i}>
              {actionsFirst && actionCols(row)}
              {columns.map(col => (
                <td key={col}>
                  {onNameClick && nameField && col === nameField ? (
                    <a
                      href="#"
                      onClick={e => {
                        e.preventDefault();
                        onNameClick(row);
                      }}
                      style={{ color: '#5794f2', textDecoration: 'none', cursor: 'pointer' }}
                    >
                      {row[col]}
                    </a>
                  ) : (
                    row[col]
                  )}
                </td>
              ))}
              {!actionsFirst && actionCols(row)}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

interface Props {
  onTabChange?: (tabId: string) => void;
}

export class Compliance extends PureComponent<Props, State> {
  state: State = {
    activeTab: 'policy-reports',
    policyReports: [],
    policies: [],
    rules: [],
    loading: true,
    error: null,
    searchQuery: '',
    visibleCount: PAGE_SIZE,
    detailType: null,
    detailRow: null,
    detailRows: [],
    detailLoading: false,
    detailError: null,
    pendingAttach: [],
    pendingDetachIds: [],
    attachOpen: false,
    attachOptions: [],
    attachSelected: null,
  };

  componentDidMount() {
    this.fetchAll();
  }

  async fetchAll() {
    try {
      const [policyReports, policies, rules] = await Promise.all([
        getBackendSrv().get('/api/configs/ncm/policy-reports'),
        getBackendSrv().get('/api/configs/ncm/policies'),
        getBackendSrv().get('/api/configs/ncm/rules'),
      ]);
      this.setState({ policyReports, policies, rules, loading: false });
    } catch (err) {
      this.setState({ error: 'Failed to load compliance data.', loading: false });
    }
  }

  async openDetail(type: 'report' | 'policy', row: Row) {
    const id = type === 'report' ? row['policy_report_id'] : row['policy_id'];
    const url =
      type === 'report' ? `/api/configs/ncm/policy-reports/${id}/policies` : `/api/configs/ncm/policies/${id}/rules`;

    this.setState({
      detailType: type,
      detailRow: row,
      detailRows: [],
      detailLoading: true,
      detailError: null,
      pendingAttach: [],
      pendingDetachIds: [],
      attachOpen: false,
      attachSelected: null,
    });

    try {
      const detailRows = await getBackendSrv().get(url);
      this.setState({ detailRows: detailRows || [], detailLoading: false });
    } catch (err) {
      this.setState({ detailError: 'Failed to load detail data.', detailLoading: false });
    }
  }

  closeDetail() {
    this.setState({
      detailType: null,
      detailRow: null,
      detailRows: [],
      pendingAttach: [],
      pendingDetachIds: [],
      attachOpen: false,
      attachSelected: null,
    });
  }

  getEffectiveDetailRows(): Row[] {
    const { detailType, detailRows, pendingAttach, pendingDetachIds } = this.state;
    const idField = DETAIL_ID_FIELD[detailType || 'report'];
    return [...detailRows, ...pendingAttach].filter(r => !pendingDetachIds.includes(r[idField]));
  }

  openAttach() {
    const { detailType } = this.state;
    const effective = this.getEffectiveDetailRows();
    const idField = DETAIL_ID_FIELD[detailType || 'report'];
    const attachedIds = new Set(effective.map(r => r[idField]));

    let options: Array<SelectableValue<string>> = [];
    if (detailType === 'report') {
      options = this.state.policies
        .filter(p => !attachedIds.has(p['policy_id']))
        .map(p => ({ label: p['policy_name'], value: p['policy_id'] }));
    } else {
      options = this.state.rules
        .filter(r => !attachedIds.has(r['rule_id']))
        .map(r => ({ label: r['rule_name'], value: r['rule_id'] }));
    }

    this.setState({ attachOpen: true, attachOptions: options, attachSelected: null });
  }

  confirmAttach() {
    const { detailType, attachSelected } = this.state;
    if (!attachSelected) {
      return;
    }
    let fullRow: Row | undefined;
    if (detailType === 'report') {
      fullRow = this.state.policies.find(p => p['policy_id'] === attachSelected.value);
    } else {
      fullRow = this.state.rules.find(r => r['rule_id'] === attachSelected.value);
    }
    if (!fullRow) {
      return;
    }
    this.setState(prev => ({
      pendingAttach: [...prev.pendingAttach, fullRow!],
      attachOpen: false,
      attachSelected: null,
    }));
  }

  queueDetach(row: Row) {
    const { detailType } = this.state;
    const idField = DETAIL_ID_FIELD[detailType || 'report'];
    const name = detailType === 'report' ? row['policy_name'] : row['rule_name'];

    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Remove',
      text: `Are you sure you want to remove "${name}"?`,
      yesText: 'Remove',
      icon: 'fa-warning',
      onConfirm: () => {
        const id = row[idField];
        this.setState(prev => ({
          pendingDetachIds: [...prev.pendingDetachIds, id],
          pendingAttach: prev.pendingAttach.filter(r => r[idField] !== id),
        }));
      },
    });
  }

  async saveDetailChanges() {
    const { detailType, detailRow, pendingAttach, pendingDetachIds } = this.state;
    if (!detailType || !detailRow) {
      return;
    }

    const parentId = detailType === 'report' ? detailRow['policy_report_id'] : detailRow['policy_id'];
    const attachUrl =
      detailType === 'report'
        ? `/api/configs/ncm/policy-reports/${parentId}/policies`
        : `/api/configs/ncm/policies/${parentId}/rules`;
    const detachBaseUrl =
      detailType === 'report'
        ? `/api/configs/ncm/policy-reports/${parentId}/policies`
        : `/api/configs/ncm/policies/${parentId}/rules`;
    const bodyKey = detailType === 'report' ? 'policy_id' : 'rule_id';

    this.setState({ detailLoading: true, detailError: null });
    try {
      await Promise.all([
        ...pendingAttach.map(r => getBackendSrv().post(attachUrl, { [bodyKey]: r[bodyKey] })),
        ...pendingDetachIds.map(id => getBackendSrv().delete(`${detachBaseUrl}/${id}`)),
      ]);
      this.setState({ pendingAttach: [], pendingDetachIds: [] });
      await this.openDetail(detailType, detailRow);
      await this.fetchAll();
    } catch (err) {
      this.setState({ detailError: 'Failed to save changes. Please try again.', detailLoading: false });
    }
  }

  confirmDeleteEntity(row: Row, tabDef: typeof TABS[0]) {
    const name = row[tabDef.nameField] || 'this record';
    appEvents.emit(CoreEvents.showConfirmModal, {
      title: 'Delete',
      text: `Are you sure you want to delete "${name}"?`,
      yesText: 'Delete',
      icon: 'fa-warning',
      onConfirm: async () => {
        try {
          await getBackendSrv().delete(`${tabDef.deleteApi}/${row[tabDef.idField]}`);
          await this.fetchAll();
        } catch (err) {
          this.setState({ error: 'Failed to delete. Please try again.' });
        }
      },
    });
  }

  getFilteredRows(): Row[] {
    const { activeTab, policyReports, policies, rules, searchQuery } = this.state;
    let rows: Row[] = [];
    switch (activeTab) {
      case 'policy-reports':
        rows = policyReports;
        break;
      case 'policies':
        rows = policies;
        break;
      case 'rules':
        rows = rules;
        break;
      default:
        return [];
    }
    if (!searchQuery) {
      return rows;
    }
    const regex = new RegExp(searchQuery, 'i');
    return rows.filter(row => Object.values(row).some(val => regex.test(val)));
  }

  renderDetail() {
    const {
      detailType,
      detailRow,
      detailLoading,
      detailError,
      attachOpen,
      attachOptions,
      attachSelected,
      pendingAttach,
      pendingDetachIds,
    } = this.state;
    if (!detailType || !detailRow) {
      return null;
    }

    const title = detailType === 'report' ? detailRow['policy_report_name'] : detailRow['policy_name'];
    const attachLabel = detailType === 'report' ? 'Attach Policy' : 'Attach Rule';
    const columns = DETAIL_COLUMNS[detailType];
    const idField = DETAIL_ID_FIELD[detailType];
    const editBase = DETAIL_EDIT_BASE[detailType];
    const effectiveRows = this.getEffectiveDetailRows();
    const hasPending = pendingAttach.length > 0 || pendingDetachIds.length > 0;

    return (
      <div style={{ marginTop: '16px' }}>
        <h5>{title}</h5>
        <p>
          {detailType === 'report' ? 'Associated Policies' : 'Associated Rules'}:{' '}
          <strong>{effectiveRows.length}</strong>
          {hasPending && (
            <span style={{ marginLeft: '8px', color: '#ff9900', fontSize: '12px' }}>(unsaved changes)</span>
          )}
        </p>

        {detailError && <p className="text-error">{detailError}</p>}
        {detailLoading && <p>Loading...</p>}
        {!detailLoading && (
          <DataTable
            rows={effectiveRows}
            columns={columns}
            actionsFirst={true}
            onDelete={row => this.queueDetach(row)}
            editHref={row => `${editBase}/${row[idField]}/edit`}
          />
        )}

        {attachOpen && (
          <div
            style={{ marginTop: '16px', padding: '12px', background: 'rgba(255,255,255,0.05)', borderRadius: '4px' }}
          >
            <div style={{ minWidth: '300px', marginBottom: '8px' }}>
              <Select
                options={attachOptions}
                value={attachSelected}
                onChange={val => this.setState({ attachSelected: val as SelectableValue<string> })}
                placeholder={detailType === 'report' ? 'Select a policy...' : 'Select a rule...'}
              />
            </div>
          </div>
        )}

        <div className="gf-form" style={{ marginTop: '16px' }}>
          <div className="gf-form-inline">
            {attachOpen ? (
              <>
                <div>
                  <button
                    className="btn btn-primary mr-1 width-8"
                    onClick={() => this.confirmAttach()}
                    disabled={!attachSelected}
                  >
                    Confirm
                  </button>
                </div>
                <span className="width-2" />
                <div>
                  <button
                    className="btn btn-secondary width-8"
                    onClick={() => this.setState({ attachOpen: false, attachSelected: null })}
                  >
                    Cancel
                  </button>
                </div>
              </>
            ) : (
              <div>
                <button className="btn btn-primary mr-1 width-10" onClick={() => this.openAttach()}>
                  {attachLabel}
                </button>
              </div>
            )}
            <span className="width-2" />
            <div>
              <button
                className="btn btn-primary mr-1 width-8"
                onClick={() => this.saveDetailChanges()}
                disabled={!hasPending || detailLoading}
              >
                Save
              </button>
            </div>
            <span className="width-3" />
            <LinkButton size="xs" onClick={() => this.closeDetail()} href="#">
              Back
            </LinkButton>
          </div>
        </div>
      </div>
    );
  }

  render() {
    const { activeTab, loading, error, searchQuery, visibleCount, detailType } = this.state;
    const activeTabDef = TABS.find(t => t.id === activeTab)!;
    const filteredRows = this.getFilteredRows();
    const visibleRows = filteredRows.slice(0, visibleCount);
    const hasMore = filteredRows.length > visibleCount;

    return (
      <div>
        <div style={{ display: 'flex', alignItems: 'center' }}>
          <div style={{ flex: 1 }}>
            <TabsBar>
              {TABS.map(tab => (
                <Tab
                  key={tab.id}
                  label={tab.label}
                  active={activeTab === tab.id}
                  onChangeTab={() => {
                    this.setState({
                      activeTab: tab.id,
                      searchQuery: '',
                      visibleCount: PAGE_SIZE,
                      detailType: null,
                      detailRow: null,
                    });
                    if (this.props.onTabChange) {
                      this.props.onTabChange(tab.id);
                    }
                  }}
                />
              ))}
            </TabsBar>
          </div>
          <LinkButton size="xs" icon="plus" href={activeTabDef.newUrl} style={{ marginBottom: '8px' }}>
            {activeTabDef.btnLabel}
          </LinkButton>
        </div>

        {detailType ? (
          this.renderDetail()
        ) : (
          <>
            <div style={{ marginBottom: '16px', marginTop: '16px' }}>
              <FilterInput
                labelClassName="gf-form--has-input-icon"
                inputClassName="gf-form-input"
                width={50}
                value={searchQuery}
                onChange={(val: string) => this.setState({ searchQuery: val, visibleCount: PAGE_SIZE })}
                placeholder={activeTabDef.placeholder}
              />
            </div>
            <TabContent>
              {loading && <p>Loading...</p>}
              {error && <p className="text-error">{error}</p>}
              {!loading && !error && (
                <DataTable
                  rows={visibleRows}
                  columns={activeTabDef.columns}
                  actionsFirst={true}
                  onDelete={row => this.confirmDeleteEntity(row, activeTabDef)}
                  editHref={row => `${activeTabDef.editBase}/${row[activeTabDef.idField]}/edit`}
                  onNameClick={
                    activeTab === 'policy-reports'
                      ? row => this.openDetail('report', row)
                      : activeTab === 'policies'
                      ? row => this.openDetail('policy', row)
                      : undefined
                  }
                  nameField={activeTab !== 'rules' ? activeTabDef.nameField : undefined}
                />
              )}
              {!loading && !error && hasMore && (
                <div style={{ textAlign: 'center', marginTop: '16px' }}>
                  <button
                    className="btn btn-secondary"
                    onClick={() => this.setState({ visibleCount: visibleCount + PAGE_SIZE })}
                  >
                    Load More ({filteredRows.length - visibleCount} remaining)
                  </button>
                </div>
              )}
            </TabContent>
          </>
        )}
      </div>
    );
  }
}
