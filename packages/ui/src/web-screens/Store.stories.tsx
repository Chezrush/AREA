import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  ArrowLeft,
  BadgeCheck,
  Check,
  CircleCheck,
  CircleDashed,
  Link as LinkIcon,
  Plug,
  Plus,
  RefreshCw,
  ShieldAlert,
  Split,
  Trash2,
  WifiOff,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { CardGrid } from '../components/CardGrid';
import { Checkbox } from '../components/Checkbox';
import { Dialog } from '../components/Dialog';
import { DividedList, DividedRow } from '../components/DividedList';
import { EmptyState } from '../components/EmptyState';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { PointList } from '../components/PointList';
import { PosterTitle } from '../components/PosterTitle';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { ServiceCard } from '../components/ServiceCard';
import { ServiceDrop } from '../components/ServiceDrop';
import { ServiceRow } from '../components/ServiceRow';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { StatusBadge } from '../components/StatusBadge';
import { StepChain } from '../components/StepChain';
import { StepSection } from '../components/StepSection';
import { Switch } from '../components/Switch';
import { SyrupBanner } from '../components/SyrupBanner';
import { Tabs } from '../components/Tabs';
import { TemplateCard } from '../components/TemplateCard';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { atWidth, openScreen, useWebLang, WebFrame, type WebLang, webMeta } from './frame';
import {
  accounts,
  catalogue,
  categories,
  externalTemplates,
  type Pair,
  type ServiceId,
  type Source,
  services,
  sourceCatalogue,
  type Template,
  templates,
} from './store-data';

type Tab = 'models' | 'services' | 'sources';
type Place = { tab: Tab } | { template: string; isInstalling?: boolean };

interface StoreScreenProps {
  lang?: WebLang;
  initialPlace?: Place;
  initialView?: 'ready' | 'loading' | 'offline';
  initialQuery?: string;
  /** Opens the dialog that adds a source, with this address already typed. */
  initialAddress?: string;
  initialSources?: readonly string[];
  /** Shows the errors of the installation form at once. */
  isSubmitted?: boolean;
  onNavigate?: (href: string) => void;
}

type Tr = (fr: string, en: string) => string;
type Say = (pair: Pair) => string;

const flow = (chain: readonly ServiceId[]): FlowStep[] =>
  chain.map((id, index) => ({
    id: `${id}-${index}`,
    mark: services[id].mark,
    ...(services[id].provider && { provider: services[id].provider }),
    name: services[id].name,
  }));

const chainText = (chain: readonly ServiceId[]) => chain.map((id) => services[id].name).join(' → ');

const drop = (id: ServiceId, size: 'sm' | 'md' | 'lg' = 'lg') => {
  const service = services[id];
  return (
    <ServiceDrop
      mark={service.mark}
      color={service.color}
      size={size}
      {...(service.provider && { provider: service.provider })}
    />
  );
};

const requiredServices = (template: Template) => [...new Set(template.chain)];

interface Shared {
  tr: Tr;
  say: Say;
  linked: ReadonlySet<ServiceId>;
  connect: (id: ServiceId) => void;
  go: (href: string) => void;
}

function Poster({ template, say, tr }: { template: Template } & Pick<Shared, 'say' | 'tr'>) {
  return (
    <TemplateCard
      size="lg"
      name={say(template.name)}
      href={`#/store/${template.id}`}
      overline={say(categories.find((c) => c.id === template.category)?.label ?? ['', ''])}
      description={say(template.summary)}
      tone={template.tone}
      chain={
        <div className="flex flex-col items-start gap-[10px]">
          <FlowChain steps={flow(template.chain)} summary={chainText(template.chain)} />
          <p className="type-label font-semibold">
            <span className="sr-only">{tr('Services nécessaires : ', 'Services needed: ')}</span>
            {chainText(template.chain)}
          </p>
        </div>
      }
    />
  );
}

