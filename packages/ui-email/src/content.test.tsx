import { describe, expect, it } from 'vitest';
import { type BrandProps, type Lang, type MailTemplate, renderMail, templates } from './index.ts';

/** Renders a template with some of its sample data replaced. */
function sample<P extends BrandProps>(template: MailTemplate<P>, lang: Lang, changes: Partial<P>) {
  return renderMail(template, { ...template.samples[lang], ...changes }, lang);
}

const summary = templates['weekly-summary'];
const review = templates['review-request'];
const failed = templates['run-failed'];
const invitation = templates['team-invitation'];
const deletion = templates['deletion-scheduled'];
const deleted = templates['team-deleted'];

describe.each(['en', 'fr'] as const)('counts in %s', (lang) => {
  it.each([0, 1])('reads correctly with %i', async (count) => {
    const mails = await Promise.all([
      sample(templates['export-ready'], lang, { areaCount: count, historyDays: count }),
      sample(deletion, lang, { days: count, connectionCount: count }),
      sample(deleted, lang, { areaCount: count }),
      sample(templates['login-code'], lang, { minutes: count }),
      sample(templates['sign-in-blocked'], lang, { attempts: count, minutes: count }),
      sample(summary, lang, { runs: count }),
      sample(templates['support-access-closed'], lang, { minutes: count, pageCount: count }),
      sample(templates['password-reset'], lang, { linkHours: count }),
    ]);
    // French treats 0 as singular, English as plural.
    const singular = count === 1 || lang === 'fr';
    const units = /\b(\d+) (minute|hour|day|run|attempt|page|heure|jour|exécution|essai)(s?)\b/g;
    for (const { subject, preview, text } of mails) {
      for (const [whole, number, , s] of `${subject}\n${preview}\n${text}`.matchAll(units)) {
        if (Number(number) === count) expect([whole, s]).toEqual([whole, singular ? '' : 's']);
      }
    }
  });

  it('does not speak of connections or AREA that do not exist', async () => {
    const [account, team] = await Promise.all([
      sample(deletion, lang, { connectionCount: 0 }),
      sample(deleted, lang, { areaCount: 0 }),
    ]);
    expect(account.text).not.toMatch(/connexion est|connexions sont|connections? (is|are)/);
    expect(team.text).toContain(lang === 'en' ? 'It had no AREA.' : 'Elle n’avait aucun AREA.');
  });

  it('keeps the count of a single AREA', async () => {
    const { text } = await sample(deleted, lang, { areaCount: 1 });
    expect(text).toContain('1 AREA');
  });
});

it('never rounds a success rate up to 100%', async () => {
  // The text only: the style sheet of the HTML has its own percentages.
  const { text } = await sample(summary, 'en', { successRate: 9999 / 10_000 });
  expect(text).toContain('99%');
  expect(text).not.toContain('100%');
});

it('says in words the status that an icon shows', async () => {
  const [week, beta] = await Promise.all([
    sample(summary, 'en', {}),
    sample(templates['beta-version'], 'fr', {}),
  ]);
  expect(week.text).toContain('Failed: Release announcement');
  expect(week.text).toContain('To reconnect: Twitch');
  expect(beta.text).toContain('Correctif : ');
});

it('keeps the line breaks of a quoted message, in HTML and in text', async () => {
  const { html, text } = await sample(review, 'en', { message: 'First line\nSecond\r\n\r\nLast' });
  expect(html).toMatch(/First line(<!-- -->)?<br\/>(<!-- -->)?Second/);
  expect(text).toContain('> First line\n> Second\n> \n> Last');
});

it('leaves out the rows and quotes that would be empty', async () => {
  const [run, invite] = await Promise.all([
    sample(failed, 'en', { done: [] }),
    sample(invitation, 'en', { message: '' }),
  ]);
  expect(run.text).not.toMatch(/^Done/m);
  expect(run.text).toContain('Not done');
  expect(invite.html).not.toContain('<blockquote');
});

it('cleans and caps the subject', async () => {
  const { subject } = await sample(invitation, 'en', {
    inviter: `\u202Eevil\u2066\u200F${'x'.repeat(500)}`,
  });
  expect(subject).not.toMatch(/[\u200E\u200F\u202A-\u202E\u2066-\u2069]/);
  expect(Array.from(subject)).toHaveLength(200);
  expect(subject.startsWith('evilx')).toBe(true);
});

it('has one title, the subject, and a 600px table for Outlook', async () => {
  const { html, subject } = await sample(invitation, 'en', {});
  expect(html.match(/<title>.*?<\/title>/g)).toEqual([`<title>${subject}</title>`]);
  expect(html).toContain('<!--[if mso]><table role="presentation" width="600"');
  expect(html).toContain('<!--[if mso]></td></tr></table><![endif]-->');
  expect(html).not.toContain('data-mso');
});

it('says in words what an icon shows, hidden without the help of a style sheet', async () => {
  const { html } = await sample(summary, 'en', {});
  expect(html).toMatch(/<span class="a-word" style="font-size:0;[^"]*">Failed: <\/span>/);
});

it('writes the dark backgrounds as gradients and Outlook.com rules', async () => {
  const { html } = await sample(templates.welcome, 'en', {});
  expect(html).toMatch(
    /\.a-card\{background-color:(#\w+)!important;background-image:linear-gradient\(\1,\1\)/,
  );
  expect(html).toContain('[data-ogsc] .a-ink{');
  // Without a substitute, Outlook for Windows would fall back to Times New Roman.
  expect(html).toContain("mso-font-alt:'Impact'");
});

it('takes the inbox preview given by the caller', async () => {
  const highlight = 'Gmail said no.';
  const [own, general] = await Promise.all([
    sample(failed, 'en', { highlight }),
    renderMail(failed, { ...failed.samples.en, highlight: undefined } as never, 'en'),
  ]);
  expect(own.preview).toBe(highlight);
  expect(general.preview).toBe('Gmail reported an error.');
});

it('shows the hosted logo, named where images are blocked, and refuses an unsafe address', async () => {
  const { html } = await sample(templates.welcome, 'en', {
    assetsUrl: 'https://app.example/',
  });
  expect(html).toMatch(
    /<img[^>]*src="https:\/\/app\.example\/brand\/area-ink\.png"[^>]*alt="AREA"/,
  );
  await expect(
    sample(templates.welcome, 'en', { assetsUrl: 'javascript:alert(1)' }),
  ).rejects.toThrow();
});
