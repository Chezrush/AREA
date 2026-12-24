import { render } from 'react-email';
import { describe, expect, it } from 'vitest';
import { renderMail, teamInvitation, templates, toLang } from './index.ts';

const invitation = teamInvitation.samples.en;

describe('user data', () => {
  it('is escaped, and never becomes markup, bold or a link', async () => {
    const hostile = '<script>alert(1)</script> **bold** [link] {team}';
    const { html, text } = await renderMail(
      teamInvitation,
      { ...invitation, inviter: hostile, message: '<img src=x>' },
      'en',
    );

    expect(html).not.toContain('<script');
    expect(html).not.toContain('<img src=x');
    expect(html).toContain('&lt;script&gt;');
    expect(text).toContain('**bold** [link] {team}');
  });

  it('cannot add a line to the subject', async () => {
    const { subject } = await renderMail(
      teamInvitation,
      { ...invitation, inviter: 'Eve\r\nBcc: someone@example.com' },
      'en',
    );
    expect(subject).not.toMatch(/[\r\n]/);
  });
});

describe('links', () => {
  it.each(['javascript:alert(1)', 'data:text/html,x', '/relative', ''])(
    'refuses %j',
    async (invitationUrl) => {
      await expect(
        renderMail(teamInvitation, { ...invitation, invitationUrl }, 'en'),
      ).rejects.toThrow('absolute http, https or mailto');
    },
  );

  it('does not repeat a refused address, which may hold a token', async () => {
    const invitationUrl = 'ftp://area.example/?token=secret';
    await expect(
      renderMail(teamInvitation, { ...invitation, invitationUrl }, 'en'),
    ).rejects.toThrow(/^(?!.*secret)/);
  });

  it('are only the ones given in the properties', async () => {
    const { html } = await renderMail(teamInvitation, invitation, 'en');
    const links = [...html.matchAll(/href="([^"]+)"/g)].map(([, href]) => href);
    expect(links).toEqual([invitation.invitationUrl]);
  });
});

describe('plain text', () => {
  it('keeps the data box as labelled rows', async () => {
    const { text } = await renderMail(
      templates['new-sign-in'],
      templates['new-sign-in'].samples.en,
      'en',
    );
    expect(text).toMatch(/Device +Chrome 131 on macOS/);
  });
});

describe('content', () => {
  it('uses the singular for one', async () => {
    const template = templates['invitation-accepted'];
    const { text } = await renderMail(template, { ...template.samples.en, memberCount: 1 }, 'en');
    expect(text).toContain('now has 1 member.');
  });

  it('leaves out the blocks that have no value', async () => {
    const { message: _message, ...without } = invitation;
    const { html } = await renderMail(teamInvitation, without, 'en');
    expect(html).not.toContain('<blockquote');
  });

  it('loads the poster font only from the address given', async () => {
    const posterFontUrl = 'https://area.example/poster.woff2';
    const { html } = await renderMail(teamInvitation, { ...invitation, posterFontUrl }, 'en');
    expect(html).toContain(`url("${posterFontUrl}")`);
  });

  it('can be previewed as a component with its preview properties', async () => {
    await expect(render(teamInvitation(teamInvitation.PreviewProps))).resolves.toContain(
      'Studio Léa',
    );
  });
});

it.each([
  ['fr-FR', 'fr'],
  ['FR', 'fr'],
  ['en-GB', 'en'],
  ['de', 'en'],
  ['', 'en'],
])('reads the language of %j as %s', (locale, lang) => {
  expect(toLang(locale)).toBe(lang);
});