function Models({
  shared,
  query,
  setQuery,
  view,
  source,
  clearSource,
}: {
  shared: Shared;
  query: string;
  setQuery: (query: string) => void;
  view: 'ready' | 'loading' | 'offline';
  source: Source | undefined;
  clearSource: () => void;
}) {
  const { tr, say, go } = shared;
  const [category, setCategory] = useState('all');

  if (view === 'loading')
    return (
      <div aria-busy="true" className="flex flex-col gap-[18px]">
        <p className="sr-only" role="status">
          {tr('Chargement des modèles', 'Loading the models')}
        </p>
        <Skeleton height="banner" />
        <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,300px),1fr))] gap-[18px]">
          {['a', 'b', 'c', 'd', 'e', 'f'].map((id) => (
            <Skeleton key={id} height="tile" />
          ))}
        </div>
      </div>
    );

  const pool = source ? externalTemplates.filter((t) => t.source === source.id) : templates;
  const wanted = query.trim().toLocaleLowerCase();
  const found = pool.filter(
    (template) =>
      (category === 'all' || template.category === category) &&
      `${say(template.name)} ${say(template.summary)} ${chainText(template.chain)}`
        .toLocaleLowerCase()
        .includes(wanted),
  );
  const featured = !source && wanted === '' && category === 'all' ? templates[0] : undefined;
  // The featured model is not listed twice.
  const listed = featured ? found.filter((template) => template !== featured) : found;
  const isService = Object.values(services).some((s) => s.name.toLocaleLowerCase() === wanted);
  const listTitle = source
    ? tr(`Modèles de « ${source.name} »`, `Models of “${source.name}”`)
    : tr('Tous les modèles', 'All the models');

  return (
    <>
      {featured && (
        <SyrupBanner
          tone="grenadine"
          size="hero"
          overline={tr('À la une · Streaming', 'Featured · Streaming')}
          title={say(featured.name)}
          text={say(featured.summary)}
          actions={
            <>
              <Button
                variant="ink"
                size="sm"
                label={tr('Voir le modèle', 'See the model')}
                href={`#/store/${featured.id}`}
              />
              <StatusBadge kind="ink" icon={BadgeCheck} label="Store AREA" />
            </>
          }
          aside={
            // The banner and the poster chain both shrink on a phone: give some of it back.
            <div className="max-sm:[zoom:1.7]">
              <FlowChain
                size="xl"
                activeIndex={1}
                steps={flow(featured.chain)}
                summary={chainText(featured.chain)}
              />
            </div>
          }
        />
      )}
      <div className="flex flex-wrap items-end gap-7">
        <div className="min-w-0 flex-[1_1_300px]">
          <SearchField
            isLabelVisible
            label={tr('Rechercher un modèle', 'Search a model')}
            clearLabel={tr('Effacer la recherche', 'Clear the search')}
            placeholder={tr('Un besoin, un service…', 'A need, a service…')}
            value={query}
            onChange={setQuery}
          />
        </div>
        <SegmentedControl
          isLabelVisible
          label={tr('Catégorie', 'Category')}
          options={categories.map((c) => ({ id: c.id, label: say(c.label) }))}
          selected={[category]}
          onChange={([next]) => setCategory(next ?? 'all')}
        />
      </div>
      {source && (
        <div className="flex flex-wrap items-center gap-3">
          <StatusBadge
            kind="warn"
            icon={ShieldAlert}
            label={tr('Source non vérifiée par AREA', 'Source not verified by AREA')}
          />
          <Button
            variant="soft"
            size="sm"
            label={tr('Revenir au Store AREA', 'Back to the AREA store')}
            onPress={clearSource}
          />
        </div>
      )}
      {found.length > 0 ? (
        <section aria-label={listTitle} className="flex flex-col gap-4">
          <Heading level={2}>{listTitle}</Heading>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,300px),1fr))] gap-[18px]">
            {listed.map((template) => (
              <Poster key={template.id} template={template} say={say} tr={tr} />
            ))}
          </div>
        </section>
      ) : (
        <EmptyState
          title={
            query.trim() === ''
              ? tr('Aucun modèle ici', 'No model here')
              : tr(`Aucun modèle pour « ${query.trim()} »`, `No model for “${query.trim()}”`)
          }
          body={
            query.trim() === '' || isService
              ? tr(
                  'Essaie un autre mot ou une autre catégorie, ou crée ton AREA toi-même.',
                  'Try another word or category, or create your own AREA.',
                )
              : tr(
                  `${query.trim()} n’est pas encore un service d’AREA. Essaie un autre mot, ou crée ton AREA toi-même.`,
                  `${query.trim()} is not an AREA service yet. Try another word, or create your own AREA.`,
                )
          }
          action={
            <Button
              icon={Plus}
              size="sm"
              label={tr('Créer un AREA', 'Create an AREA')}
              onPress={() => go('#/builder')}
            />
          }
        />
      )}
    </>
  );
}

/** What was on screen when the connection was lost, on every tab: readable, but not changeable. */
function Connection({
  tr,
  isLost,
  retry,
  children,
}: {
  tr: Tr;
  isLost: boolean;
  retry: () => void;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-7 pt-3">
      {isLost && (
        <Notice
          kind="warning"
          icon={WifiOff}
          title={tr('Connexion perdue', 'Connection lost')}
          body={tr(
            'Tu vois ce qui était affiché à 14:32. Rien ne peut être modifié tant que la connexion n’est pas revenue. On réessaie toutes les 10 secondes.',
            'You see what was shown at 14:32. Nothing can be changed until the connection is back. We try again every 10 seconds.',
          )}
          action={
            <Button
              variant="soft"
              size="sm"
              icon={RefreshCw}
              label={tr('Réessayer', 'Try again')}
              onPress={retry}
            />
          }
        />
      )}
      <Stale isStale={isLost}>{children}</Stale>
    </div>
  );
}

