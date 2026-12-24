import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  CircleAlert,
  CircleCheck,
  History,
  Layers,
  LayoutGrid,
  Lock,
  Moon,
  Plus,
  Unplug,
} from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { Platform, Pressable, ScrollView, Text as SystemText, View } from 'react-native';
import { Button } from '../components/Button';
import { Heading } from '../components/Heading';
import { KeyValue } from '../components/KeyValue';
import { LockWidget } from '../components/LockWidget';
import { Logo } from '../components/Logo';
import {
  MessageWidget,
  ReconnectWidget,
  RunsWidget,
  SummaryWidget,
  SwitchWidget,
  WidgetAppearance,
  type WidgetColours,
  type WidgetSize,
} from '../components/Widget';
import { type Lang, useCopy } from './frame';
import {
  Format,
  Gallery,
  galleryParameters,
  Shelf,
  useOpens,
  useStoryLang,
} from './widget-gallery';
import {
  gmail,
  latestRuns,
  reconnectPoints,
  summaryRuns,
  triageRuns,
  twitch,
  type WidgetCopy,
  widgetCopy,
} from './widget-sample';

const isAndroid = () => Platform.OS === 'android';
const sizeNames = { small: '2 × 2', medium: '4 × 2', large: '4 × 4' };

interface Kit {
  t: WidgetCopy;
  open: (screen: keyof WidgetCopy['screens']) => () => void;
}

/** A gallery with its state: the texts, and where a touch leads. */
function Page({
  lang,
  title,
  children,
}: {
  lang: Lang | undefined;
  title: (t: WidgetCopy) => string;
  children: (kit: Kit) => ReactNode;
}) {
  useStoryLang(lang);
  const t = useCopy(widgetCopy);
  const [opened, openStory] = useOpens();
  const targets = {
    area: ['areadetail'],
    run: ['run'],
    history: ['history'],
    historyFailed: ['history'],
    services: ['services'],
    signIn: ['signin'],
    web: ['home'],
  } as const;
  const open = (screen: keyof WidgetCopy['screens']) => () =>
    openStory(t.screens[screen], targets[screen][0]);
  const system = isAndroid() ? 'Android' : 'iOS';
  return (
    <Gallery title={`${title(t)}, ${system}`} opened={opened} openedLabel={t.opens}>
      {children({ t, open })}
    </Gallery>
  );
}

/** One row of a board: the same state in every format of the platform. */
function Formats({
  title,
  t,
  sizes,
  children,
}: {
  title: string;
  t: WidgetCopy;
  sizes: WidgetSize[];
  children: (size: WidgetSize) => ReactNode;
}) {
  return (
    <Shelf title={title}>
      {(isAndroid() ? (['small', 'medium', 'large'] as const) : sizes).map((size) => (
        <Format key={size} name={isAndroid() ? sizeNames[size] : t.sizes[size]}>
          {children(size)}
        </Format>
      ))}
    </Shelf>
  );
}

/** The wallpaper under the widgets of the lock screen, drawn in one white by the system. */
function LockShelf({
  title,
  t,
  children,
}: {
  title: string;
  t: WidgetCopy;
  children: ReactNode[];
}) {
  return (
    <Shelf title={`${t.lock} · ${title}`}>
      {(['circular', 'rectangular', 'inline'] as const).map((shape, i) => (
        <Format key={shape} name={t.shapes[shape]}>
          <View style={{ padding: 10, borderRadius: 20, backgroundColor: '#173943' }}>
            {children[i]}
          </View>
        </Format>
      ))}
    </Shelf>
  );
}

const signedOut = (size: WidgetSize, t: WidgetCopy, description: string, onPress: () => void) => (
  <MessageWidget
    size={size}
    icon={Lock}
    eyebrow="AREA"
    title={t.signIn}
    description={description}
    isSignedOut
    onPress={onPress}
  />
);

interface Props {
  lang?: Lang;
}

