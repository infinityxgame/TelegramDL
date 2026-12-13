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
    features: '<span class="release-section-icon" aria-hidden="true">✧</span>',
    improvements: '<span class="release-section-icon" aria-hidden="true">🚀</span>'
  };

  const featureHeading = language === 'English' ? 'New features' : 'Novedades';
  const improvementHeading = language === 'English' ? 'Improvements' : 'Mejoras';

  // CHANGELOG.md includes emoji prefixes in these headings. Match and remove
  // them before inserting the documentation's inline SVG icons.
  return content
    .replace(
      new RegExp('^####\\s*(?:✨\\s*)?' + featureHeading + '\\s*$', 'gm'),
      '#### ' + icons.features + ' ' + featureHeading
    )
    .replace(
      new RegExp('^####\\s*(?:🚀\\s*)?' + improvementHeading + '\\s*$', 'gm'),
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
