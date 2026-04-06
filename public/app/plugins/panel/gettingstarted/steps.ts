import { getBackendSrv } from 'app/core/services/backend_srv';
import store from 'app/core/store';
import { SetupStep } from './types';

const step1TutorialTitle = 'Enterprise360 fundamentals';
const step2TutorialTitle = 'Create users and teams';
const keyPrefix = 'getting.started.';
const step1Key = `${keyPrefix}${step1TutorialTitle
  .replace(' ', '-')
  .trim()
  .toLowerCase()}`;
const step2Key = `${keyPrefix}${step2TutorialTitle
  .replace(' ', '-')
  .trim()
  .toLowerCase()}`;

export const getSteps = (): SetupStep[] => [
  {
    heading: 'Welcome to Enterprise360',
    subheading: 'Getting Started with your Enterprise360 installation.',
    title: 'Basic',
    info: 'The steps below will guide you to quickly finish setting up your Enterprise360 installation.',
    done: false,
    cards: [
      {
        type: 'tutorial',
        heading: 'Dashboards & Datasources',
        title: step1TutorialTitle,
        info:
          'Your Enterprise360 comes with pre provisoned Dashboards and Datasources. Explore “Data source” and “Dashboards” to the right.',
        href: 'https://docs.thoughtdata.com',
        icon: 'apps',
        check: () => Promise.resolve(store.get(step1Key)),
        key: step1Key,
        done: false,
      },
      {
        type: 'docs',
        heading: 'dashboards',
        title: 'Create your custom dashboards',
        icon: 'apps',
        href: 'dashboard/new',
        learnHref: 'https://docs.thoughtdata.com',
        check: async () => {
          const result = await getBackendSrv().search({ limit: 1 });
          return result.length > 0;
        },
        done: false,
      },
    ],
  },
  {
    heading: 'Setup complete!',
    subheading:
      'All necessary steps to use Enterprise360 are done. You can make Enterprise Dashboard as your Home Dashboard, Launch Enterprise Dashboard mark it as favorite on top left, on bottom right admin preferences make it as home dashboard.',
    title: 'Advanced',
    info: ' Manage your users and teams. These steps are optional',
    done: false,
    cards: [
      {
        type: 'tutorial',
        heading: 'Users',
        title: 'Create users and teams',
        info: 'Learn to organize your users in teams and manage resource access and roles.',
        href: 'https://docs.thoughtdata.com',
        icon: 'users-alt',
        key: step2Key,
        check: () => Promise.resolve(store.get(step2Key)),
        done: false,
      },
    ],
  },
];