function Services({ shared }: { shared: Shared }) {
  const { tr, say, linked, connect, go } = shared;
  const points = (list: readonly Pair[]) => list.map((p) => ({ id: p[1], text: say(p) }));
  return (
    <>
      <SyrupBanner
        tone="pistache"
        size="strip"
        leading={<ServiceDrop mark="" icon={Plug} color="cassis" />}
        text={tr(
          'On connecte un compte, on n’installe jamais de code. Tu choisis ce qu’AREA a le droit de faire, et tu peux le retirer à tout moment.',
          'We connect an account, we never install code. You choose what AREA may do, and you can take it back at any time.',
        )}
      />
      <CardGrid>
        {catalogue.map(({ id, triggers, actions }) => {
          const name = services[id].name;
          let status = (
            <StatusBadge kind="ok" icon={CircleCheck} label={tr('Connecté', 'Connected')} />
          );
          let action = (
            <Button
              variant="soft"
              size="sm"
              isFullWidth
              label={tr('Gérer', 'Manage')}
              onPress={() => go('#/services')}
            />
          );
          if (id === 'webhook') {
            status = (
              <StatusBadge
                kind="neutral"
                icon={CircleCheck}
                label={tr('Rien à connecter', 'Nothing to connect')}
              />
            );
            action = (
              <Button
                size="sm"
                icon={Plus}
                label={tr('Utiliser', 'Use')}
                onPress={() => go('#/builder')}
              />
            );
          } else if (!linked.has(id)) {
            status = (
              <StatusBadge kind="warn" icon={Plug} label={tr('À reconnecter', 'To reconnect')} />
            );
            action = (
              <Button
                size="sm"
                icon={Plug}
                label={tr(`Reconnecter ${name}`, `Reconnect ${name}`)}
                onPress={() => connect(id)}
              />
            );
          }
          return (
            <ServiceCard key={id} name={name} mark={drop(id)} status={status} actions={action}>
              <div className="grid grid-cols-2 gap-4 max-sm:grid-cols-1">
                <PointList title={tr('Peut déclencher', 'Can trigger')} points={points(triggers)} />
                <PointList title={tr('Peut faire', 'Can do')} points={points(actions)} />
              </div>
            </ServiceCard>
          );
        })}
      </CardGrid>
    </>
  );
}

function Sources({
  shared,
  sources,
  view,
  onAdd,
  onRemove,
}: {
  shared: Shared;
  sources: readonly Source[];
  view: (source: Source) => void;
  onAdd: () => void;
  onRemove: (source: Source) => void;
}) {
  const { tr } = shared;
  return (
    <>
      <SyrupBanner
        tone="mandarine"
        leading={<ServiceDrop mark="" icon={BadgeCheck} color="cassis" size="lg" />}
        title="Store AREA"
        text={tr(
          'Le store officiel de l’équipe. Chaque modèle est relu avant d’y entrer.',
          'The official store of the team. Every model is reviewed before it gets in.',
        )}
        aside={
          <div className="flex flex-col items-end gap-2 max-sm:items-start">
            <StatusBadge kind="ink" icon={BadgeCheck} label={tr('Vérifié', 'Verified')} />
            <p className="type-label font-semibold">
              {tr('42 modèles · toujours actif', '42 models · always on')}
            </p>
          </div>
        }
      />
      <section className="flex flex-col gap-3">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <Heading level={2}>{tr('Stores externes', 'External stores')}</Heading>
          <Button
            size="sm"
            icon={Plus}
            label={tr('Ajouter un store', 'Add a store')}
            onPress={onAdd}
          />
        </div>
        <div className="max-w-[62ch]">
          <Text variant="label" tone="muted">
            {tr(
              'Un store externe ne contient que des modèles : des AREA à remplir avec tes propres comptes. Il ne peut ni installer de code ni accéder à tes comptes.',
              'An external store only holds models: AREAs to fill with your own accounts. It can neither install code nor reach your accounts.',
            )}
          </Text>
        </div>
        {sources.length === 0 ? (
          <EmptyState
            size="compact"
            title={tr('Aucun store externe', 'No external store')}
            body={tr(
              'Ajoute l’adresse qu’un éditeur t’a donnée pour voir ses modèles.',
              'Add the address a publisher gave you to see its models.',
            )}
          />
        ) : (
          <Card>
            <DividedList label={tr('Stores externes', 'External stores')}>
              {sources.map((source) => (
                <DividedRow
                  key={source.id}
                  leading={<ServiceDrop mark={source.mark} color={source.color} size="lg" />}
                  title={source.name}
                  subtitle={`${source.url.replace('https://', '')} · ${tr('éditeur :', 'publisher:')} ${source.publisher} · ${source.count} ${tr('modèles', 'models')}`}
                  isWrapping
                  trailing={
                    <>
                      <StatusBadge
                        kind="warn"
                        icon={ShieldAlert}
                        label={tr('Non vérifiée par AREA', 'Not verified by AREA')}
                      />
                      <Button
                        variant="soft"
                        size="sm"
                        label={tr('Voir les modèles', 'See the models')}
                        onPress={() => view(source)}
                      />
                      <Button
                        variant="soft"
                        size="sm"
                        icon={Trash2}
                        label={tr('Retirer', 'Remove')}
                        onPress={() => onRemove(source)}
                      />
                    </>
                  }
                />
              ))}
            </DividedList>
          </Card>
        )}
      </section>
    </>
  );
}

