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
    improvements: '<svg class="release-section-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6.05 11A22 22 0 0 1 12 15z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/><circle cx="16" cy="8" r="2"/></svg>'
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
