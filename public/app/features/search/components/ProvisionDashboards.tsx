import React, { FC, memo, useEffect, useState } from 'react';
import { css } from 'emotion';
import { stylesFactory, useTheme, Spinner } from '@grafana/ui';
import { GrafanaTheme } from '@grafana/data';
import EmptyListCTA from 'app/core/components/EmptyListCTA/EmptyListCTA';
import { FolderDTO } from 'app/types';
import { useManageDashboards } from '../hooks/useManageDashboards';
import useProvisionDashboards from '../hooks/useProvisionDashboards';
import { SearchLayout } from '../types';
import { useSearchQuery } from '../hooks/useSearchQuery';
import { connectWithRouteParams, ConnectProps, DispatchProps } from '../connect';
import { ProvisionFolders } from './provision-dashboard/ProvisionFolders';
import { ProvisionChecked } from './provision-dashboard/provisionChecked';

export interface Props {
  folder?: FolderDTO;
}

const fetchData = async (): Promise<string> => {
  return new Promise(resolve => {
    setTimeout(() => resolve('Fetched Data'), 1000);
  });
};

export const ProvisionDashboards: FC<Props & ConnectProps & DispatchProps> = memo(
  ({ folder, params, updateLocation }) => {
    const folderId = folder?.id;
    const folderUid = folder?.uid;
    const theme = useTheme();
    const styles = getStyles(theme);
    const defaultLayout = folderId ? SearchLayout.List : SearchLayout.Folders;
    const queryParams = {
      skipRecent: true,
      skipStarred: true,
      folderIds: folderId ? [folderId] : [],
      layout: defaultLayout,
      ...params,
    };
    const {
      query,
      hasFilters,
      onTagFilterChange,
      onStarredFilterChange,
      onTagAdd,
      onSortChange,
      onLayoutChange,
    } = useSearchQuery(queryParams, updateLocation);

    const {
      loading,
      initialLoading,
      allChecked,
      hasEditPermissionInFolders,
      onToggleSection,
      onToggleChecked,
      onToggleAllChecked,
      noFolders,
    } = useManageDashboards(query, {}, folder);

    const { folders } = useProvisionDashboards(fetchData);
    const [results, setResults] = useState<any>(folders);

    useEffect(() => {
      if (folders) {
        setResults(folders);
      }
    }, [folders]);

    const [selectedDb, setSelectedDb] = useState({});

    if (initialLoading) {
      return <Spinner className={styles.spinner} />;
    }

    if (noFolders && !hasFilters) {
      return (
        <EmptyListCTA
          title="This folder doesn't have any dashboards yet"
          buttonIcon="plus"
          buttonTitle="Create Dashboard"
          buttonLink={`dashboard/new?folderId=${folderId}`}
          proTip="Add/move dashboards to your folder at ->"
          proTipLink="dashboards"
          proTipLinkTitle="Manage dashboards"
          proTipTarget=""
        />
      );
    }

    return (
      <div className={styles.container}>
        <div className={styles.results}>
          <ProvisionChecked
            allChecked={allChecked}
            onToggleAllChecked={onToggleAllChecked}
            onStarredFilterChange={onStarredFilterChange}
            onSortChange={onSortChange}
            onTagFilterChange={onTagFilterChange}
            query={query}
            hideLayout={!!folderUid}
            onLayoutChange={onLayoutChange}
            editable={hasEditPermissionInFolders}
            results={results}
            selectedDb={selectedDb}
          />
          <ProvisionFolders
            loading={loading}
            results={results}
            setResults={setResults}
            editable={hasEditPermissionInFolders}
            onTagSelected={onTagAdd}
            onToggleSection={onToggleSection}
            onToggleChecked={onToggleChecked}
            layout={query.layout}
            provision={true}
            selectedDb={selectedDb}
            setSelectedDb={setSelectedDb}
          />
        </div>
      </div>
    );
  }
);

export default connectWithRouteParams(ProvisionDashboards);

const getStyles = stylesFactory((theme: GrafanaTheme) => {
  return {
    container: css`
      height: 100%;
    `,
    results: css`
      display: flex;
      flex-direction: column;
      flex: 1;
      height: 100%;
      margin-top: ${theme.spacing.xl};
    `,
    spinner: css`
      display: flex;
      justify-content: center;
      align-items: center;
      min-height: 200px;
    `,
  };
});