type AddressCheck = { source: Source } | { error: string };

function checkAddress(address: string, listed: readonly Source[], tr: Tr): AddressCheck {
  const value = address.trim();
  const host = /^https:\/\/([^/\s]+\.[^/\s]+)/.exec(value)?.[1];
  if (!host)
    return {
      error: tr(
        'Écris une adresse complète qui commence par https://.',
        'Write a full address that starts with https://.',
      ),
    };
  if (!value.endsWith('.json'))
    return {
      error: tr(
        'Format non pris en charge : cette adresse renvoie une page web, pas un store AREA. L’adresse d’un store finit en général par /store.json.',
        'Unsupported format: this address returns a web page, not an AREA store. The address of a store usually ends with /store.json.',
      ),
    };
  const source = sourceCatalogue.find((s) => s.url === value);
  if (!source)
    return {
      error: tr(
        `Adresse injoignable : ${host} ne répond pas. Vérifie l’adresse, ou réessaie plus tard.`,
        `Address unreachable: ${host} does not answer. Check the address, or try again later.`,
      ),
    };
  if (listed.some((s) => s.id === source.id))
    return {
      error: tr('Ce store est déjà dans ta liste.', 'This store is already in your list.'),
    };
  return { source };
}

function AddStore({
  tr,
  initialAddress = '',
  listed,
  onClose,
  onAdd,
}: {
  tr: Tr;
  initialAddress?: string;
  listed: readonly Source[];
  onClose: () => void;
  onAdd: (source: Source) => void;
}) {
  const [address, setAddress] = useState(initialAddress);
  const [checked, setChecked] = useState<AddressCheck | undefined>(() =>
    initialAddress === '' ? undefined : checkAddress(initialAddress, listed, tr),
  );
  const [isAgreed, setIsAgreed] = useState(false);
  const [isAgreementAsked, setIsAgreementAsked] = useState(false);
  const source = checked && 'source' in checked ? checked.source : undefined;
  const error = checked && 'error' in checked ? checked.error : undefined;

  const submit = () => {
    if (!source) setChecked(checkAddress(address, listed, tr));
    else if (isAgreed) onAdd(source);
    else setIsAgreementAsked(true);
  };

  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => {
        if (!isOpen) onClose();
      }}
      title={tr('Ajouter un store', 'Add a store')}
      actions={
        <>
          <Button variant="soft" size="sm" label={tr('Annuler', 'Cancel')} onPress={onClose} />
          {source ? (
            <Button
              size="sm"
              icon={Plus}
              label={tr('Ajouter ce store', 'Add this store')}
              onPress={submit}
            />
          ) : (
            <Button
              size="sm"
              icon={error ? RefreshCw : Check}
              label={
                error ? tr('Réessayer', 'Try again') : tr('Vérifier l’adresse', 'Check the address')
              }
              onPress={submit}
            />
          )}
        </>
      }
    >
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <TextField
          label={tr('Adresse du store', 'Address of the store')}
          icon={LinkIcon}
          type="url"
          value={address}
          onChange={(value) => {
            setAddress(value);
            setChecked(undefined);
          }}
          {...(error === undefined
            ? {
                hint: tr(
                  'L’adresse que l’éditeur du store t’a donnée.',
                  'The address the publisher of the store gave you.',
                ),
              }
            : { error })}
        />
      </form>
      {error !== undefined && (
        <Text variant="label" tone="muted">
          {tr(
            'Rien n’a été ajouté. Un store externe ne contient que des modèles, jamais de code.',
            'Nothing was added. An external store only holds models, never code.',
          )}
        </Text>
      )}
      {source && (
        <>
          <Card variant="soft">
            <div className="flex flex-wrap items-center gap-4">
              <ServiceDrop mark={source.mark} color={source.color} size="lg" />
              <div className="min-w-0 flex-1">
                <KeyValue
                  rows={[
                    { label: tr('Nom', 'Name'), value: source.name },
                    { label: tr('Éditeur', 'Publisher'), value: source.publisher },
                    { label: tr('Modèles', 'Models'), value: String(source.count) },
                  ]}
                />
              </div>
            </div>
          </Card>
          <Notice
            kind="warning"
            icon={ShieldAlert}
            title={tr('Source non vérifiée par AREA', 'Source not verified by AREA')}
            body={tr(
              'Personne chez AREA n’a relu ces modèles. Avant d’en installer un, tu verras toujours ses étapes et les services qu’il utilise.',
              'Nobody at AREA reviewed these models. Before you install one, you always see its steps and the services it uses.',
            )}
          />
          <Text variant="label" tone="muted">
            {tr(
              'Un store externe ne contient que des modèles. Jamais de code, jamais d’accès à tes comptes.',
              'An external store only holds models. Never code, never access to your accounts.',
            )}
          </Text>
          <Checkbox
            label={tr(
              'J’ai compris que cette source n’est pas vérifiée',
              'I understand that this source is not verified',
            )}
            isSelected={isAgreed}
            onChange={setIsAgreed}
            {...(isAgreementAsked &&
              !isAgreed && {
                error: tr(
                  'Coche la case pour ajouter ce store.',
                  'Tick the box to add this store.',
                ),
              })}
          />
        </>
      )}
    </Dialog>
  );
}

