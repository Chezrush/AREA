import type { Meta, StoryObj } from '@storybook/react-vite';
import { Copy, Download, Globe, Image, Lock, Share2, Upload, Users, WifiOff } from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { CopyField } from '../components/CopyField';
import { Dialog } from '../components/Dialog';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { EmptyState } from '../components/EmptyState';
import { FileDrop, FileSummary } from '../components/FileDrop';
import { FormMessage } from '../components/FormMessage';
import { Heading } from '../components/Heading';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { PointList } from '../components/PointList';
import { PosterTitle } from '../components/PosterTitle';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';
import { drops, FittedOgCard, owner, privateCard } from './share-kit';

const words = {
  fr: {
    intro: 'Des AREA prêts à installer. Tu les relies à tes comptes, tu changes ce que tu veux.',
    sections: 'Rubriques du Store',
    models: 'Modèles',
    share: 'Partager',
    exportTitle: 'Exporter un AREA',
    which: 'AREA à partager',
    choose: 'Choisis',
    detail: (steps: number, conditions: number) =>
      `${steps} étapes · ${conditions === 0 ? 'sans condition' : '1 condition'}`,
    inside: 'Dans le fichier',
    content: ['Les étapes et leur ordre', 'La condition', 'Les textes et les valeurs insérées'],
    never: 'Jamais dans le fichier',
    secrets: ['Tes comptes liés', 'Tes mots de passe et jetons', 'L’historique'],
    promise: 'Tes comptes et tes mots de passe ne sont jamais inclus.',
    download: 'Exporter le fichier',
    downloaded: (file: string) => `${file} est prêt dans tes téléchargements.`,
    link: 'Partager par un lien',
    importTitle: 'Importer un fichier',
    drop: 'Dépose un fichier .area.json',
    click: 'ou clique pour le choisir',
    later:
      'Tu choisis ensuite tes propres comptes. On vérifie le fichier avant de créer quoi que ce soit.',
    refused: 'Fichier refusé',
    notJson: 'Ce n’est pas un fichier .area.json lisible. Exporte-le à nouveau depuis AREA.',
    checked: 'Fichier vérifié : rien n’est encore créé.',
    account: (service: string) => `Ton compte ${service}`,
    missing: 'Choisis un compte pour continuer.',
    create: 'Créer l’AREA',
    created: (name: string) => `« ${name} » est créé, en pause. Vérifie-le avant de l’activer.`,
    see: 'Voir mes AREA',
    other: 'Choisir un autre fichier',
    reader: 'Ton rôle de lecteur ne permet pas d’importer dans Studio Léa.',
    offline: 'Tu es hors ligne',
    offlineBody: 'L’export et l’import reprendront dès que le réseau revient.',
    error: 'Impossible de charger tes AREA.',
    retry: 'Réessayer',
    loading: 'Chargement de tes AREA',
    none: 'Aucun AREA à partager',
    noneBody: 'Crée un premier AREA, puis reviens ici pour le partager.',
    first: 'Créer un AREA',
    dialog: (name: string) => `Partager « ${name} »`,
    image: 'L’image qui accompagne le lien. Elle se met à jour quand tu renommes l’AREA.',
    publicLink: 'Lien public',
    copy: 'Copier',
    copied: 'Copié',
    who: 'Qui peut ouvrir le lien',
    everyone: 'Tout le monde',
    team: 'Mon équipe',
    nobody: 'Personne',
    nobodyHint: '« Personne » coupe le lien et l’image devient générique, sans ton nom.',
    close: 'Fermer',
    copyLink: 'Copier le lien',
    linkCopied: 'Lien copié',
    kind: 'AREA partagé',
    stats: 'exécutions ce mois-ci',
  },
  en: {
    intro: 'Ready-made AREAs. You link them to your accounts and change what you want.',
    sections: 'Sections of the Store',
    models: 'Models',
    share: 'Share',
    exportTitle: 'Export an AREA',
    which: 'AREA to share',
    choose: 'Choose',
    detail: (steps: number, conditions: number) =>
      `${steps} steps · ${conditions === 0 ? 'no condition' : '1 condition'}`,
    inside: 'In the file',
    content: ['The steps and their order', 'The condition', 'The texts and the inserted values'],
    never: 'Never in the file',
    secrets: ['Your linked accounts', 'Your passwords and tokens', 'The history'],
    promise: 'Your accounts and passwords are never included.',
    download: 'Export the file',
    downloaded: (file: string) => `${file} is ready in your downloads.`,
    link: 'Share with a link',
    importTitle: 'Import a file',
    drop: 'Drop an .area.json file',
    click: 'or click to choose it',
    later: 'You then choose your own accounts. The file is checked before anything is created.',
    refused: 'File refused',
    notJson: 'This is not a readable .area.json file. Export it again from AREA.',
    checked: 'File checked: nothing is created yet.',
    account: (service: string) => `Your ${service} account`,
    missing: 'Choose an account to continue.',
    create: 'Create the AREA',
    created: (name: string) => `“${name}” is created, paused. Check it before turning it on.`,
    see: 'See my AREAs',
    other: 'Choose another file',
    reader: 'Your reader role does not let you import into Studio Léa.',
    offline: 'You are offline',
    offlineBody: 'Export and import resume as soon as the network is back.',
    error: 'Your AREAs could not be loaded.',
    retry: 'Try again',
    loading: 'Loading your AREAs',
    none: 'No AREA to share',
    noneBody: 'Create a first AREA, then come back here to share it.',
    first: 'Create an AREA',
    dialog: (name: string) => `Share “${name}”`,
    image: 'The image that goes with the link. It changes when you rename the AREA.',
    publicLink: 'Public link',
    copy: 'Copy',
    copied: 'Copied',
    who: 'Who can open the link',
    everyone: 'Everyone',
    team: 'My team',
    nobody: 'Nobody',
    nobodyHint: '“Nobody” cuts the link and the image becomes generic, without your name.',
    close: 'Close',
    copyLink: 'Copy the link',
    linkCopied: 'Link copied',
    kind: 'Shared AREA',
    stats: 'runs this month',
  },
};

