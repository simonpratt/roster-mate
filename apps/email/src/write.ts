import { writeFile } from 'node:fs/promises';
import { changesTemplate, renderTemplate, rosterTemplate } from './render.ts';

for (const template of [rosterTemplate, changesTemplate]) {
  await writeFile(template.path, await renderTemplate(template));
  console.log(`wrote ${template.path}`);
}