function SummaryBoard({ lang }: Props) {
  return (
    <Page lang={lang} title={(t) => t.summary}>
      {({ t, open }) => {
        const summary = (size: WidgetSize, stale?: string) => (
          <SummaryWidget
            size={size}
            title={t.today}
            failures={{ value: 1, label: t.failure }}
            successes={{ value: 9, label: t.successes }}
            active={{ value: 2, label: t.active, icon: Layers }}
            headline={t.headline}
            caption={t.caption}
            {...(stale !== undefined && { staleLabel: stale })}
            runs={summaryRuns(t)}
            runsLabel={t.listTitle}
            onPress={open('historyFailed')}
          />
        );
        return (
          <>
            <Formats title={t.normal} t={t} sizes={['small', 'medium']}>
              {(size) => summary(size)}
            </Formats>
            <Formats title={t.empty} t={t} sizes={['small', 'medium']}>
              {(size) => (
                <MessageWidget
                  size={size}
                  eyebrow={t.today}
                  {...(size === 'large' && { icon: Moon })}
                  title={size === 'small' ? t.nothing : t.nothingRan}
                  description={size === 'small' ? t.nothingLine : t.ready}
                  isPoster
                  onPress={open('history')}
                />
              )}
            </Formats>
            <Formats title={t.signedOut} t={t} sizes={['small', 'medium']}>
              {(size) => signedOut(size, t, t.seeSummary, open('signIn'))}
            </Formats>
            <Formats title={t.stale} t={t} sizes={['small', 'medium']}>
              {(size) => summary(size, size === 'small' ? t.ago : t.updated)}
            </Formats>
            {!isAndroid() && (
              <>
                <LockShelf title={t.normal} t={t}>
                  <LockWidget
                    shape="circular"
                    icon={CircleAlert}
                    value="1"
                    caption={t.lockShort}
                    label={t.lockFailure}
                  />
                  <LockWidget
                    shape="rectangular"
                    icon={CircleAlert}
                    title={t.lockFailure}
                    detail={t.lockCounts}
                    label={`${t.lockFailure}, ${t.lockCounts}`}
                  />
                  <LockWidget
                    shape="inline"
                    icon={CircleAlert}
                    title={t.lockInline}
                    label={t.lockInline}
                  />
                </LockShelf>
                <LockShelf title={t.empty} t={t}>
                  <LockWidget
                    shape="circular"
                    value="0"
                    caption={t.lockRuns}
                    label={t.lockNothingInline}
                  />
                  <LockWidget
                    shape="rectangular"
                    title={t.lockNothing}
                    detail={t.lockNothingDetail}
                    label={`${t.lockNothing} ${t.lockNothingDetail}`}
                  />
                  <LockWidget
                    shape="inline"
                    icon={Layers}
                    title={t.lockNothingInline}
                    label={t.lockNothingInline}
                  />
                </LockShelf>
                <LockShelf title={t.signedOut} t={t}>
                  <LockWidget
                    shape="circular"
                    icon={Lock}
                    caption="AREA"
                    label={t.lockSignInline}
                  />
                  <LockWidget
                    shape="rectangular"
                    icon={Lock}
                    title="AREA"
                    detail={t.lockSignIn}
                    label={t.lockSignIn}
                  />
                  <LockWidget
                    shape="inline"
                    icon={Lock}
                    title={t.lockSignInline}
                    label={t.lockSignInline}
                  />
                </LockShelf>
                <LockShelf title={t.stale} t={t}>
                  <LockWidget
                    shape="circular"
                    icon={CircleAlert}
                    value="1"
                    caption={t.ago}
                    label={`${t.lockFailure}, ${t.ago}`}
                  />
                  <LockWidget
                    shape="rectangular"
                    icon={CircleAlert}
                    title={t.lockFailure}
                    detail={t.lockCounts}
                    staleLabel={t.ago}
                    label={`${t.lockFailure}, ${t.lockCounts}, ${t.ago}`}
                  />
                  <LockWidget
                    shape="inline"
                    icon={CircleAlert}
                    title={`${t.lockInline} · ${t.ago}`}
                    label={`${t.lockInline}, ${t.ago}`}
                  />
                </LockShelf>
              </>
            )}
          </>
        );
      }}
    </Page>
  );
}

function RunsBoard({ lang }: Props) {
  const all: WidgetSize[] = ['small', 'medium', 'large'];
  return (
    <Page lang={lang} title={(t) => t.runsTitle}>
      {({ t, open }) => {
        const runs = (size: WidgetSize, stale?: string) => (
          <RunsWidget
            size={size}
            title={t.runsTitle}
            runs={latestRuns(t)}
            mark={gmail}
            {...(stale !== undefined && { staleLabel: stale })}
            onPress={open('run')}
          />
        );
        return (
          <>
            <Formats title={t.normal} t={t} sizes={all}>
              {(size) => runs(size)}
            </Formats>
            <Formats title={t.empty} t={t} sizes={all}>
              {(size) => (
                <MessageWidget
                  size={size}
                  eyebrow={t.runsTitle}
                  {...(size === 'large' && { icon: History })}
                  title={t.neverRan}
                  description={t.neverRanBody}
                  onPress={open('history')}
                />
              )}
            </Formats>
            <Formats title={t.signedOut} t={t} sizes={all}>
              {(size) => signedOut(size, t, t.seeRuns, open('signIn'))}
            </Formats>
            <Formats title={t.stale} t={t} sizes={all}>
              {(size) => runs(size, size === 'small' ? t.ago : t.updated)}
            </Formats>
          </>
        );
      }}
    </Page>
  );
}

function SwitchBoard({ lang }: Props) {
  // One switch for every format: they all show the same AREA.
  const [isOn, setOn] = useState(true);
  return (
    <Page lang={lang} title={(t) => t.switchTitle}>
      {({ t, open }) => {
        const toggle = (size: WidgetSize, on: boolean, stale?: string) => (
          <SwitchWidget
            size={size}
            name={t.triage}
            tone="curacao"
            isOn={on}
            stateLabel={on ? t.on : t.off}
            toggleLabel={t.toggle}
            onToggle={() => setOn(!on)}
            detail={t.onGitHub}
            lastRun={t.last}
            {...(stale !== undefined && { staleLabel: stale })}
            runs={triageRuns(t)}
            onPress={open('area')}
          />
        );
        const two: WidgetSize[] = ['small', 'medium'];
        return (
          <>
            <Formats title={isOn ? t.normal : t.paused} t={t} sizes={two}>
              {(size) => toggle(size, isOn)}
            </Formats>
            <Formats title={t.empty} t={t} sizes={two}>
              {(size) => (
                <MessageWidget
                  size={size}
                  icon={size === 'large' ? Layers : Plus}
                  title={t.noArea}
                  description={t.noAreaBody}
                  onPress={open('web')}
                />
              )}
            </Formats>
            <Formats title={t.signedOut} t={t} sizes={two}>
              {(size) => signedOut(size, t, t.seeArea, open('signIn'))}
            </Formats>
            <Formats title={t.stale} t={t} sizes={two}>
              {(size) => toggle(size, isOn, size === 'small' ? t.ago : t.updated)}
            </Formats>
          </>
        );
      }}
    </Page>
  );
}

function ReconnectBoard({ lang }: Props) {
  const [isConnected, setConnected] = useState(false);
  const two: WidgetSize[] = ['small', 'medium'];
  return (
    <Page lang={lang} title={(t) => t.reconnectTitle}>
      {({ t, open }) => {
        const connected = (size: WidgetSize) => (
          <MessageWidget
            size={size}
            eyebrow={t.services}
            icon={size === 'large' ? CircleCheck : LayoutGrid}
            title={t.allConnected}
            description={size === 'small' ? t.nothingToDo : t.sixConnected}
            isResolved
            onPress={open('services')}
          />
        );
        const broken = (size: WidgetSize, stale?: string) =>
          isConnected ? (
            connected(size)
          ) : (
            <ReconnectWidget
              size={size}
              stateLabel={t.toReconnect}
              service="Twitch"
              mark={twitch}
              detail={size === 'small' ? t.paused1 : t.removed}
              actionLabel={t.reconnect}
              points={reconnectPoints(t)}
              {...(stale !== undefined && { staleLabel: stale })}
              onReconnect={() => setConnected(true)}
              onPress={open('services')}
            />
          );
        return (
          <>
            <Formats title={t.normal} t={t} sizes={two}>
              {(size) => broken(size)}
            </Formats>
            <Formats title={t.empty} t={t} sizes={two}>
              {connected}
            </Formats>
            <Formats title={t.signedOut} t={t} sizes={two}>
              {(size) => signedOut(size, t, t.seeServices, open('signIn'))}
            </Formats>
            <Formats title={t.stale} t={t} sizes={two}>
              {(size) => broken(size, size === 'small' ? t.ago : t.updated)}
            </Formats>
            {!isAndroid() && (
              <>
                <LockShelf title={isConnected ? t.empty : t.normal} t={t}>
                  {isConnected ? (
                    <LockWidget
                      shape="circular"
                      icon={CircleCheck}
                      caption={t.connected}
                      label={t.servicesConnected}
                    />
                  ) : (
                    <LockWidget
                      shape="circular"
                      icon={Unplug}
                      value="Tw"
                      caption={t.expired}
                      label={t.lockReconnect}
                    />
                  )}
                  <LockWidget
                    shape="rectangular"
                    icon={isConnected ? CircleCheck : Unplug}
                    title={isConnected ? t.services : t.lockReconnect}
                    detail={isConnected ? t.allConnected : t.paused1}
                    label={isConnected ? t.servicesConnected : `${t.lockReconnect}, ${t.paused1}`}
                  />
                  <LockWidget
                    shape="inline"
                    icon={isConnected ? CircleCheck : Unplug}
                    title={isConnected ? t.servicesConnected : t.lockReconnect}
                    label={isConnected ? t.servicesConnected : t.lockReconnect}
                  />
                </LockShelf>
                <LockShelf title={t.signedOut} t={t}>
                  <LockWidget
                    shape="circular"
                    icon={Lock}
                    caption="AREA"
                    label={t.lockSignInline}
                  />
                  <LockWidget
                    shape="rectangular"
                    icon={Lock}
                    title="AREA"
                    detail={t.lockServices}
                    label={t.lockServices}
                  />
                  <LockWidget
                    shape="inline"
                    icon={Lock}
                    title={t.lockSignInline}
                    label={t.lockSignInline}
                  />
                </LockShelf>
                <LockShelf title={t.stale} t={t}>
                  <LockWidget
                    shape="circular"
                    icon={Unplug}
                    value="Tw"
                    caption={t.ago}
                    label={`${t.lockReconnect}, ${t.ago}`}
                  />
                  <LockWidget
                    shape="rectangular"
                    icon={Unplug}
                    title={t.lockReconnect}
                    detail={t.paused1}
                    staleLabel={t.ago}
                    label={`${t.lockReconnect}, ${t.paused1}, ${t.ago}`}
                  />
                  <LockWidget
                    shape="inline"
                    icon={Unplug}
                    title={`${t.lockReconnect} · ${t.ago}`}
                    label={`${t.lockReconnect}, ${t.ago}`}
                  />
                </LockShelf>
              </>
            )}
          </>
        );
      }}
    </Page>
  );
}

const colourCopy = {
  fr: {
    tinted: 'Rendu teinté',
    dynamic: 'Couleurs dynamiques',
    showDesign: 'Voir les couleurs AREA',
    showSystem: 'Voir les couleurs du système',
    home: 'Widgets en situation',
    lockScreen: 'Écran de verrouillage',
    date: 'Samedi 19 déc.',
    lockDate: 'Sam. 19',
    weather: '8 °C · Nuageux',
    apps: ['Agenda', 'Photos', 'Musique'],
    search: 'Rechercher',
    resize: 'Redimensionner les dernières exécutions',
    resizeHint:
      'Tire sur les poignées : de 2 × 2 à 4 × 4. Le widget passe d’une ligne à trois, puis à sept.',
    startResize: 'Redimensionner',
    stopResize: 'Terminer',
    torch: 'Lampe torche',
    camera: 'Appareil photo',
  },
  en: {
    tinted: 'Tinted rendering',
    dynamic: 'Dynamic colours',
    showDesign: 'Show the AREA colours',
    showSystem: 'Show the system colours',
    home: 'Widgets in place',
    lockScreen: 'Lock screen',
    date: 'Saturday 19 Dec.',
    lockDate: 'Sat 19',
    weather: '8 °C · Cloudy',
    apps: ['Calendar', 'Photos', 'Music'],
    search: 'Search',
    resize: 'Resize the latest runs',
    resizeHint:
      'Drag the handles, from 2 × 2 to 4 × 4: the widget shows one run, three, then seven.',
    startResize: 'Resize',
    stopResize: 'Done',
    torch: 'Torch',
    camera: 'Camera',
  },
};

