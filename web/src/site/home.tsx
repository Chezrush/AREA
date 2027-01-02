import { Heading, PointList, TemplateCard, Text } from '@area/ui';
import { Info, Plus } from 'lucide-react';
import { ServiceMark } from '@/features/services/ServiceMark';
import type { Language } from '@/i18n/i18n';
import { connectedServices, type Service, servicesOf, templates } from './catalogue';
import { itemList } from './data';
import {
  BuildScene,
  demoTemplate,
  LinkScene,
  NightScene,
  RunScene,
  SentenceScene,
  StepsSwitch,
} from './HomeStory';
import { ServiceChain } from './ServiceChain';
import { SiteLayout } from './SiteLayout';
import { type SitePage, texts } from './site';

/** The official templates, one category after the other. */
const examples = [...templates.values()].sort((a, b) => a.category.localeCompare(b.category));

/** The home page: what AREA is, for someone who has never heard of it. */
export const home: SitePage = {
  path: '',
  title: { en: texts.en.home.title, fr: texts.fr.home.title },
  description: { en: texts.en.home.description, fr: texts.fr.home.description },
  image: '/og/default.png',
  imageAlt: { en: texts.en.imageAlt, fr: texts.fr.imageAlt },
  data: (language) => {
    const { how, services, examples: shown, faq } = texts[language].home;
    return {
      '@type': ['WebPage', 'FAQPage'],
      mainEntity: faq.items.map(({ question, answer }) => ({
        '@type': 'Question',
        name: question,
        acceptedAnswer: { '@type': 'Answer', text: answer },
      })),
      hasPart: {
        '@type': 'HowTo',
        name: how.title,
        step: how.steps.map(({ title, body }, index) => ({
          '@type': 'HowToStep',
          position: index + 1,
          name: title,
          text: body,
        })),
      },
      mentions: [
        itemList(
          services.title,
          connectedServices.map(({ name }) => ({ name: name[language] })),
        ),
        itemList(
          shown.title,
          examples.map(({ name, summary }) => ({
            name: name[language],
            description: summary[language],
          })),
        ),
      ],
    };
  },
  markdown: (language) => {
    const { intro, demo, how, runs, services, examples: shown, faq } = texts[language].home;
    // French puts a space before a colon and a semicolon.
    const space = language === 'fr' ? '\u00a0' : '';
    const colon = `${space}:`;
    const does = (title: string, items: Service['actions'] = []) =>
      items.length === 0
        ? []
        : [
            `- ${title}${colon} ${items.map(({ description }) => description[language]).join(`${space}; `)}`,
          ];
    return [
      intro,
      `${demo.intro} **${demoTemplate.name[language]}**. ${demoTemplate.summary[language]} ${demo.passes}`,
      `### ${how.title}`,
      how.steps
        .map(({ title, body }, index) => `${index + 1}. **${title}**${colon} ${body}`)
        .join('\n'),
      `### ${runs.title}`,
      runs.server,
      runs.history,
      runs.android,
      `### ${services.title}`,
      services.intro,
      services.limit,
      ...connectedServices.flatMap(({ name, actions, reactions }) => [
        `#### ${name[language]}`,
        [...does(services.actions, actions), ...does(services.reactions, reactions)].join('\n'),
      ]),
      `### ${shown.title}`,
      examples
        .map(({ name, summary }) => `- **${name[language]}**${colon} ${summary[language]}`)
        .join('\n'),
      `### ${faq.title}`,
      ...faq.items.flatMap(({ question, answer }) => [`#### ${question}`, answer]),
    ].join('\n\n');
  },
  Body: HomePage,
};

function HomePage({ language }: { language: Language }) {
  const t = texts[language].home;

  return (
    <SiteLayout page={home} language={language}>
      {/* Each scene slides over the one before it. The empty parts are the scroll that plays a scene. */}
      <div className="site-story">
        <SentenceScene language={language} />
        <RunScene language={language} />
        <div className="site-hold-run" />
        {/* Not on the scene: it stays in place, so a link to it would not move the page. */}
        <div id="how" />
        <BuildScene language={language} />
        <div className="site-hold-build" />
        <NightScene language={language} />
        <StepsSwitch language={language} />
      </div>

      <div className="site-sheet flex flex-col gap-9">
        <section id="services" className="site-part site-frame flex flex-col gap-6">
          <div className="flex flex-wrap items-end justify-between gap-x-7 gap-y-4">
            <h2 className="site-title">{t.services.title}</h2>
            <div className="flex max-w-[32rem] flex-col gap-2">
              <Text>{t.services.intro}</Text>
              <Text icon={Info}>{t.services.limit}</Text>
            </div>
          </div>
          <ul>
            {connectedServices.map(({ id, name, actions = [], reactions = [] }) => (
              <li
                key={id}
                className="grid gap-x-6 gap-y-5 border-t border-line py-6 md:grid-cols-2 lg:grid-cols-[1.2fr_1fr_1fr]"
              >
                <div className="flex items-center gap-4 self-start md:col-span-2 lg:col-span-1">
                  <span className="site-service-mark">
                    <ServiceMark serviceId={id} name={name[language]} size="hero" />
                  </span>
                  <h3 className="site-service-name">{name[language]}</h3>
                </div>
                <Does title={t.services.actions} items={actions} language={language} />
                <Does title={t.services.reactions} items={reactions} language={language} />
              </li>
            ))}
          </ul>
        </section>

        <section id="examples" className="site-part flex flex-col gap-6">
          <div className="site-frame">
            <h2 className="site-title">{t.examples.title}</h2>
            <p className="mt-4 type-body">{t.examples.intro}</p>
          </div>
          {/* It scrolls on its own: the keyboard must reach it. */}
          <section
            aria-label={t.examples.title}
            // biome-ignore lint/a11y/noNoninteractiveTabindex: a part that scrolls is focusable (WCAG 2.1.1).
            tabIndex={0}
            className="site-strip"
          >
            <ul className="site-strip-list">
              {examples.map((template) => (
                <li key={template.name.en} className="grid">
                  <TemplateCard
                    size="lg"
                    name={template.name[language]}
                    description={template.summary[language]}
                    tone={template.color}
                    chain={<ServiceChain services={servicesOf(template)} language={language} />}
                  />
                </li>
              ))}
            </ul>
          </section>
        </section>

        <section
          id="questions"
          className="site-part site-frame grid gap-x-8 gap-y-6 lg:grid-cols-[1fr_1.4fr]"
        >
          <h2 className="site-title lg:sticky lg:top-6 lg:self-start">{t.faq.title}</h2>
          <div>
            {t.faq.items.map(({ question, answer }) => (
              <details key={question} className="site-question border-t border-line">
                <summary className="flex min-h-target cursor-pointer items-center justify-between gap-5 rounded-chip py-5">
                  <Heading level={3} size="subtitle">
                    {question}
                  </Heading>
                  <Plus aria-hidden="true" className="size-[1.5rem] shrink-0" />
                </summary>
                <p className="max-w-[60ch] pb-5 type-body">{answer}</p>
              </details>
            ))}
          </div>
        </section>
      </div>

      <LinkScene language={language} />
    </SiteLayout>
  );
}

/** What a service can do. Nothing when it has no such component. */
function Does({
  title,
  items,
  language,
}: {
  title: string;
  items: NonNullable<Service['actions']>;
  language: Language;
}) {
  if (items.length === 0) return null;
  const points = items.map(({ id, description }) => ({ id, text: description[language] }));
  return <PointList title={title} titleLevel={4} points={points} />;
}
