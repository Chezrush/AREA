import type { Meta, StoryObj } from '@storybook/react-vite';
import { Download, ShieldCheck, Upload } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { Disclosure } from '../components/Disclosure';
import { FileButton, FileDrop, FileSummary } from '../components/FileDrop';
import { FormMessage } from '../components/FormMessage';
import { Heading } from '../components/Heading';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { PointList } from '../components/PointList';
import { PosterTitle } from '../components/PosterTitle';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';
import { type AreaFile, type Refusal, readAreaFile, writeAreaFile } from './import-file';

const words = {
  fr: {
    intro: 'Des AREA prêts à installer. Tu les relies à tes comptes, tu changes ce que tu veux.',
    sections: 'Rubriques du Store',
    models: 'Modèles',
    share: 'Partager',
    exportTitle: 'Exporter un AREA',
    which: 'AREA à partager',
    choose: 'Choisis un AREA',
    detail: (steps: number, hasCondition: boolean) =>
      `${steps} étapes · ${hasCondition ? '1 condition' : 'sans condition'}`,
    inside: 'Dans le fichier',
    content: ['Les étapes et leur ordre', 'La condition', 'Les textes et les valeurs insérées'],
    never: 'Jamais dans le fichier',
    secrets: ['Tes comptes liés', 'Tes mots de passe et jetons', 'L’historique'],
    promise: 'Tes comptes et tes mots de passe ne sont jamais inclus.',
    download: 'Exporter le fichier',
    downloaded: (file: string) => `${file} est prêt dans tes téléchargements.`,
    importTitle: 'Importer un fichier',
    drop: 'Dépose un fichier .area.json',
    click: 'ou clique pour le choisir',
    added: (size: number) => `${size} Ko · ajouté à 14:41`,
    refused: 'Fichier refusé',
    refusedBody:
      'Ce fichier a été modifié après son export, ou il n’est pas valide. Par sécurité, on ne l’ouvre pas. Rien n’a été créé.',
    technical: 'Détail technique',
    syntax: 'Lecture : échec. Ce n’est pas du JSON.',
    shape: 'Format : échec. Un nom, des étapes ou la condition manquent.',
    checksum: 'Contrôle d’intégrité : échec.',
    service: (step: number, value: string) =>
      `Étape ${step}, champ « service » : valeur inconnue « ${value} ».`,
    other: 'Choisir un autre fichier',
    checked: 'Fichier vérifié : rien n’est encore créé.',
    create: 'Créer l’AREA',
    created: (name: string) => `« ${name} » est créé, en pause.`,
    see: 'Voir mes AREA',
    areas: ['Publication d’une release', 'Tri des issues', 'Live Twitch', 'Mon artiste du moment'],
  },
  en: {
    intro: 'Ready-made AREAs. You link them to your accounts and change what you want.',
    sections: 'Sections of the Store',
    models: 'Models',
    share: 'Share',
    exportTitle: 'Export an AREA',
    which: 'AREA to share',
    choose: 'Choose an AREA',
    detail: (steps: number, hasCondition: boolean) =>
      `${steps} steps · ${hasCondition ? '1 condition' : 'no condition'}`,
    inside: 'In the file',
    content: ['The steps and their order', 'The condition', 'The texts and the inserted values'],
    never: 'Never in the file',
    secrets: ['Your linked accounts', 'Your passwords and tokens', 'The history'],
    promise: 'Your accounts and passwords are never included.',
    download: 'Export the file',
    downloaded: (file: string) => `${file} is ready in your downloads.`,
    importTitle: 'Import a file',
    drop: 'Drop an .area.json file',
    click: 'or click to choose it',
    added: (size: number) => `${size} KB · added at 2:41 PM`,
    refused: 'File refused',
    refusedBody:
      'This file was changed after its export, or it is not valid. To be safe, it is not opened. Nothing was created.',
    technical: 'Technical detail',
    syntax: 'Reading: failed. This is not JSON.',
    shape: 'Format: failed. A name, the steps or the condition are missing.',
    checksum: 'Integrity check: failed.',
    service: (step: number, value: string) =>
      `Step ${step}, field “service”: unknown value “${value}”.`,
    other: 'Choose another file',
    checked: 'File checked: nothing is created yet.',
    create: 'Create the AREA',
    created: (name: string) => `“${name}” is created, paused.`,
    see: 'See my AREAs',
    areas: ['Release announcement', 'Issue triage', 'Twitch live', 'My artist of the moment'],
  },
};

const areas = [
  {
    slug: 'publication-release',
    services: ['github', 'discord', 'gmail', 'calendar', 'todo', 'webhook'],
    condition: true,
  },
  { slug: 'tri-des-issues', services: ['github', 'discord', 'todo'], condition: false },
  { slug: 'live-twitch', services: ['twitch', 'discord'], condition: false },
  { slug: 'mon-artiste', services: ['spotify', 'discord'], condition: false },
];

interface Chosen {
  name: string;
  size: number;
  result: ReturnType<typeof readAreaFile>;
}

/** The refused file of the board: edited by hand after its export. */
const tampered: Chosen = {
  name: 'release-annonces.area.json',
  size: 4,
  result: readAreaFile(
    writeAreaFile({
      name: 'Release',
      steps: [{ service: 'github' }, { service: 'discord' }],
      condition: false,
    }).replace('"discord"\n    }', '"discord"\n    },\n    { "service": "shell" }'),
  ),
};

function download(file: string, content: string) {
  if (typeof URL.createObjectURL !== 'function') return;
  const address = URL.createObjectURL(new Blob([content], { type: 'application/json' }));
  const link = document.createElement('a');
  link.href = address;
  link.download = file;
  link.click();
  URL.revokeObjectURL(address);
}

