import { readFile } from 'node:fs/promises';
import { expect, test } from 'vitest';
import { changesTemplate, renderTemplate, rosterTemplate } from './render.ts';

test.each([
  ['RosterEmail', rosterTemplate],
  ['ChangesEmail', changesTemplate],
])('the committed Go template is the rendered %s', async (_, template) => {
  const committed = await readFile(template.path, 'utf8');
  const rendered = await renderTemplate(template);
  expect(rendered === committed, `${template.path} is stale: run \`pnpm --filter ./apps/email render\``).toBe(true);
});

test.each([
  ['roster', rosterTemplate, ['.Subject', '.Preheader', '.Range', '.Summary', 'range .Weeks', '.Title', 'range .Rows',
    '.Date', '.Code', '.Label', '.ChipBg', '.ChipFg', '.ChipLine', '.LabelFg', '.LabelWeight', '.DateFg', '.RowBg', '.RowLine']],
  ['changes', changesTemplate, ['.Subject', '.Preheader', '.Heading', 'range .Rows', '.Date', '.Label', '.RowLine',
    '.FromCode', '.FromBg', '.FromFg', '.FromLine', '.ToCode', '.ToBg', '.ToFg', '.ToLine']],
])('the %s template carries every action the Go view fills', async (_, template, actions) => {
  const html = await renderTemplate(template);
  for (const action of actions) expect(html).toContain(`{{${action}}}`);
  expect(html).toContain('<meta name="color-scheme" content="light"');
});
