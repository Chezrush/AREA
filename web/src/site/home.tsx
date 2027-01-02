import {
  Button,
  CardGrid,
  Heading,
  PointList,
  ServiceCard,
  ServiceDrop,
  SyrupBanner,
  TemplateCard,
  Text,
} from '@area/ui';
import { Info } from 'lucide-react';
import type { ReactNode } from 'react';
import { ServiceMark } from '@/features/services/ServiceMark';
import type { Language } from '@/i18n/i18n';
import { connectedServices, type Service, servicesOf, templateOf } from './catalogue';
import { itemList } from './data';
import { ServiceChain } from './ServiceChain';
import { SiteLayout } from './SiteLayout';
import { type SitePage, texts } from './site';

/** Templates shown on the home page. The first one is drawn beside the title. */
const examples = ['tell-everyone', 'thank-the-author', 'your-anthem'].map(templateOf);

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
    const { intro, how, services, examples: shown, faq } = texts[language].home;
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
      `### ${how.title}`,
      how.steps
        .map(({ title, body }, index) => `${index + 1}. **${title}**${colon} ${body}`)
        .join('\n'),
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
  const t = texts[language];
  const [shown] = examples;

  return (
    <SiteLayout page={home} language={language}>
      <div className="flex flex-col gap-9">
        <div className="flex flex-wrap items-center justify-between gap-6">
          <div className="min-w-0 flex-[1_1_420px]">
            {/* Not PosterTitle: it cuts the title into letters, which a crawler would read one by one. */}
            <Heading level={1} size="hero">
              {t.home.heading}
            </Heading>
            <p className="mt-5 max-w-[60ch] type-body">{t.home.intro}</p>
            <div className="mt-6 flex flex-wrap gap-3">
              <Button href="/register" label={t.signUp} />
              <Button href="/login" variant="line" label={t.logIn} />
            </div>
          </div>
          {shown && (
            <ServiceChain
              services={servicesOf(shown)}
              language={language}
              size="xl"
              tone="litchi"
            />
          )}
        </div>

        <Section title={t.home.how.title}>
          <ol className="grid gap-4 md:grid-cols-3">
            {t.home.how.steps.map(({ title, body }, index) => (
              <li key={title} className="flex flex-col gap-3 rounded-[34px] bg-s1 p-5">
                <ServiceDrop mark={String(index + 1)} color={STEP_COLORS[index] ?? 'mandarine'} />
                <Heading level={3} size="card">
                  {title}
                </Heading>
                <Text>{body}</Text>
              </li>
            ))}
          </ol>
        </Section>

        <Section title={t.home.services.title} intro={t.home.services.intro}>
          <Text icon={Info}>{t.home.services.limit}</Text>
          <CardGrid label={t.home.services.title}>
            {connectedServices.map(({ id, name, actions = [], reactions = [] }) => (
              <ServiceCard
                key={id}
                name={name[language]}
                mark={<ServiceMark serviceId={id} name={name[language]} />}
              >
                <Does title={t.home.services.actions} items={actions} language={language} />
                <Does title={t.home.services.reactions} items={reactions} language={language} />
              </ServiceCard>
            ))}
          </CardGrid>
        </Section>

        <Section title={t.home.examples.title} intro={t.home.examples.intro}>
          <CardGrid label={t.home.examples.title}>
            {examples.map((template) => (
              <TemplateCard
                key={template.name.en}
                name={template.name[language]}
                description={template.summary[language]}
                tone={template.color}
                chain={<ServiceChain services={servicesOf(template)} language={language} />}
              />
            ))}
          </CardGrid>
        </Section>

        <Section title={t.home.faq.title}>
          <div className="grid gap-x-6 gap-y-5 md:grid-cols-2">
            {t.home.faq.items.map(({ question, answer }) => (
              <div key={question}>
                <Heading level={3}>{question}</Heading>
                <p className="mt-2 max-w-[60ch] type-body">{answer}</p>
              </div>
            ))}
          </div>
        </Section>

        <SyrupBanner
          tone="mandarine"
          size="hero"
          title={t.home.end.title}
          text={t.home.end.text}
          actions={<Button href="/register" variant="cassis" label={t.signUp} />}
        />
      </div>
    </SiteLayout>
  );
}

const STEP_COLORS = ['mandarine', 'litchi', 'pistache'] as const;

/** A titled part of the page. */
function Section({
  title,
  intro,
  children,
}: {
  title: string;
  intro?: string;
  children: ReactNode;
}) {
  return (
    <section className="flex flex-col gap-5">
      <div className="flex flex-col gap-2">
        <Heading level={2}>{title}</Heading>
        {intro !== undefined && <Text>{intro}</Text>}
      </div>
      {children}
    </section>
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