function Model({ shared, template }: { shared: Shared; template: Template }) {
  const { tr, say, linked, go } = shared;
  const source = sourceCatalogue.find((s) => s.id === template.source);
  const ready = <StatusBadge kind="ok" icon={Check} label={tr('Prête', 'Ready')} />;
  return (
    <>
      <Back href="#/store" label="Store" />
      <SyrupBanner
        tone={template.tone}
        size="hero"
        overline={`${tr('Modèle', 'Model')} · ${say(categories.find((c) => c.id === template.category)?.label ?? ['', ''])}`}
        title={say(template.name)}
        level={2}
        text={say(template.detail)}
        actions={
          <div className="flex flex-col items-start gap-[10px]">
            <Button
              variant="ink"
              label={tr('Installer', 'Install')}
              onPress={() => go(`#/store/${template.id}/install`)}
            />
            <p className="type-label font-semibold">
              {tr(
                'Crée un AREA en pause. Rien ne part avant que tu l’actives.',
                'Creates a paused AREA. Nothing is sent before you turn it on.',
              )}
            </p>
          </div>
        }
      />
      <section className="flex flex-col gap-4">
        <Heading level={2}>{tr('Ce qu’il fera', 'What it will do')}</Heading>
        <StepChain
          label={tr('Étapes de l’AREA', 'Steps of the AREA')}
          steps={template.steps.map((step, index) => ({
            id: step.id,
            mark: step.service ? (
              drop(step.service)
            ) : (
              <ServiceDrop mark="" icon={Split} color="litchi" size="lg" />
            ),
            title: say(step.title),
            subtitle: say(step.subtitle),
            isTrigger: index === 0,
            status: step.isOpen ? (
              <StatusBadge kind="neutral" icon={CircleDashed} label={tr('À régler', 'To set')} />
            ) : (
              ready
            ),
          }))}
        />
      </section>
      <div className="flex w-full max-w-[380px] flex-col gap-4">
        <Card>
          <div className="flex flex-col gap-3">
            <Heading level={2} size="title">
              {tr('Services requis', 'Services needed')}
            </Heading>
            {requiredServices(template).map((id) => (
              <ServiceRow
                key={id}
                mark={drop(id, 'md')}
                name={services[id].name}
                {...(accounts[id][0] && { detail: say(accounts[id][0]) })}
                trailing={
                  id === 'webhook' || linked.has(id) ? (
                    <StatusBadge kind="ok" icon={CircleCheck} label={tr('Connecté', 'Connected')} />
                  ) : (
                    <StatusBadge
                      kind="warn"
                      icon={Plug}
                      label={tr('À reconnecter', 'To reconnect')}
                    />
                  )
                }
              />
            ))}
          </div>
        </Card>
        <Card>
          <div className="flex flex-col items-start gap-2">
            <Heading level={2} size="title">
              Source
            </Heading>
            <p className="type-body-strong">{source?.name ?? 'Store AREA'}</p>
            {source ? (
              <StatusBadge
                kind="warn"
                icon={ShieldAlert}
                label={tr('Non vérifiée par AREA', 'Not verified by AREA')}
              />
            ) : (
              <StatusBadge
                kind="ok"
                icon={BadgeCheck}
                label={tr('Vérifié par l’équipe AREA', 'Verified by the AREA team')}
              />
            )}
            <Text variant="label" tone="muted">
              {say(template.version)}
            </Text>
          </div>
        </Card>
        <Card>
          <div className="flex flex-col gap-2">
            <Heading level={2} size="title">
              {tr('À remplir à l’installation', 'To fill at installation')}
            </Heading>
            <PointList points={template.toFill.map((p) => ({ id: p[1], text: say(p) }))} />
          </div>
        </Card>
      </div>
    </>
  );
}

function Back({ href, label }: { href: string; label: string }) {
  return (
    <p className="type-label">
      <Link href={href} icon={ArrowLeft}>
        {label}
      </Link>
    </p>
  );
}