const serviceNames: Record<string, string> = {
  gh: 'GitHub',
  di: 'Discord',
  gm: 'Gmail',
  tw: 'Twitch',
  sp: 'Spotify',
};

const areas = [
  {
    id: 'release',
    slug: 'publication-release',
    name: ['Publication d’une release', 'Release published'],
    steps: 6,
    conditions: 1,
    services: ['gh', 'di', 'gm'],
  },
  {
    id: 'issues',
    slug: 'tri-des-issues',
    name: ['Tri des issues', 'Issue triage'],
    steps: 3,
    conditions: 0,
    services: ['gh', 'di'],
  },
  {
    id: 'twitch',
    slug: 'live-twitch',
    name: ['Live Twitch', 'Twitch live'],
    steps: 2,
    conditions: 0,
    services: ['tw', 'di'],
  },
  {
    id: 'artist',
    slug: 'mon-artiste',
    name: ['Mon artiste du moment', 'My artist of the moment'],
    steps: 2,
    conditions: 0,
    services: ['sp', 'di'],
  },
];
type Area = (typeof areas)[number];

interface Imported {
  file: string;
  name: string;
  steps: number;
  conditions: number;
  services: string[];
}

/** The server checks the file again; this only refuses what cannot be an AREA. */
function read(file: string, text: string): Imported | undefined {
  try {
    const { name, steps, conditions, services } = JSON.parse(text) as Partial<Imported>;
    if (typeof name !== 'string' || typeof steps !== 'number' || !Array.isArray(services)) return;
    if (!services.every((id) => typeof id === 'string' && Object.hasOwn(serviceNames, id))) return;
    return { file, name, steps, conditions: conditions ? 1 : 0, services };
  } catch {
    return undefined;
  }
}

