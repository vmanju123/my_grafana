import React, { FC, useCallback } from 'react';
import { css, cx } from 'emotion';
import { GrafanaTheme } from '@grafana/data';
import { Icon, Spinner, stylesFactory, useTheme } from '@grafana/ui';
import { DashboardSection } from '../../types';
import { SearchCheckbox } from '../SearchCheckbox';
import { getSectionIcon } from '../../utils';

interface ProvisionSectionHeaderProps {
  editable?: boolean;
  onSectionClick: (section: DashboardSection) => void;
  setResults?: any;
  section: any;
  results: any;
  selectedDb: any;
  setSelectedDb?: any;
}

export const ProvisionSectionHeader: FC<ProvisionSectionHeaderProps> = ({
  section,
  onSectionClick,
  setResults,
  editable = false,
  results,
  selectedDb,
  setSelectedDb,
}) => {
  const theme = useTheme();
  const styles = getSectionHeaderStyles(theme, section.selected, editable);
  const setSectionExpanded = () => {
    setResults((results: any[]) =>
      results.map((db: { id: any }) => (db.id === section.id ? { ...section, expanded: !section.expanded } : db))
    );
  };

  const onSectionExpand = () => {
    setSectionExpanded();
    onSectionClick(section);
  };

  const onSectionChecked = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      e.stopPropagation();
      let selectedFolder: { id?: any; checked?: boolean } = {};
      if (setResults) {
        setResults((results: any[]) =>
          results.map(result => {
            if (result.id === section.id) {
              selectedFolder = {
                ...result,
                checked: !section.checked,
                items: result.items.map((item: { checked: any }) => ({ ...item, checked: !section.checked })),
              };
              const key = selectedFolder.id;
              if (selectedDb.length === 0 && selectedFolder?.checked === true) {
                setSelectedDb({ [key]: { ...selectedFolder } });
              } else if (selectedFolder?.checked === false && selectedDb.hasOwnProperty(key)) {
                delete selectedDb[key];
                setSelectedDb(selectedDb);
              } else if (selectedFolder.checked === true) {
                setSelectedDb({ ...selectedDb, [key]: { ...selectedFolder } });
              }
              return selectedFolder;
            }
            return result;
          })
        );
      }
    },
    [section, results, selectedDb]
  );

  return (
    <div
      className={styles.wrapper}
      onClick={onSectionExpand}
      aria-label={section.expanded ? `Collapse folder ${section.id}` : `Expand folder ${section.id}`}
    >
      <SearchCheckbox editable={editable} checked={section.checked} onClick={onSectionChecked} />

      <div className={styles.icon}>
        <Icon name={getSectionIcon(section)} />
      </div>

      <div className={styles.text}>{section.title}</div>

      {section.itemsFetching ? <Spinner /> : <Icon name={section.expanded ? 'angle-down' : 'angle-right'} />}
    </div>
  );
};

const getSectionHeaderStyles = stylesFactory((theme: GrafanaTheme, selected = false, editable: boolean) => {
  const { sm } = theme.spacing;
  return {
    wrapper: cx(
      css`
        display: flex;
        align-items: center;
        font-size: ${theme.typography.size.base};
        padding: 12px;
        color: ${theme.colors.textWeak};

        &:hover,
        &.selected {
          color: ${theme.colors.text};
        }

        &:hover {
          a {
            opacity: 1;
          }
        }
      `,
      'pointer',
      { selected }
    ),
    icon: css`
      padding: 0 ${sm} 0 ${editable ? 0 : sm};
    `,
    text: css`
      flex-grow: 1;
      line-height: 24px;
    `,
    link: css`
      padding: 2px 10px 0;
      color: ${theme.colors.textWeak};
      opacity: 0;
      transition: opacity 150ms ease-in-out;
    `,
    separator: css`
      margin-right: 6px;
    `,
  };
});