const emailList = /^[^\s@,]+@[^\s@,]+\.[^\s@,]+(\s*,\s*[^\s@,]+@[^\s@,]+\.[^\s@,]+)*$/;

function Install({
  shared,
  template,
  isSubmitted,
}: {
  shared: Shared;
  template: Template;
  isSubmitted: boolean;
}) {
  const { tr, say, linked, connect, go } = shared;
  const needed = requiredServices(template).filter((id) => id !== 'webhook');
  const missing = needed.filter((id) => !linked.has(id));
  const [values, setValues] = useState<Record<string, string>>(() =>
    Object.fromEntries([
      ...needed.map((id) => [id, say(accounts[id][0] ?? ['', ''])]),
      ...template.settings.map((s) => [s.id, s.options?.[0] ?? '']),
    ]),
  );
  const [isActive, setIsActive] = useState(false);
  const [isTried, setIsTried] = useState(isSubmitted);
  const [isDone, setIsDone] = useState(false);
  const set = (id: string) => (value: string) => setValues((all) => ({ ...all, [id]: value }));

  const errors = Object.fromEntries(
    template.settings.flatMap((setting) => {
      const value = (values[setting.id] ?? '').trim();
      if (setting.options) return [];
      if (value === '')
        return [[setting.id, tr('Ajoute au moins une adresse.', 'Add at least one address.')]];
      if (setting.isEmailList && !emailList.test(value))
        return [
          [
            setting.id,
            tr(
              'Écris des adresses valides, séparées par des virgules.',
              'Write valid addresses, separated by commas.',
            ),
          ],
        ];
      return [];
    }),
  );
  const isFilled = Object.keys(errors).length === 0;
  const names = missing.map((id) => services[id].name).join(', ');

  if (isDone)
    return (
      <EmptyState
        level={1}
        title={tr('AREA créé', 'AREA created')}
        body={
          isActive
            ? tr(`« ${say(template.name)} » est actif.`, `“${say(template.name)}” is running.`)
            : tr(
                `« ${say(template.name)} » est en pause. Active-le quand tu veux.`,
                `“${say(template.name)}” is paused. Turn it on whenever you want.`,
              )
        }
        action={
          <>
            <Button
              size="sm"
              label={tr('Voir mes AREA', 'See my AREAs')}
              onPress={() => go('#/areas')}
            />
            <Button
              variant="soft"
              size="sm"
              label={tr('Revenir au Store', 'Back to the Store')}
              onPress={() => go('#/store')}
            />
          </>
        }
      />
    );

  return (
    <>
      <Back href={`#/store/${template.id}`} label={tr('Le modèle', 'The model')} />
      <PosterTitle size="page">Installation</PosterTitle>
      {missing.length > 0 && (
        <Notice
          kind="danger"
          icon={Plug}
          title={tr(`${names} n’est pas connecté`, `${names} is not connected`)}
          body={tr(
            `Ce modèle en a besoin pour fonctionner. Reconnecte ${names}, puis reprends l’installation. Rien n’a été créé.`,
            `This model needs it to work. Reconnect ${names}, then resume the installation. Nothing was created.`,
          )}
        />
      )}
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          setIsTried(true);
          if (isFilled && missing.length === 0) setIsDone(true);
        }}
      >
        <StepSection
          number={1}
          title={tr('Tes comptes', 'Your accounts')}
          state={missing.length > 0 ? 'error' : 'done'}
          stateLabel={missing.length > 0 ? tr('à corriger', 'to fix') : tr('fait', 'done')}
        >
          {needed.map((id) => (
            <div key={id} className="flex flex-col items-start gap-3">
              <div className="w-full">
                <Select
                  label={tr(`Compte ${services[id].name}`, `${services[id].name} account`)}
                  placeholder={tr('Aucun compte connecté', 'No account connected')}
                  isDisabled={!linked.has(id)}
                  value={linked.has(id) ? (values[id] ?? null) : null}
                  onChange={set(id)}
                  options={accounts[id].map((p) => ({ id: say(p), label: say(p) }))}
                />
              </div>
              {!linked.has(id) && (
                <Button
                  size="sm"
                  icon={Plug}
                  label={tr(`Reconnecter ${services[id].name}`, `Reconnect ${services[id].name}`)}
                  onPress={() => connect(id)}
                />
              )}
            </div>
          ))}
        </StepSection>
        <StepSection
          number={2}
          title={tr('Les réglages à remplir', 'The settings to fill')}
          state={missing.length > 0 ? 'upcoming' : isFilled ? 'done' : 'current'}
          stateLabel={
            missing.length > 0
              ? tr('à venir', 'upcoming')
              : isFilled
                ? tr('fait', 'done')
                : tr('en cours', 'current')
          }
        >
          {missing.length > 0 ? (
            <Text variant="label" tone="muted">
              {tr(
                `Disponible une fois ${names} connecté.`,
                `Available once ${names} is connected.`,
              )}
            </Text>
          ) : template.settings.length === 0 ? (
            <Text variant="label" tone="muted">
              {tr('Ce modèle n’a aucun réglage.', 'This model has no setting.')}
            </Text>
          ) : (
            template.settings.map((setting) =>
              setting.options ? (
                <Select
                  key={setting.id}
                  label={say(setting.label)}
                  placeholder={tr('Choisir', 'Choose')}
                  value={values[setting.id] ?? null}
                  onChange={set(setting.id)}
                  options={setting.options.map((o) => ({ id: o, label: o }))}
                />
              ) : (
                <TextField
                  key={setting.id}
                  label={say(setting.label)}
                  {...(setting.placeholder !== undefined && { placeholder: setting.placeholder })}
                  value={values[setting.id] ?? ''}
                  onChange={set(setting.id)}
                  {...(isTried &&
                    errors[setting.id] !== undefined && { error: errors[setting.id] })}
                />
              ),
            )
          )}
        </StepSection>
        <StepSection
          number={3}
          title={tr('Confirmer', 'Confirm')}
          state="upcoming"
          stateLabel={tr('à venir', 'upcoming')}
        >
          {missing.length === 0 && (
            <>
              <Card variant="soft">
                <p className="type-body font-semibold">
                  {tr(
                    `On va créer l’AREA « ${say(template.name)} », relié à tes comptes. Il reste en pause tant que tu ne l’actives pas.`,
                    `We will create the AREA “${say(template.name)}”, linked to your accounts. It stays paused until you turn it on.`,
                  )}
                </p>
              </Card>
              <Switch
                label={tr('L’activer tout de suite', 'Turn it on right away')}
                showLabel
                isLabelFirst
                isSelected={isActive}
                onChange={setIsActive}
              />
            </>
          )}
          <Button
            type="submit"
            isFullWidth
            label={tr('Installer', 'Install')}
            isDisabled={missing.length > 0}
          />
          {missing.length > 0 && (
            <p className="text-center type-caption text-ink-2">
              {tr(
                `Il manque ${names} : rien ne sera créé.`,
                `${names} is missing: nothing will be created.`,
              )}
            </p>
          )}
        </StepSection>
      </form>
      <div className="w-full max-w-[380px]">
        <TemplateCard
          size="lg"
          level={2}
          overline={tr('Modèle du Store AREA', 'Model of the AREA store')}
          name={say(template.name)}
          {...(missing.length === 0 && { tone: template.tone })}
          chain={<FlowChain steps={flow(template.chain)} summary={chainText(template.chain)} />}
        />
      </div>
    </>
  );
}