function save(file: string, content: string) {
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

function ShareDialog({
  area,
  lang,
  isOpen,
  onClose,
}: {
  area: Area;
  lang: WebLang;
  isOpen: boolean;
  onClose: () => void;
}) {
  const t = words[lang];
  const name = area.name[lang === 'fr' ? 0 : 1] ?? '';
  const [audience, setAudience] = useState('everyone');
  const [isCopied, setCopied] = useState(false);
  const address = `area.example/a/${area.slug}-k3f9`;
  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      icon={Share2}
      title={t.dialog(name)}
      size="md"
      actions={
        <>
          <Button variant="soft" size="sm" label={t.close} onPress={onClose} />
          <Button
            size="sm"
            icon={Copy}
            label={isCopied ? t.linkCopied : t.copyLink}
            isDisabled={audience === 'nobody'}
            onPress={() => {
              // A missing or refused clipboard leaves the address selectable in the field.
              navigator.clipboard?.writeText(`https://${address}`).then(
                () => setCopied(true),
                () => setCopied(false),
              );
            }}
          />
        </>
      }
    >
      <FittedOgCard
        {...(audience === 'nobody'
          ? privateCard(lang)
          : {
              tone: 'mandarine',
              kindLabel: t.kind,
              title: name,
              ...(lang === 'fr' && { separator: ' :' }),
              chain: area.services.flatMap((id) => drops[id] ?? []),
              isChainAbove: true,
              owner,
              stats: [{ id: 'runs', value: '312', label: t.stats }],
            })}
      />
      <Text variant="label" tone="muted" icon={Image}>
        {t.image}
      </Text>
      {audience !== 'nobody' && (
        <CopyField label={t.publicLink} value={address} copyLabel={t.copy} copiedLabel={t.copied} />
      )}
      <SegmentedControl
        label={t.who}
        isLabelVisible
        options={[
          { id: 'everyone', label: t.everyone, icon: Globe },
          { id: 'team', label: t.team, icon: Users },
          { id: 'nobody', label: t.nobody, icon: Lock },
        ]}
        selected={[audience]}
        onChange={([next]) => {
          setAudience(next ?? 'everyone');
          setCopied(false);
        }}
      />
      <Text variant="caption" tone="muted">
        {t.nobodyHint}
      </Text>
    </Dialog>
  );
}

interface ScreenProps {
  lang?: WebLang;
  status?: 'ready' | 'loading' | 'empty' | 'error' | 'offline' | 'reader';
  isSharing?: boolean;
  onNavigate?: (href: string) => void;
}