function Section({
  icon,
  color,
  title,
  children,
}: {
  icon: typeof Download;
  color: 'pistache' | 'curacao';
  title: string;
  children: ReactNode;
}) {
  return (
    <section aria-label={title} className="min-w-0 self-start">
      <Card>
        <div className="flex flex-col gap-[18px]">
          <span className="flex [&_svg]:size-5">
            <ServiceDrop mark="" icon={icon} color={color} size="lg" />
          </span>
          <Heading level={2} size="section">
            {title}
          </Heading>
          {children}
        </div>
      </Card>
    </section>
  );
}

interface ScreenProps {
  lang?: WebLang;
  /** Opens with the refused file of the board. */
  isRefused?: boolean;
}

function ImportScreen({ lang: forced, isRefused = true }: ScreenProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [slug, setSlug] = useState('publication-release');
  const [exported, setExported] = useState<string>();
  const [file, setFile] = useState<Chosen | undefined>(isRefused ? tampered : undefined);
  const [created, setCreated] = useState<string>();

  const at = areas.findIndex((area) => area.slug === slug);
  const area = areas[at] ?? (areas[0] as (typeof areas)[number]);
  const fileName = `${area.slug}.area.json`;

  const choose = async (chosen: File) => {
    const text = await chosen.text();
    setCreated(undefined);
    setFile({
      name: chosen.name,
      size: Math.max(1, Math.ceil(chosen.size / 1024)),
      result: readAreaFile(text),
    });
  };
  const describe = (refusal: Refusal) =>
    refusal.reason === 'service' ? t.service(refusal.step, refusal.value) : t[refusal.reason];
  const accepted = (data: AreaFile, size: number, name: string) => (
    <>
      <FileSummary name={name} detail={t.detail(data.steps.length, data.condition)} />
      {created === undefined ? (
        <>
          <Text variant="label">{t.checked}</Text>
          <Button size="sm" isFullWidth label={t.create} onPress={() => setCreated(data.name)} />
        </>
      ) : (
        <>
          <FormMessage kind="success">{t.created(created)}</FormMessage>
          <Link href={webHref('areas')}>{t.see}</Link>
        </>
      )}
      <FileButton label={t.other} accept={['.json']} onSelect={choose} />
      <span className="sr-only">{t.added(size)}</span>
    </>
  );

  return (
    <WebFrame current="store" lang={lang}>
      <div className="flex flex-col items-start gap-6">
        <PosterTitle size="giant">Store</PosterTitle>
        <p className="max-w-[52ch] text-[1.25rem] leading-[1.4] font-semibold">{t.intro}</p>
      </div>
      <Tabs
        variant="pills"
        label={t.sections}
        selected="share"
        items={[
          { id: 'models', label: t.models, href: webHref('store') },
          { id: 'services', label: 'Services', href: `${webHref('store')}/services` },
          { id: 'sources', label: 'Sources', href: `${webHref('store')}/sources` },
          { id: 'share', label: t.share, href: webHref('share') },
        ]}
      />
      <div className="grid items-start gap-[18px] lg:grid-cols-2">
        <Section icon={Download} color="pistache" title={t.exportTitle}>
          <Select
            label={t.which}
            placeholder={t.choose}
            options={areas.map((item, i) => ({ id: item.slug, label: t.areas[i] ?? item.slug }))}
            value={slug}
            onChange={(next) => {
              setSlug(next);
              setExported(undefined);
            }}
          />
          <FileSummary name={fileName} detail={t.detail(area.services.length, area.condition)} />
          <div className="grid gap-4 sm:grid-cols-2">
            <PointList title={t.inside} points={t.content.map((text) => ({ id: text, text }))} />
            <PointList title={t.never} points={t.secrets.map((text) => ({ id: text, text }))} />
          </div>
          <Text variant="strong" icon={ShieldCheck}>
            {t.promise}
          </Text>
          {exported !== undefined && (
            <FormMessage kind="success">{t.downloaded(exported)}</FormMessage>
          )}
          <Button
            icon={Download}
            label={t.download}
            size="sm"
            isFullWidth
            onPress={() => {
              download(
                fileName,
                writeAreaFile({
                  name: t.areas[at] ?? area.slug,
                  steps: area.services.map((service) => ({ service })),
                  condition: area.condition,
                }),
              );
              setExported(fileName);
            }}
          />
        </Section>
        <Section icon={Upload} color="curacao" title={t.importTitle}>
          {file === undefined ? (
            <FileDrop label={t.drop} hint={t.click} accept={['.json']} onSelect={choose} />
          ) : 'area' in file.result ? (
            accepted(file.result.area, file.size, file.name)
          ) : (
            <>
              <FileSummary
                name={file.name}
                detail={t.added(file.size)}
                isInvalid
                invalidLabel={t.refused}
              />
              <Notice kind="danger" title={t.refused} body={t.refusedBody} />
              <Disclosure title={t.technical}>
                {file.result.refusals.map(describe).join(' ')}
              </Disclosure>
              <div className="self-start">
                <FileButton label={t.other} accept={['.json']} onSelect={choose} />
              </div>
            </>
          )}
        </Section>
      </div>
    </WebFrame>
  );
}

const meta: Meta<typeof ImportScreen> = {
  title: 'Web/Screens/ImportInvalid',
  component: ImportScreen,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof ImportScreen>;

export const Refused: Story = {};
export const English: Story = { args: { lang: 'en' } };
export const BeforeChoosing: Story = { args: { isRefused: false } };
export const Phone: Story = { ...atWidth('phone390') };
