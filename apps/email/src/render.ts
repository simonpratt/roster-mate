import { render } from '@react-email/render';
import { createElement, type ComponentType } from 'react';
import { fileURLToPath } from 'node:url';
import { ChangesEmail } from './ChangesEmail.tsx';
import { RosterEmail } from './RosterEmail.tsx';

/** An email and where its rendered template is committed, embedded by apps/server/internal/mail. */
export type Template = { component: ComponentType; path: string };

const pathOf = (file: string) => fileURLToPath(new URL(`../../server/internal/mail/templates/${file}`, import.meta.url));

export const rosterTemplate: Template = { component: RosterEmail, path: pathOf('roster.html.tmpl') };
export const changesTemplate: Template = { component: ChangesEmail, path: pathOf('changes.html.tmpl') };

/** An email as a Go html/template: its markup, with the template actions as text. */
export async function renderTemplate({ component }: Template): Promise<string> {
  const html = await render(createElement(component), { pretty: false });
  return html + '\n';
}
