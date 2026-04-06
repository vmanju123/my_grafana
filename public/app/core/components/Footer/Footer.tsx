import React, { FC } from 'react';
import { Icon, IconName } from '@grafana/ui';

export interface FooterLink {
  text: string;
  icon?: string;
  url?: string;
  target?: string;
}

export let getFooterLinks = (): FooterLink[] => {
  return [
    {
      text: 'Documentation',
      icon: 'document-layout-left',
      url: 'https://docs.thoughtdata.com/',
    },
    {
      text: 'Support',
      icon: 'question-circle',
      url: 'https://www.thoughtdata.com/customer-support',
      target: '_blank',
    },
    {
      text: 'Licensing',
      icon: 'comments-alt',
      url: 'https://www.thoughtdata.com/customer-support',
      target: '_blank',
    },
  ];
};

export function setFooterLinksFn(fn: typeof getFooterLinks) {
  getFooterLinks = fn;
}

export const Footer: FC = React.memo(() => {
  const links = getFooterLinks();

  return (
    <footer className="footer">
      <div className="text-center">
        <ul>
          {links.map(link => (
            <li key={link.text}>
              <a href={link.url} target={link.target} rel="noopener">
                <Icon name={link.icon as IconName} /> {link.text}
              </a>
            </li>
          ))}
        </ul>
      </div>
    </footer>
  );
});