function ShareScreen({
  lang: forced,
  status: initialStatus = 'ready',
  isSharing: initialSharing = false,
  onNavigate,
}: ScreenProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const pick = lang === 'fr' ? 0 : 1;
  const [status, setStatus] = useState(initialStatus);
  const [areaId, setAreaId] = useState('release');
  const [isSharing, setSharing] = useState(initialSharing);
  const [exported, setExported] = useState<string>();
  const [file, setFile] = useState<{ name: string; data?: Imported }>();
  const [accounts, setAccounts] = useState<Record<string, string>>({});
  const [isSent, setSent] = useState(false);
  const [created, setCreated] = useState<string>();

  const area = areas.find(({ id }) => id === areaId) ?? (areas[0] as Area);
  const fileName = `${area.slug}.area.json`;
  const offline = status === 'offline';

  const choose = async (chosen: File) => {
    const data = read(chosen.name, await chosen.text());
    setFile({ name: chosen.name, ...(data && { data }) });
    setAccounts({});
    setSent(false);
    setCreated(undefined);
  };
  const clear = () => {
    setFile(undefined);
    setCreated(undefined);
  };
  const create = (data: Imported) => {
    setSent(true);
    if (data.services.every((id) => accounts[id])) setCreated(data.name);
  };

  const exportCard = (
    <Section icon={Download} color="pistache" title={t.exportTitle}>
      <Select
        label={t.which}
        placeholder={t.choose}
        options={areas.map((item) => ({ id: item.id, label: item.name[pick] ?? '' }))}
        value={areaId}
        onChange={(id) => {
          setAreaId(id);
          setExported(undefined);
        }}
      />
      <FileSummary name={fileName} detail={t.detail(area.steps, area.conditions)} />
      <PointList title={t.inside} points={t.content.map((text) => ({ id: text, text }))} />
      <PointList title={t.never} points={t.secrets.map((text) => ({ id: text, text }))} />
      <Text variant="strong">{t.promise}</Text>
      {exported !== undefined && <FormMessage kind="success">{t.downloaded(exported)}</FormMessage>}
      <Button
        icon={Download}
        label={t.download}
        size="sm"
        isFullWidth
        isDisabled={offline}
        onPress={() => {
          save(
            fileName,
            JSON.stringify({
              name: area.name[pick],
              steps: area.steps,
              conditions: area.conditions,
              services: area.services,
            }),
          );
          setExported(fileName);
        }}
      />
      <Button
        icon={Share2}
        label={t.link}
        variant="soft"
        size="sm"
        isFullWidth
        isDisabled={offline}
        onPress={() => setSharing(true)}
      />
    </Section>
  );

  const importCard = (
    <Section icon={Upload} color="curacao" title={t.importTitle}>
      {status === 'reader' || offline ? (
        <DisabledWithReason reason={offline ? t.offlineBody : t.reader} isFullWidth>
          {(describedBy) => (
            <Button
              icon={Upload}
              label={t.drop}
              variant="soft"
              isDisabled
              aria-describedby={describedBy}
            />
          )}
        </DisabledWithReason>
      ) : file === undefined ? (
        <FileDrop
          label={t.drop}
          hint={t.click}
          accept={['.json']}
          onSelect={choose}
          onReject={(chosen) => setFile({ name: chosen.name })}
        />
      ) : file.data === undefined ? (
        <>
          <FileSummary name={file.name} detail={t.notJson} isInvalid invalidLabel={t.refused} />
          <FormMessage>{t.notJson}</FormMessage>
          <Button label={t.other} variant="soft" size="sm" onPress={clear} />
        </>
      ) : (
        <>
          <FileSummary name={file.name} detail={t.detail(file.data.steps, file.data.conditions)} />
          {created === undefined ? (
            <>
              <Text variant="label">{t.checked}</Text>
              {file.data.services.map((id) => (
                <Select
                  key={id}
                  label={t.account(serviceNames[id] ?? id)}
                  placeholder={t.choose}
                  options={[{ id: 'lea', label: 'lea@example.com' }]}
                  value={accounts[id] ?? null}
                  onChange={(value) => setAccounts({ ...accounts, [id]: value })}
                  {...(isSent && !accounts[id] && { error: t.missing })}
                />
              ))}
              <Button
                label={t.create}
                size="sm"
                isFullWidth
                onPress={() => file.data && create(file.data)}
              />
            </>
          ) : (
            <>
              <FormMessage kind="success">{t.created(created)}</FormMessage>
              <Link href={webHref('areas')}>{t.see}</Link>
            </>
          )}
          <Button label={t.other} variant="soft" size="sm" onPress={clear} />
        </>
      )}
      <Text variant="label" tone="muted">
        {t.later}
      </Text>
    </Section>
  );

  return (
    <WebFrame current="store" lang={lang} {...(onNavigate && { onNavigate })}>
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
      {offline && <Notice icon={WifiOff} title={t.offline} body={t.offlineBody} />}
      {status === 'loading' ? (
        <div aria-busy="true">
          <span className="sr-only">{t.loading}</span>
          <Skeleton height="banner" />
        </div>
      ) : status === 'error' ? (
        <Notice
          kind="danger"
          title={t.error}
          action={<Button size="sm" label={t.retry} onPress={() => setStatus('ready')} />}
        />
      ) : (
        <div className="grid items-start gap-[18px] lg:grid-cols-2">
          {status === 'empty' ? (
            <EmptyState
              size="compact"
              icon={Share2}
              title={t.none}
              body={t.noneBody}
              action={<Button size="sm" label={t.first} href={webHref('builder')} />}
            />
          ) : (
            exportCard
          )}
          {importCard}
        </div>
      )}
      <ShareDialog
        key={area.id}
        area={area}
        lang={lang}
        isOpen={isSharing}
        onClose={() => setSharing(false)}
      />
    </WebFrame>
  );
}

const meta: Meta<typeof ShareScreen> = {
  title: 'Web/Screens/Share',
  component: ShareScreen,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof ShareScreen>;

export const Default: Story = {};
export const LinkDialog: Story = { args: { isSharing: true } };
export const Loading: Story = { args: { status: 'loading' } };
export const Empty: Story = { args: { status: 'empty' } };
export const LoadError: Story = { args: { status: 'error' } };
export const Offline: Story = { args: { status: 'offline' } };
export const ReadOnly: Story = { args: { status: 'reader' } };
export const English: Story = { args: { lang: 'en' } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };
