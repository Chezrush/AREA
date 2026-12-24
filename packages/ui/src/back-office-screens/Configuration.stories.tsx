import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Check,
  CircleCheck,
  History,
  Link2,
  Pencil,
  Plus,
  RefreshCw,
  Settings,
} from 'lucide-react';
import { useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Chip } from '../components/Chip';
import { Dialog } from '../components/Dialog';
import { NumberStepper } from '../components/NumberStepper';
import { PageHeader } from '../components/PageHeader';
import { Select } from '../components/Select';
import { SettingList, SettingRow } from '../components/SettingRow';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { AdminFrame, screenMeta } from './frame';
import { LoadError, NotInRole, RoleBanner, useToasts, useView, type View } from './list-kit';
import { Action, atWidth, ConfirmDialog, LoadingCards } from './screen-kit';

const defaults = {
  signUp: true,
  language: 'fr',
  attempts: 5,
  firstDelay: 30,
  maxDelay: 15,
  retention: 90,
  store: 'https://store.area.example',
  stores: [] as string[],
};

type Values = typeof defaults;

const installed: Values = {
  ...defaults,
  stores: ['https://models.studio-lea.example', 'https://store.area-community.example'],
};

const numbers = [
  {
    key: 'attempts',
    title: 'Number of attempts',
    description: 'Before a run fails for good.',
    note: 'Default: 5 · from 1 to 10',
    unit: 'attempts',
    min: 1,
    max: 10,
  },
  {
    key: 'firstDelay',
    title: 'Delay before the first retry',
    description: 'Doubled at each attempt.',
    note: 'Default: 30 s · from 10 s to 5 min',
    unit: 's',
    min: 10,
    max: 300,
  },
  {
    key: 'maxDelay',
    title: 'Longest delay between two attempts',
    description: 'The doubling stops at this ceiling.',
    note: 'Default: 15 min · from 1 min to 1 h',
    unit: 'min',
    min: 1,
    max: 60,
  },
  {
    key: 'retention',
    title: 'History retention',
    description: 'Older runs are deleted every night.',
    note: 'Default: 90 days · from 7 to 365 days',
    unit: 'days',
    min: 7,
    max: 365,
  },
] as const;

interface ConfigurationProps {
  initialView?: View;
  viewer?: 'admin' | 'readonly' | 'support';
  initialChanges?: Partial<Values>;
  isConfirming?: boolean;
}

function ConfigurationScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialChanges = {},
  isConfirming = false,
}: ConfigurationProps) {
  const start = initialView === 'empty' ? defaults : installed;
  const [saved, setSaved] = useState<Values>(start);
  const [draft, setDraft] = useState<Values>({ ...start, ...initialChanges });
  const [confirming, setConfirming] = useState(isConfirming);
  const [adding, setAdding] = useState(false);
  const [address, setAddress] = useState('https://');
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();
  const isReadOnly = viewer === 'readonly';
  const set = <K extends keyof Values>(key: K, value: Values[K]) =>
    setDraft((all) => ({ ...all, [key]: value }));

  const changes = [
    draft.signUp !== saved.signUp && {
      icon: Pencil,
      text: `Sign-up: ${saved.signUp ? 'open' : 'closed'} → ${draft.signUp ? 'open' : 'closed'}.`,
    },
    draft.language !== saved.language && {
      icon: Pencil,
      text: `Default language: ${saved.language} → ${draft.language}.`,
    },
    ...numbers.map(
      (number) =>
        draft[number.key] !== saved[number.key] && {
          icon: number.key === 'retention' ? History : RefreshCw,
          text: `${number.title}: ${saved[number.key]} → ${draft[number.key]} ${number.unit}.`,
        },
    ),
    draft.store !== saved.store && { icon: Link2, text: `Official store: ${draft.store}.` },
    draft.stores.join() !== saved.stores.join() && {
      icon: Link2,
      text: `Allowed external stores: ${draft.stores.length}.`,
    },
  ].filter((change) => change !== false);
  const count = changes.length;
  const storeError = draft.store.startsWith('https://')
    ? undefined
    : 'The address must start with https://.';
  const changed = (key: keyof Values) =>
    draft[key] !== defaults[key] && key !== 'stores' ? (
      <StatusBadge kind="live" icon={Pencil} label="Changed" />
    ) : undefined;

  if (viewer === 'support')
    return (
      <AdminFrame current="configuration" viewer="support">
        <RoleBanner role={viewer} />
        <NotInRole section="Configuration" roles="Ops, Read only and Administrator" />
      </AdminFrame>
    );

  return (
    <AdminFrame current="configuration" viewer={viewer}>
      {isReadOnly && <RoleBanner role={viewer} />}
      <PageHeader
        title="Configuration"
        intro="Settings of the whole product, web and mobile."
        actions={
          view === 'ready' && (
            <Action
              label={`Save ${count} change${count === 1 ? '' : 's'}`}
              icon={Check}
              size="sm"
              isDisabled={count === 0 || storeError !== undefined}
              lockedReason={isReadOnly ? 'Reserved for the Ops role' : undefined}
              onPress={() => setConfirming(true)}
            />
          )
        }
      />
      {view === 'error' && (
        <LoadError what="The configuration" reference="adm-c1z5y" onRetry={retry} />
      )}
      {view === 'loading' && <LoadingCards label="Loading the configuration" />}
      {(view === 'ready' || view === 'empty') && (
        <>
          {count > 0 && (
            <Banner
              icon={Pencil}
              tone="outline"
              title={`${count} unsaved change${count === 1 ? '' : 's'}`}
              isLive
            >
              {changes.map((change) => change.text).join(' ')}
            </Banner>
          )}
          {count === 0 && JSON.stringify(saved) === JSON.stringify(defaults) && (
            <Banner icon={CircleCheck} title="Everything has its default value.">
              Nothing was changed since the installation.
            </Banner>
          )}
          <SettingList label="Settings">
            <SettingRow
              title="Sign-up"
              description="Open: anyone can create an account. Closed: only by invitation."
              note="Default: open"
            >
              {() => (
                <Switch
                  label={draft.signUp ? 'Open' : 'Closed'}
                  showLabel
                  isSelected={draft.signUp}
                  isDisabled={isReadOnly}
                  onChange={(value) => set('signUp', value)}
                />
              )}
            </SettingRow>
            <SettingRow
              title="Default language"
              description="For new accounts and for notifications without a version in the reader's language."
              note="Default: French"
            >
              {() => (
                <Select
                  label="Default language"
                  isLabelVisible={false}
                  placeholder="Choose"
                  value={draft.language}
                  isDisabled={isReadOnly}
                  onChange={(value) => set('language', value)}
                  options={[
                    { id: 'fr', label: 'French' },
                    { id: 'en', label: 'English' },
                  ]}
                />
              )}
            </SettingRow>
            {numbers.map((number) => (
              <SettingRow
                key={number.key}
                title={number.title}
                description={number.description}
                note={number.note}
                badge={changed(number.key)}
              >
                {({ labelledBy, describedBy }) => (
                  <NumberStepper
                    aria-labelledby={labelledBy}
                    aria-describedby={describedBy}
                    value={draft[number.key]}
                    minValue={number.min}
                    maxValue={number.max}
                    unit={number.unit}
                    isDisabled={isReadOnly}
                    decrementLabel="Decrease"
                    incrementLabel="Increase"
                    onChange={(value) => set(number.key, value)}
                  />
                )}
              </SettingRow>
            ))}
            <SettingRow
              title="Address of the official store"
              description="The templates offered to everyone."
              note="Default: https://store.area.example · https only"
            >
              {() => (
                <TextField
                  label="Official store address"
                  isLabelHidden
                  icon={Link2}
                  value={draft.store}
                  isReadOnly={isReadOnly}
                  onChange={(value) => set('store', value)}
                  {...(storeError && { error: storeError })}
                />
              )}
            </SettingRow>
            <SettingRow
              title="Allowed external stores"
              description="Users can only add these. An external store only holds templates."
              note="Default: none"
            >
              {() => (
                <div className="flex flex-col items-start gap-2">
                  {draft.stores.length === 0 && (
                    <Text tone="muted">None: only the official store is offered.</Text>
                  )}
                  {draft.stores.map((store) =>
                    isReadOnly ? (
                      <Chip key={store} label={store} variant="field" />
                    ) : (
                      <Chip
                        key={store}
                        label={store}
                        variant="field"
                        removeLabel={`Remove ${store}`}
                        onRemove={() =>
                          set(
                            'stores',
                            draft.stores.filter((item) => item !== store),
                          )
                        }
                      />
                    ),
                  )}
                  <Button
                    label="Allow a store"
                    icon={Plus}
                    variant="soft"
                    size="sm"
                    isDisabled={isReadOnly}
                    onPress={() => setAdding(true)}
                  />
                </div>
              )}
            </SettingRow>
          </SettingList>
        </>
      )}
      <Dialog
        isOpen={adding}
        onOpenChange={setAdding}
        title="Allow a store"
        icon={Link2}
        actions={
          <>
            <Button label="Cancel" variant="soft" size="sm" onPress={() => setAdding(false)} />
            <Button
              label="Add to the list"
              size="sm"
              isDisabled={!/^https:\/\/.+\..+/.test(address)}
              onPress={() => {
                set('stores', [...draft.stores, address]);
                setAddress('https://');
                setAdding(false);
              }}
            />
          </>
        }
      >
        <TextField
          label="Address of the store"
          type="url"
          value={address}
          onChange={setAddress}
          hint="https only."
        />
      </Dialog>
      {confirming && (
        <ConfirmDialog
          title={`Save ${count} change${count === 1 ? '' : 's'}?`}
          icon={Settings}
          confirmLabel="Save"
          facts={changes}
          onClose={() => setConfirming(false)}
          onConfirm={() => {
            setSaved(draft);
            setConfirming(false);
            say('Configuration saved');
          }}
        />
      )}
      {region}
    </AdminFrame>
  );
}

const meta = { title: 'Back-office/Screens/Configuration', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

const pending = { attempts: 4, retention: 180 };

export const Default: Story = { render: () => <ConfigurationScreen initialChanges={pending} /> };
export const Confirmation: Story = {
  render: () => <ConfigurationScreen initialChanges={pending} isConfirming />,
};
export const Loading: Story = { render: () => <ConfigurationScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <ConfigurationScreen initialView="error" /> };
export const Empty: Story = { render: () => <ConfigurationScreen initialView="empty" /> };
export const ReadOnly: Story = {
  render: () => <ConfigurationScreen viewer="readonly" initialChanges={pending} />,
};
export const Support: Story = { render: () => <ConfigurationScreen viewer="support" /> };
export const Phone390: Story = {
  ...atWidth('phone390'),
  render: () => <ConfigurationScreen initialChanges={pending} />,
};
