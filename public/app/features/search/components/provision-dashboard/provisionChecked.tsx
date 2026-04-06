import React, { Dispatch, FC, SetStateAction } from 'react';
import { css } from 'emotion';
import { Button, stylesFactory, useTheme, HorizontalGroup } from '@grafana/ui';
import { GrafanaTheme, SelectableValue } from '@grafana/data';
import { DashboardQuery } from '../../types';
import { ActionRow } from '../ActionRow';
import { backendSrv } from 'app/core/services/backend_srv';

type onSelectChange = (value: SelectableValue) => void;

export interface Props {
  allChecked?: boolean;
  canDelete?: boolean;
  canMove?: boolean;
  hideLayout?: boolean;
  onLayoutChange: Dispatch<SetStateAction<string>>;
  onSortChange: onSelectChange;
  onStarredFilterChange: onSelectChange;
  onTagFilterChange: onSelectChange;
  onToggleAllChecked: () => void;
  query: DashboardQuery;
  editable?: boolean;
  results: any[];
  selectedDb: any;
}

export const ProvisionChecked: FC<Props> = ({
  hideLayout,
  onLayoutChange,
  onSortChange,
  onStarredFilterChange,
  onTagFilterChange,
  query,
  selectedDb,
}) => {
  const showActions = true;
  const theme = useTheme();
  const styles = getStyles(theme);

  const provisionDashboards = async () => {
    const folders: any = Object.keys(selectedDb).map(key => ({
      id: parseInt(key, 10),
      items: selectedDb[key],
    }));
    await backendSrv.post(`/api/dashboards/manage/move`, JSON.stringify({ folders }));
  };

  return (
    <div className={styles.wrapper}>
      {showActions ? (
        <HorizontalGroup spacing="md">
          <Button
            disabled={false}
            onClick={() => {
              provisionDashboards();
            }}
            icon="exchange-alt"
            variant="secondary"
          >
            Provision
          </Button>
        </HorizontalGroup>
      ) : (
        <ActionRow
          {...{
            hideLayout,
            onLayoutChange,
            onSortChange,
            onStarredFilterChange,
            onTagFilterChange,
            query,
          }}
          showStarredFilter
        />
      )}
    </div>
  );
};

const getStyles = stylesFactory((theme: GrafanaTheme) => {
  const { sm, md } = theme.spacing;
  return {
    wrapper: css`
      height: 35px;
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: ${sm};

      > label {
        height: 20px;
        margin: 0 ${md} 0 ${sm};
      }
    `,
  };
});
