import { readFile, writeFile, mkdir } from 'node:fs/promises';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const scriptDir = dirname(fileURLToPath(import.meta.url));
const docsDir = resolve(scriptDir, '..');
const repositoryRoot = resolve(docsDir, '..');
const changelogPath = resolve(repositoryRoot, 'CHANGELOG.md');
const spanishPath = resolve(docsDir, 'src/content/docs/release-notes.md');
const englishPath = resolve(docsDir, 'src/content/docs/en/release-notes.md');

const changelog = await readFile(changelogPath, 'utf8');
const versionHeadings = [...changelog.matchAll(/^## \[([^\]]+)\](?:\s+-\s+(.+))?\s*$/gm)];

if (versionHeadings.length === 0) {
  throw new Error('No version entries were found in CHANGELOG.md');
}

function extractLanguageSection(block, language) {
  const heading = new RegExp('^### ' + language + '\\s*$', 'm').exec(block);
  if (!heading) return '';

  const contentStart = heading.index + heading[0].length;
  const nextHeading = /^### .+$/gm;
  nextHeading.lastIndex = contentStart;
  const next = nextHeading.exec(block);
  return block.slice(contentStart, next ? next.index : block.length).trim();
}

function buildPage(language) {
  const releases = versionHeadings.map((heading, index) => {
    const blockStart = heading.index + heading[0].length;
    const blockEnd = versionHeadings[index + 1]?.index ?? changelog.length;
    const block = changelog.slice(blockStart, blockEnd);
    const content = extractLanguageSection(block, language);

    if (!content) return '';

    const date = heading[2]?.trim();
    const versionLabel = language === 'English' ? 'Version' : 'Versión';
    return '## ' + versionLabel + ' ' + heading[1] + (date ? ' · ' + date : '') + '\n\n' + content;
  }).filter(Boolean);

  const english = language === 'English';
  const title = english ? 'Release Notes' : 'Notas de versión';
  const description = english
    ? 'TelegramDL version history and release changelogs.'
    : 'Historial de versiones y cambios publicados de TelegramDL.';
  const intro = english
    ? 'This page lists the changes included in each TelegramDL release, from newest to oldest.'
    : 'Esta página reúne los cambios incluidos en cada versión de TelegramDL, desde la más reciente hasta la más antigua.';

  return '---\ntitle: ' + title + '\ndescription: ' + description + '\n---\n\n' +
    intro + '\n\n' + releases.join('\n\n---\n\n') + '\n';
}

await mkdir(dirname(spanishPath), { recursive: true });
await mkdir(dirname(englishPath), { recursive: true });
await writeFile(spanishPath, buildPage('Español'), 'utf8');
await writeFile(englishPath, buildPage('English'), 'utf8');

console.log('Generated release notes for ' + versionHeadings.length + ' version(s) from CHANGELOG.md');