const placeOf = (href: string): Place | undefined => {
  const [, page, id, step] = href.split('/');
  if (page !== 'store') return undefined;
  if (id === undefined) return { tab: 'models' };
  if (id === 'share') return undefined;
  return { template: id, isInstalling: step === 'install' };
};

function StoreScreen({
  lang: forced,
  initialPlace = { tab: 'models' },
  initialView = 'ready',
  initialQuery = '',
  initialAddress,
  initialSources = ['guild', 'school'],
  isSubmitted = false,
  onNavigate,
}: StoreScreenProps) {
  const [lang] = useWebLang(forced);
  const tr: Tr = (fr, en) => (lang === 'fr' ? fr : en);
  const say: Say = (pair) => pair[lang === 'fr' ? 0 : 1];

  const [place, setPlace] = useState<Place>(initialPlace);
  const [view, setView] = useState(initialView);
  const [query, setQuery] = useState(initialQuery);
  const [sources, setSources] = useState<readonly Source[]>(() =>
    sourceCatalogue.filter((s) => initialSources.includes(s.id)),
  );
  const [browsed, setBrowsed] = useState<Source>();
  const [isAdding, setIsAdding] = useState(initialAddress !== undefined);
  const [removing, setRemoving] = useState<Source>();
  const [linked, setLinked] = useState<ReadonlySet<ServiceId>>(
    () => new Set((Object.keys(services) as ServiceId[]).filter((id) => id !== 'twitch')),
  );

  const go = (href: string) => {
    const next = placeOf(href);
    if (next) setPlace(next);
    else if (onNavigate) onNavigate(href);
    else void openScreen(href);
  };
  const connected = (content: ReactNode) => (
    <Connection tr={tr} isLost={view === 'offline'} retry={() => setView('ready')}>
      {content}
    </Connection>
  );
  const shared: Shared = {
    tr,
    say,
    linked,
    connect: (id) => setLinked((all) => new Set([...all, id])),
    go,
  };

  const template =
    'template' in place
      ? [...templates, ...externalTemplates].find((t) => t.id === place.template)
      : undefined;

  if (template)
    return (
      <WebFrame current="store" lang={lang} onNavigate={go}>
        {'isInstalling' in place && place.isInstalling ? (
          <Install
            key={template.id}
            shared={shared}
            template={template}
            isSubmitted={isSubmitted}
          />
        ) : (
          <Model shared={shared} template={template} />
        )}
      </WebFrame>
    );

  return (
    <WebFrame current="store" lang={lang} onNavigate={go}>
      <div className="flex flex-col items-start gap-6">
        <PosterTitle size="giant">Store</PosterTitle>
        <p className="max-w-[52ch] text-[1.25rem] leading-[1.4] font-semibold">
          {tr(
            'Des AREA prêts à installer. Tu les relies à tes comptes, tu changes ce que tu veux.',
            'Ready-made AREAs. You link them to your accounts and change what you want.',
          )}
        </p>
      </div>
      <Tabs
        variant="pills"
        label={tr('Rubriques du Store', 'Sections of the Store')}
        selected={'tab' in place ? place.tab : 'models'}
        onChange={(id) => {
          if (id !== 'share') setPlace({ tab: id as Tab });
        }}
        items={[
          {
            id: 'models',
            label: tr('Modèles', 'Models'),
            content: connected(
              <Models
                shared={shared}
                query={query}
                setQuery={setQuery}
                view={view}
                source={browsed}
                clearSource={() => setBrowsed(undefined)}
              />,
            ),
          },
          {
            id: 'services',
            label: 'Services',
            content: connected(<Services shared={shared} />),
          },
          {
            id: 'sources',
            label: 'Sources',
            content: connected(
              <Sources
                shared={shared}
                sources={sources}
                view={(source) => {
                  setBrowsed(source);
                  setQuery('');
                  setPlace({ tab: 'models' });
                }}
                onAdd={() => setIsAdding(true)}
                onRemove={setRemoving}
              />,
            ),
          },
          { id: 'share', label: tr('Partager', 'Share'), href: '#/share' },
        ]}
      />
      {isAdding && (
        <AddStore
          tr={tr}
          {...(initialAddress !== undefined && { initialAddress })}
          listed={sources}
          onClose={() => setIsAdding(false)}
          onAdd={(source) => {
            setSources((all) => [...all, source]);
            setIsAdding(false);
          }}
        />
      )}
      <Dialog
        isDanger
        isOpen={removing !== undefined}
        onOpenChange={(isOpen) => {
          if (!isOpen) setRemoving(undefined);
        }}
        title={tr('Retirer ce store ?', 'Remove this store?')}
        actions={
          <>
            <Button
              variant="soft"
              size="sm"
              label={tr('Annuler', 'Cancel')}
              onPress={() => setRemoving(undefined)}
            />
            <Button
              variant="danger"
              size="sm"
              icon={Trash2}
              label={tr('Retirer le store', 'Remove the store')}
              onPress={() => {
                setSources((all) => all.filter((s) => s.id !== removing?.id));
                if (browsed?.id === removing?.id) setBrowsed(undefined);
                setRemoving(undefined);
              }}
            />
          </>
        }
      >
        <Text>
          {tr(
            `Les modèles de « ${removing?.name ?? ''} » disparaissent de ton Store. Les AREA déjà installés restent.`,
            `The models of “${removing?.name ?? ''}” leave your Store. AREAs already installed stay.`,
          )}
        </Text>
      </Dialog>
    </WebFrame>
  );
}