/** The same widgets under the colours of the system, one tap away from those of the design. */
function ColoursBoard({ lang, colours }: Props & { colours: WidgetColours }) {
  const c = useCopy(colourCopy);
  const [isSystem, setSystem] = useState(true);
  return (
    <Page lang={lang} title={() => c[colours]}>
      {({ t, open }) => (
        <>
          <Button
            variant="soft"
            size="sm"
            label={isSystem ? c.showDesign : c.showSystem}
            onPress={() => setSystem(!isSystem)}
          />
          <WidgetAppearance colours={isSystem ? colours : undefined}>
            <View
              style={{
                flexDirection: 'row',
                flexWrap: 'wrap',
                gap: 20,
                padding: 20,
                borderRadius: 28,
                backgroundColor: colours === 'tinted' ? '#0C1220' : '#C9D5B5',
              }}
            >
              <SwitchWidget
                size="small"
                name={t.triage}
                tone="curacao"
                isOn
                stateLabel={t.on}
                toggleLabel={t.toggle}
                lastRun={t.last}
                onPress={open('area')}
              />
              <SwitchWidget
                size="medium"
                name={t.triage}
                tone="curacao"
                isOn
                stateLabel={t.on}
                toggleLabel={t.toggle}
                detail={t.onGitHub}
                lastRun={t.last}
                onPress={open('area')}
              />
              {(['small', 'medium', 'large'] as const).map((size) => (
                <RunsWidget
                  key={size}
                  size={size}
                  title={t.runsTitle}
                  runs={latestRuns(t)}
                  mark={colours === 'tinted' ? undefined : gmail}
                  onPress={open('run')}
                />
              ))}
              {(['small', 'medium'] as const).map((size) => (
                <SummaryWidget
                  key={size}
                  size={size}
                  title={t.today}
                  failures={{ value: 1, label: t.failure }}
                  successes={{ value: 9, label: t.successes }}
                  active={{ value: 2, label: t.active, icon: Layers }}
                  headline={t.headline}
                  caption={t.caption}
                  onPress={open('historyFailed')}
                />
              ))}
              {(['small', 'medium'] as const).map((size) => (
                <ReconnectWidget
                  key={size}
                  size={size}
                  stateLabel={t.toReconnect}
                  service="Twitch"
                  mark={twitch}
                  detail={size === 'small' ? t.paused1 : t.removed}
                  actionLabel={t.reconnect}
                  onReconnect={open('services')}
                  onPress={open('services')}
                />
              ))}
            </View>
          </WidgetAppearance>
        </>
      )}
    </Page>
  );
}

const white = '#FFFFFF';

/** Writing of the system over a wallpaper: not a text of the application. */
function OnWallpaper({
  text,
  size = 14,
  weight = '500',
}: {
  text: string;
  size?: number;
  weight?: '500' | '600' | '700';
}) {
  return (
    <SystemText style={{ color: white, fontSize: size, fontWeight: weight, textAlign: 'center' }}>
      {text}
    </SystemText>
  );
}

/** The phone of a board: wallpaper and system bars are scenery, the widgets are ours. */
function Phone({ ground, children }: { ground: string; children: ReactNode }) {
  const [width, height] = isAndroid() ? [412, 915] : [393, 852];
  return (
    <View
      style={{
        width,
        height,
        overflow: 'hidden',
        borderRadius: isAndroid() ? 34 : 52,
        borderWidth: 6,
        borderColor: '#000000',
        backgroundColor: ground,
      }}
    >
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', padding: 18 }}>
        <OnWallpaper weight="600" text="9:41" />
        <OnWallpaper size={12} text="●●●" />
      </View>
      {children}
    </View>
  );
}

/** A widget on the home screen, with the name of its app under it. */
function Placed({ children }: { children: ReactNode }) {
  return (
    <View style={{ gap: 4 }}>
      {children}
      <OnWallpaper size={12} text="AREA" />
    </View>
  );
}

const appColours = ['#3B5560', '#5B4A63', '#61533A'];

function Apps({ names, onArea }: { names: string[]; onArea: () => void }) {
  return (
    <View style={{ flexDirection: 'row', justifyContent: 'space-between', paddingHorizontal: 6 }}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="AREA"
        onPress={onArea}
        style={{ alignItems: 'center', gap: 4, width: 64 }}
      >
        <Logo variant="app" size="lg" />
        <OnWallpaper size={12} text="AREA" />
      </Pressable>
      {names.map((name, i) => (
        <View key={name} style={{ alignItems: 'center', gap: 4, width: 64 }}>
          <View
            style={{
              width: 58,
              height: 58,
              borderRadius: isAndroid() ? 29 : 14,
              backgroundColor: appColours[i] ?? appColours[0],
            }}
          />
          <OnWallpaper size={12} text={name} />
        </View>
      ))}
    </View>
  );
}

