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

function replaceSectionIcons(content, language) {
  const icons = {
    features: '<svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="vertical-align: -3px; margin-right: .35rem;"><path d="m12 3 1.9 5.8L20 11l-6.1 2.2L12 19l-1.9-5.8L4 11l6.1-2.2L12 3Z"/><path d="m19 14 .9 2.1L22 17l-2.1.9L19 20l-.9-2.1L16 17l2.1-.9L19 14Z"/></svg>',
    improvements: '<svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="vertical-align: -3px; margin-right: .35rem;"><path d="M3 17h4l3-8 4 12 3-8h4"/><path d="M17 5h4v4"/></svg>'
  };

  const featureHeading = language === 'English' ? 'New features' : 'Novedades';
  const improvementHeading = language === 'English' ? 'Improvements' : 'Mejoras';

  // CHANGELOG.md includes emoji prefixes in these headings. Match and remove
  // them before inserting the documentation's inline SVG icons.
  return content
    .replace(
      new RegExp('^####\\\\s*(?:✨\\\\s*)?' + featureHeading + '\\\\s*$', 'gm'),
      '#### ' + icons.features + ' ' + featureHeading
    )
    .replace(
      new RegExp('^####\\\\s*(?:🚀\\\\s*)?' + improvementHeading + '\\\\s*$', 'gm'),
      '#### ' + icons.improvements + ' ' + improvementHeading
    );
}

function buildPage(language) {
  const releases = versionHeadings.map((heading, index) => {
    const blockStart = heading.index + heading[0].length;
    const blockEnd = versionHeadings[index + 1]?.index ?? changelog.length;
    const block = changelog.slice(blockStart, blockEnd);
    const releaseContent = extractLanguageSection(block, language);

    if (!releaseContent) return '';

    const date = heading[2]?.trim();
    const versionLabel = language === 'English' ? 'Version' : 'Versión';
    const releaseHeading = '## ' + versionLabel + ' ' + heading[1] +
      (date ? ' · ' + date : '');

    return releaseHeading + '\n\n' + replaceSectionIcons(releaseContent, language);
  }).filter(Boolean);

  const english = language === 'English';
  const title = english ? 'Release Notes' : 'Notas de versión';
  const description = english
    ? 'TelegramDL version history and release changelogs.'
    : 'Historial de versiones y cambios publicados de TelegramDL.';

  return '---\ntitle: ' + title + '\ndescription: ' + description +
    '\n---\n\n' + releases.join('\n\n---\n\n') + '\n';
}

await mkdir(dirname(spanishPath), { recursive: true });
await mkdir(dirname(englishPath), { recursive: true });
await writeFile(spanishPath, buildPage('Español'), 'utf8');
await writeFile(englishPath, buildPage('English'), 'utf8');

console.log('Generated release notes for ' + versionHeadings.length + ' version(s) from CHANGELOG.md');
