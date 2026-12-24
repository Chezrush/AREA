import type { Locale } from './builder-data';
import { configured, type Graph, type Step } from './builder-model';

/** The AREAs of the boards. */
export function samples(locale: Locale) {
  const l = (fr: string, en: string) => (locale === 'fr' ? fr : en);
  const step = (id: string, op: string, values: Step['values'] = {}): Step => {
    const base = configured(id, op, locale);
    return { ...base, values: { ...base.values, ...values } };
  };
  const value = (ref: string) => ({ ref });
  const trigger = step('t', 'github.release');
  const discord = step('discord', 'discord.message', {
    message: [
      value('t.name'),
      l(' est disponible. Les détails : ', ' is out. Details: '),
      value('t.link'),
    ],
  });
  const mail = step('gmail', 'gmail.send', {
    to: l('testeurs@example.com', 'testers@example.com'),
    subject: [l('À tester : ', 'To test: '), value('t.name')],
    message: [
      l('Bonjour, la version ', 'Hi, version '),
      value('t.version'),
      l(' est en ligne. Ce qui change : ', ' is live. What’s new: '),
      value('t.notes'),
    ],
  });
  const event = step('calendar', 'calendar.event', {
    title: [l('Déploiement ', 'Deployment '), value('t.version')],
  });
  const task = step('todo', 'todo.task', { task: [l('Vérifier la prod', 'Check production')] });
  const request = step('webhook', 'webhook.request', { url: 'https://example.com/deploy' });
  const preversion = step('pre', 'discord.message', {
    channel: '#general',
    message: [value('t.name')],
  });

  const release: Graph = {
    name: l('Publication d’une release', 'Release announcement'),
    trigger,
    condition: { ref: 't.prerelease', op: 'eq', value: 'no' },
    yes: [discord, mail, event, task],
    no: [],
  };
  const mailWithoutRecipient = { ...mail, values: { ...mail.values, to: '' } };
  return {
    release,
    /** The mail has no recipient yet: saving is refused. */
    incomplete: { ...release, yes: [discord, mailWithoutRecipient, event, task] },
    short: { ...release, yes: [discord, mail] },
    long: { ...release, yes: [discord, mail, event, task, request], no: [preversion] },
    noCondition: { ...release, condition: null, yes: [discord] },
    music: {
      name: l('Mon artiste du moment', 'My artist of the moment'),
      trigger: step('t', 'spotify.artist'),
      condition: null,
      yes: [step('discord', 'discord.message', { message: [value('t.track')] })],
      no: [],
    } satisfies Graph,
    empty: { name: l('Nouvel AREA', 'New AREA'), trigger: null, condition: null, yes: [], no: [] },
  };
}