/** The four handles the launcher puts around a widget being resized. */
function Handles({ label, onPress }: { label: string; onPress: () => void }) {
  const places = [
    { top: -24, left: '50%', marginLeft: -24 },
    { bottom: -24, left: '50%', marginLeft: -24 },
    { left: -24, top: '50%', marginTop: -24 },
    { right: -24, top: '50%', marginTop: -24 },
  ] as const;
  return (
    <>
      {places.map((place, i) => (
        <Pressable
          key={JSON.stringify(place)}
          accessibilityRole="button"
          accessibilityLabel={`${label} ${i + 1}`}
          onPress={onPress}
          style={{
            position: 'absolute',
            ...place,
            width: 48,
            height: 48,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <View style={{ width: 12, height: 12, borderRadius: 6, backgroundColor: white }} />
        </Pressable>
      ))}
    </>
  );
}

interface HomeProps extends Props {
  colours?: WidgetColours | undefined;
  isResizing?: boolean;
}

function HomeScreenBoard({ lang, colours, isResizing = false }: HomeProps) {
  const c = useCopy(colourCopy);
  const [isSystem, setSystem] = useState(colours !== undefined);
  const [resizing, setResizing] = useState(isResizing);
  const [size, setSize] = useState<WidgetSize>('medium');
  const [isOn, setOn] = useState(true);
  const system: WidgetColours = isAndroid() ? 'dynamic' : 'tinted';
  const applied = isSystem ? system : undefined;
  const grounds = {
    design: isAndroid() ? '#243A4A' : '#173943',
    tinted: '#0C1220',
    dynamic: '#546B3C',
  };
  const grow = () => setSize(size === 'small' ? 'medium' : size === 'medium' ? 'large' : 'small');
  return (
    <Page lang={lang} title={() => c.home}>
      {({ t, open }) => (
        <>
          <View style={{ flexDirection: 'row', gap: 12 }}>
            <Button
              variant="soft"
              size="sm"
              label={isSystem ? c.showDesign : c.showSystem}
              onPress={() => setSystem(!isSystem)}
            />
            {isAndroid() && (
              <Button
                variant="soft"
                size="sm"
                label={resizing ? c.stopResize : c.startResize}
                onPress={() => setResizing(!resizing)}
              />
            )}
          </View>
          <Phone ground={grounds[applied ?? 'design']}>
            <ScrollView contentContainerStyle={{ padding: 16, gap: 12 }}>
              <WidgetAppearance colours={applied}>
                {isAndroid() && (
                  <View style={{ paddingHorizontal: 6, alignItems: 'flex-start' }}>
                    <OnWallpaper size={22} text={c.date} />
                    <OnWallpaper size={13} text={c.weather} />
                  </View>
                )}
                <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                  <Placed>
                    <SummaryWidget
                      size="small"
                      title={t.today}
                      failures={{ value: 1, label: t.failure }}
                      successes={{ value: 9, label: t.successes }}
                      active={{ value: 2, label: t.active, icon: Layers }}
                      headline={t.headline}
                      caption={t.caption}
                      onPress={open('historyFailed')}
                    />
                  </Placed>
                  <Placed>
                    <ReconnectWidget
                      size="small"
                      stateLabel={t.toReconnect}
                      service="Twitch"
                      mark={twitch}
                      detail={t.paused1}
                      actionLabel={t.reconnect}
                      onPress={open('services')}
                    />
                  </Placed>
                </View>
                <View
                  style={
                    resizing
                      ? {
                          borderWidth: 2,
                          borderColor: white,
                          borderRadius: 28,
                          alignSelf: 'flex-start',
                          zIndex: 1,
                        }
                      : undefined
                  }
                >
                  <Placed>
                    <RunsWidget
                      size={resizing ? size : 'medium'}
                      title={t.runsTitle}
                      runs={latestRuns(t)}
                      mark={gmail}
                      onPress={open('run')}
                    />
                  </Placed>
                  {resizing && <Handles label={c.resize} onPress={grow} />}
                </View>
                {resizing ? (
                  <View style={{ padding: 14, borderRadius: 14, backgroundColor: '#1B1B1F' }}>
                    <OnWallpaper size={13} text={c.resizeHint} />
                  </View>
                ) : (
                  <>
                    {!isAndroid() && <Apps names={c.apps} onArea={open('web')} />}
                    <Placed>
                      <SwitchWidget
                        size="medium"
                        name={t.triage}
                        tone="curacao"
                        isOn={isOn}
                        stateLabel={isOn ? t.on : t.off}
                        toggleLabel={t.toggle}
                        onToggle={() => setOn(!isOn)}
                        detail={t.onGitHub}
                        lastRun={t.last}
                        onPress={open('area')}
                      />
                    </Placed>
                  </>
                )}
              </WidgetAppearance>
              {isAndroid() && (
                <>
                  <Apps names={c.apps} onArea={open('web')} />
                  <View style={{ padding: 16, borderRadius: 30, backgroundColor: '#EDEFF2' }}>
                    <SystemText style={{ color: '#1B1B1F' }}>{c.search}</SystemText>
                  </View>
                </>
              )}
            </ScrollView>
          </Phone>
        </>
      )}
    </Page>
  );
}

function LockScreenBoard({ lang }: Props) {
  const c = useCopy(colourCopy);
  return (
    <Page lang={lang} title={() => c.lockScreen}>
      {({ t }) => (
        <Phone ground="#173943">
          <View style={{ alignItems: 'center', gap: 6, paddingTop: 12, paddingHorizontal: 20 }}>
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
              <OnWallpaper size={15} text={c.lockDate} />
              <LockWidget
                shape="inline"
                icon={CircleAlert}
                title={t.lockInline}
                label={t.lockInline}
              />
            </View>
            <OnWallpaper size={96} weight="600" text="9:41" />
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
              <LockWidget
                shape="circular"
                icon={Unplug}
                value="Tw"
                caption={t.expired}
                label={t.lockReconnect}
              />
              <LockWidget
                shape="rectangular"
                icon={CircleAlert}
                title={t.lockFailure}
                detail={t.lockCounts}
                label={`${t.lockFailure}, ${t.lockCounts}`}
              />
              <LockWidget
                shape="circular"
                icon={CircleAlert}
                value="1"
                caption={t.lockShort}
                label={t.lockFailure}
              />
            </View>
          </View>
        </Phone>
      )}
    </Page>
  );
}

const surfaceCopy = {
  fr: {
    title: 'Surfaces : qui montre quoi',
    action: 'Action',
    shows: 'Affiche',
    opens: 'Ouvre',
    none: 'Aucune',
    groups: [
      {
        name: 'Widgets iOS',
        rows: [
          [
            'Interrupteur, petit et moyen',
            'L’AREA choisi et son état',
            'Activer ou mettre en pause',
            'Détail de l’AREA',
          ],
          [
            'Dernières exécutions, petit',
            'La dernière : heure, AREA, résultat',
            '',
            'Détail de cette exécution',
          ],
          [
            'Dernières exécutions, moyen et grand',
            'Les 3 ou 7 dernières',
            '',
            'Détail de l’exécution touchée',
          ],
          ['Résumé du jour', 'Les échecs, sinon les réussites ; les AREA actifs', '', 'Historique'],
          [
            'Service à reconnecter',
            'Le service expiré et l’AREA en pause',
            'Reconnecter (moyen)',
            'Mes services',
          ],
          ['Verrouillage, résumé', 'Le nombre d’échecs, sinon de réussites', '', 'Historique'],
          ['Verrouillage, reconnexion', 'Le service expiré', '', 'Mes services'],
        ],
      },
      {
        name: 'Widgets Android',
        rows: [
          [
            'Les quatre sujets, de 2 × 2 à 4 × 4',
            'Comme iOS, avec plus de lignes en grand',
            'Interrupteur ; Reconnecter dès 4 × 2',
            'Comme iOS',
          ],
        ],
      },
      {
        name: 'Suivi en direct iOS',
        rows: [
          [
            'Écran de verrouillage',
            'L’étape en cours, le nouvel essai ou le délai',
            'Ouvrir sur le web (revue)',
            'Suivre en direct, ou la revue',
          ],
          [
            'Dynamic Island',
            'Le service de l’étape et un repère court',
            'Appui long : vue étendue',
            'Suivre en direct',
          ],
          [
            'Fin, réussie ou échouée',
            'Le résultat, pistache ou grenadine',
            '',
            'Détail de l’exécution',
          ],
        ],
      },
      {
        name: 'Suivi en direct Android',
        rows: [
          [
            'Live Update',
            'Titre, texte et progression',
            'Voir l’exécution, Ne plus suivre',
            'Suivre en direct',
          ],
          ['Puce de la barre d’état', '3/4, 0:42 ou 2 h 48', '', 'La notification'],
          ['Notification classique', 'Titre, texte, barre', 'Les deux mêmes', 'Suivre en direct'],
        ],
      },
    ],
  },
  en: {
    title: 'Surfaces: what shows where',
    action: 'Action',
    shows: 'Shows',
    opens: 'Opens',
    none: 'None',
    groups: [
      {
        name: 'iOS widgets',
        rows: [
          [
            'Switch, small and medium',
            'The chosen AREA and its state',
            'Turn on or pause',
            'The AREA',
          ],
          ['Latest runs, small', 'The latest: time, AREA, result', '', 'That run'],
          ['Latest runs, medium and large', 'The latest 3 or 7', '', 'The run touched'],
          ['Summary of the day', 'Failures, else successes; active AREAs', '', 'History'],
          [
            'Service to reconnect',
            'The expired service and the paused AREA',
            'Reconnect (medium)',
            'My services',
          ],
          ['Lock screen, summary', 'How many failures, else successes', '', 'History'],
          ['Lock screen, reconnect', 'The expired service', '', 'My services'],
        ],
      },
      {
        name: 'Android widgets',
        rows: [
          [
            'The four subjects, 2 × 2 to 4 × 4',
            'As on iOS, with more lines when larger',
            'Switch; Reconnect from 4 × 2',
            'As on iOS',
          ],
        ],
      },
      {
        name: 'iOS live follow',
        rows: [
          [
            'Lock screen',
            'The step running, the next try or the time left',
            'Open on the web (review)',
            'Follow live, or the review',
          ],
          [
            'Dynamic Island',
            'The service of the step and a short mark',
            'Long press: expanded',
            'Follow live',
          ],
          ['End, passed or failed', 'The result, pistache or grenadine', '', 'The run'],
        ],
      },
      {
        name: 'Android live follow',
        rows: [
          ['Live Update', 'Title, text and progress', 'See the run, Stop following', 'Follow live'],
          ['Status bar chip', '3/4, 0:42 or 2 h 48', '', 'The notification'],
          ['Classic notification', 'Title, text, bar', 'The same two', 'Follow live'],
        ],
      },
    ],
  },
};

function SurfacesBoard({ lang }: Props) {
  useStoryLang(lang);
  const c = useCopy(surfaceCopy);
  return (
    <Gallery title={c.title}>
      {c.groups.map((group) => (
        <View key={group.name} style={{ gap: 16 }}>
          <Heading level={2} size="card">
            {group.name}
          </Heading>
          {group.rows.map(([surface = '', shows = '', action = '', opens = '']) => (
            <View key={surface} style={{ gap: 6 }}>
              <Heading level={3} size="subtitle">
                {surface}
              </Heading>
              <KeyValue
                rows={[
                  { label: c.shows, value: shows },
                  { label: c.action, value: action || c.none },
                  { label: c.opens, value: opens },
                ]}
              />
            </View>
          ))}
        </View>
      ))}
    </Gallery>
  );
}

const meta: Meta = { title: 'Mobile/Screens/Widgets', parameters: galleryParameters };

export default meta;

type Story = StoryObj;

export const SummaryIos: Story = { render: () => <SummaryBoard /> };
export const SummaryAndroid: Story = { render: () => <SummaryBoard /> };
export const RunsIos: Story = { render: () => <RunsBoard /> };
export const RunsAndroid: Story = { render: () => <RunsBoard /> };
export const SwitchIos: Story = { render: () => <SwitchBoard /> };
export const SwitchAndroid: Story = { render: () => <SwitchBoard /> };
export const ReconnectIos: Story = { render: () => <ReconnectBoard /> };
export const ReconnectAndroid: Story = { render: () => <ReconnectBoard /> };
export const TintedIos: Story = { render: () => <ColoursBoard colours="tinted" /> };
export const DynamicColoursAndroid: Story = { render: () => <ColoursBoard colours="dynamic" /> };
export const HomeScreenIos: Story = { render: () => <HomeScreenBoard /> };
export const TintedHomeScreenIos: Story = { render: () => <HomeScreenBoard colours="tinted" /> };
export const HomeScreenAndroid: Story = { render: () => <HomeScreenBoard /> };
export const DynamicHomeScreenAndroid: Story = {
  render: () => <HomeScreenBoard colours="dynamic" />,
};
export const ResizeAndroid: Story = { render: () => <HomeScreenBoard isResizing /> };
export const LockScreenIos: Story = { render: () => <LockScreenBoard /> };
export const SurfacesIos: Story = { render: () => <SurfacesBoard /> };
export const EnglishIos: Story = { render: () => <SummaryBoard lang="en" /> };
export const EnglishAndroid: Story = { render: () => <SummaryBoard lang="en" /> };
