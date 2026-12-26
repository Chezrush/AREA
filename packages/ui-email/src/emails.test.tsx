import { describe, expect, it } from 'vitest';
import { brandAssets } from '../scripts/assets.ts';
import { type BrandProps, type Lang, type MailTemplate, renderMail, templates } from './index.ts';

const languages: readonly Lang[] = ['en', 'fr'];
// Each template pairs its own samples: the union of the templates cannot express it.
const all = Object.entries(templates) as unknown as [string, MailTemplate<BrandProps>][];

const served = new Set(
  (await brandAssets()).map(({ name }) => `https://area.example/brand/${name}`),
);

describe.each(all)('%s', (_name, template) => {
  it.each(languages)('renders a complete, self-contained email in %s', async (lang) => {
    const { subject, preview, html, text } = await renderMail(
      template,
      template.samples[lang],
      lang,
    );

    for (const value of [subject, preview, text]) {
      expect(value).not.toMatch(/\{\w*\}|\*\*|undefined|NaN|\[object/);
      expect(value.trim()).not.toBe('');
    }
    expect(html).toContain(`lang="${lang}"`);
    expect(html.match(/<h1/g)).toHaveLength(1);
    expect(html.match(/<title/g)).toHaveLength(1);
    // Gmail and Outlook drop inline SVG, and nothing else than our own files is loaded.
    expect(html).not.toMatch(/<svg|<link[^>]*stylesheet|<script|@import/);
    const fonts = [...html.matchAll(/url\("([^"]*)"\)/g)].map((font) => font[1]);
    expect(fonts).toEqual(['https://area.example/brand/poster.ttf']);
    // Every image is one the web client serves.
    const images = [...html.matchAll(/<img[^>]*src="([^"]*)"/g)].map((image) => image[1] ?? '');
    expect(images).toContain('https://area.example/brand/area-ink.png');
    expect(images.filter((image) => !served.has(image))).toEqual([]);
    // Gmail cuts a message above 102 kB.
    expect(Buffer.byteLength(html)).toBeLessThan(102_000);
    expect(text).toContain(template.samples[lang].address);
    for (const [, href] of html.matchAll(/<a[^>]*href="([^"]+)"/g)) {
      // The plain text form of a mail address drops its scheme.
      expect(text).toContain(href?.replace(/^mailto:/, '').replaceAll('&amp;', '&'));
    }
  });

  it('writes each language differently', async () => {
    const [en, fr] = await Promise.all(
      languages.map((lang) => renderMail(template, template.samples[lang], lang)),
    );
    expect(en?.subject).not.toBe(fr?.subject);
  });
});

it('covers the 35 emails of the design', () => {
  expect(all).toHaveLength(35);
});
