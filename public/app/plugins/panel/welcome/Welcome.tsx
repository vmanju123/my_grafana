import React, { FC } from 'react';
import { css } from 'emotion';
import { GrafanaTheme } from '@grafana/data';
import { stylesFactory, useTheme } from '@grafana/ui';
import lightBackground from './img/background_light.svg';

const helpOptions = [
  { value: 0, label: 'Documentation', href: 'https://docs.thoughtdata.com/' },
  { value: 1, label: 'Support', href: 'https://www.thoughtdata.com/customer-support' },
];

export const WelcomeBanner: FC = () => {
  const styles = getStyles(useTheme());

  return (
    <div className={styles.container}>
      <img
        style={{ height: '36%', marginTop: '2%' }}
        src={''}
        // src={'public/app/plugins/panel/welcome/img/td-logo-white.png'}
      ></img>
      <div className={styles.containerbody}>
        <h1 className={styles.title}>Welcome to Enterprise360</h1>
        <div className={styles.help}>
          <h3 className={styles.helpText}>Need help?</h3>
          <div className={styles.helpLinks}>
            {helpOptions.map((option, index) => {
              return (
                <a
                  key={`${option.label}-${index}`}
                  className={styles.helpLink}
                  href={`${option.href}?utm_source=es360_gettingstarted`}
                >
                  {option.label}
                </a>
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
};

const getStyles = stylesFactory((theme: GrafanaTheme) => {
  const backgroundImage = theme.isDark ? 'public/img/login_background_dark.svg' : lightBackground;

  return {
    container: css`
      display: block;
      background: url(${backgroundImage}) no-repeat;
      background-size: cover;
      height: 100%;
      align-items: center;
      padding: 0 16px;
      justify-content: space-between;
      padding: 0 ${theme.spacing.lg};

      @media only screen and (max-width: ${theme.breakpoints.lg}) {
        background-position: 0px;
        flex-direction: column;
        align-items: flex-start;
        justify-content: center;
      }

      @media only screen and (max-width: ${theme.breakpoints.sm}) {
        padding: 0 ${theme.spacing.sm};
      }
    `,
    containerbody: css`
      display: flex;
      height: 33%;
      align-items: center;
      justify-content: space-between;
      margin-left: 1%;
    `,
    title: css`
      margin-bottom: 0;

      @media only screen and (max-width: ${theme.breakpoints.lg}) {
        margin-bottom: ${theme.spacing.sm};
      }

      @media only screen and (max-width: ${theme.breakpoints.md}) {
        font-size: ${theme.typography.heading.h2};
      }
      @media only screen and (max-width: ${theme.breakpoints.sm}) {
        font-size: ${theme.typography.heading.h3};
      }
      font-size: 150%;
    `,
    help: css`
      display: flex;
      align-items: baseline;
    `,
    helpText: css`
      margin-right: ${theme.spacing.md};
      margin-bottom: 0;

      @media only screen and (max-width: ${theme.breakpoints.md}) {
        font-size: ${theme.typography.heading.h4};
      }

      @media only screen and (max-width: ${theme.breakpoints.sm}) {
        display: none;
      }
      font-size: 150%;
    `,
    helpLinks: css`
      display: flex;
      flex-wrap: wrap;
    `,
    helpLink: css`
      margin-right: ${theme.spacing.md};
      text-decoration: underline;
      text-wrap: no-wrap;

      @media only screen and (max-width: ${theme.breakpoints.sm}) {
        margin-right: 8px;
      }
      font-size: 150%;
    `,
  };
});