const meta = {
  title: 'Web/Screens/Store',
  component: StoreScreen,
  ...webMeta,
} satisfies Meta<typeof StoreScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { render: (args) => <StoreScreen {...args} /> };
export const English: Story = { args: { lang: 'en' } };
export const Loading: Story = { args: { initialView: 'loading' } };
export const Offline: Story = { args: { initialView: 'offline' } };
export const NoResult: Story = { args: { initialQuery: 'Notion' } };
export const ModelPage: Story = {
  args: { initialPlace: { template: 'live' } },
};
export const Installation: Story = {
  args: { initialPlace: { template: 'release', isInstalling: true }, isSubmitted: true },
};
export const MissingService: Story = {
  args: { initialPlace: { template: 'live', isInstalling: true } },
};
export const ServicesTab: Story = { args: { initialPlace: { tab: 'services' } } };
export const SourcesTab: Story = { args: { initialPlace: { tab: 'sources' } } };
export const AddSource: Story = {
  args: {
    initialPlace: { tab: 'sources' },
    initialSources: ['school'],
    initialAddress: 'https://modeles.guilde.example/store.json',
  },
};
export const AddSourceUnsupported: Story = {
  args: {
    initialPlace: { tab: 'sources' },
    initialAddress: 'https://www.guilde.example/streamers',
  },
};
export const AddSourceUnreachable: Story = {
  args: {
    initialPlace: { tab: 'sources' },
    initialAddress: 'https://modeles.example.org/store.json',
  },
};
export const Tablet820: Story = atWidth('tablet820');
export const Phone390: Story = atWidth('phone390');
export const Phone320: Story = atWidth('phone320');
