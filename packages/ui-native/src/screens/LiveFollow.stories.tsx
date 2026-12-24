import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { ExternalLink, Flashlight, Hourglass, X } from 'lucide-react-native';
import { type ReactNode, useEffect, useState } from 'react';
import { Platform, Pressable, Text as SystemText, View } from 'react-native';
import { Button } from '../components/Button';
import { Icon } from '../components/Icon';
import {
  type ActivityBadge,
  DynamicIsland,
  LiveActivity,
  LiveUpdate,
  StatusBarChip,
} from '../components/LiveActivity';
import { Logo } from '../components/Logo';
import { Skeleton } from '../components/Skeleton';
import { type Lang, useCopy } from './frame';
import {
  Format,
  Gallery,
  galleryParameters,
  Shelf,
  useOpens,
  useStoryLang,
} from './widget-gallery';

const copy = {
  fr: {
    opens: (screen: string) => `Ouvre : ${screen}`,
    follow: 'Suivre en direct',
    run: 'le détail de l’exécution',
    web: 'la revue sur le web',
    running: 'Activité en direct : exécution en cours',
    retry: 'Activité en direct : nouvel essai',
    review: 'Activité en direct : revue en attente',
    end: 'Activité en direct : la fin',
    situation: 'Activités en direct, en situation',
    updateRunning: 'Live Update : exécution en cours',
    updateRetry: 'Live Update : nouvel essai',
    updateReview: 'Live Update : revue en attente',
    updateSituation: 'Live Update, en situation',
    lockCard: 'Écran de verrouillage',
    compact: 'Dynamic Island compacte · appuie pour l’étendre',
    expanded: 'Dynamic Island étendue',
    minimal: 'Dynamic Island minimale · avec une autre activité',
    other: 'autre activité',
    chip: 'Puce dans la barre d’état · appuie pour la notification',
    update: 'Live Update · Android 16 et plus',
    classic: 'Notification en cours classique · Android 15 et avant',
    release: 'Publication d’une release',
    calendar: 'Création de l’événement Calendar',
    todo: 'Création de la tâche To Do',
    stepOf: (current: number) => `Étape ${current} sur 4`,
    nextStep: 'Étape suivante',
    fail: 'Faire échouer l’étape',
    restart: 'Recommencer',
    silent: 'Discord ne répond pas',
    where: 'Tri des issues · message dans #bugs',
    tryOf: (attempt: number) => `Essai ${attempt} sur 5`,
    before: (attempt: number) => `avant l’essai ${attempt}`,
    retryIn: (time: string) => `Tri des issues · nouvel essai dans ${time}`,
    retryText: (time: string, attempt: number) =>
      `Nouvel essai dans ${time} · essai ${attempt} sur 5`,
    review1: 'Revue',
    waiting: 'Une réponse attend ta validation',
    mail: 'Publication d’une release · mail aux testeurs',
    expires: 'Expire dans 2 h 48',
    short: '2 h 48',
    openWeb: 'Ouvrir sur le web',
    done: 'Fait.',
    passed: 'Réussie',
    passedWord: 'Fait',
    passedDetail: 'Publication d’une release · 4 étapes en 4,1 s',
    failedTitle: 'Échouée à l’étape 3',
    failed: 'Échouée',
    failedWord: 'Échec',
    refused: 'Google Calendar a refusé l’accès',
    refusedCard: 'Google Calendar a refusé l’accès. Touche pour voir le détail.',
    passedRule: 'Réussie : reste 15 minutes sur l’écran de verrouillage, puis disparaît.',
    failedRule: 'Échouée : reste jusqu’à ce qu’on la touche ou la balaie.',
    swipe: 'Balayer',
    swiped: 'L’activité est balayée.',
    now: 'AREA · maintenant',
    watch: 'Voir l’exécution',
    stop: 'Ne plus suivre',
    stopped: 'Ce suivi est arrêté.',
    followAgain: 'Suivre de nouveau',
    more: 'Développer',
    less: 'Réduire',
    date: 'Samedi 19 décembre',
    onLock: 'Écran de verrouillage',
    otherApp: 'Dans une autre app',
  },
  en: {
    opens: (screen: string) => `Opens: ${screen}`,
    follow: 'Follow live',
    run: 'the run',
    web: 'the review on the web',
    running: 'Live Activity: run in progress',
    retry: 'Live Activity: trying again',
    review: 'Live Activity: review waiting',
    end: 'Live Activity: the end',
    situation: 'Live Activities in place',
    updateRunning: 'Live Update: run in progress',
    updateRetry: 'Live Update: trying again',
    updateReview: 'Live Update: review waiting',
    updateSituation: 'Live Update in place',
    lockCard: 'Lock screen',
    compact: 'Compact Dynamic Island · press to expand',
    expanded: 'Expanded Dynamic Island',
    minimal: 'Minimal Dynamic Island · with another activity',
    other: 'another activity',
    chip: 'Status bar chip · press for the notification',
    update: 'Live Update · Android 16 and later',
    classic: 'Classic ongoing notification · Android 15 and earlier',
    release: 'Release announcement',
    calendar: 'Creating the Calendar event',
    todo: 'Creating the To Do task',
    stepOf: (current: number) => `Step ${current} of 4`,
    nextStep: 'Next step',
    fail: 'Make the step fail',
    restart: 'Start again',
    silent: 'Discord does not answer',
    where: 'Issue triage · message in #bugs',
    tryOf: (attempt: number) => `Try ${attempt} of 5`,
    before: (attempt: number) => `before try ${attempt}`,
    retryIn: (time: string) => `Issue triage · next try in ${time}`,
    retryText: (time: string, attempt: number) => `Next try in ${time} · try ${attempt} of 5`,
    review1: 'Review',
    waiting: 'An answer waits for your approval',
    mail: 'Release announcement · mail to the testers',
    expires: 'Expires in 2 h 48',
    short: '2 h 48',
    openWeb: 'Open on the web',
    done: 'Done.',
    passed: 'Passed',
    passedWord: 'Done',
    passedDetail: 'Release announcement · 4 steps in 4.1 s',
    failedTitle: 'Failed at step 3',
    failed: 'Failed',
    failedWord: 'Failed',
    refused: 'Google Calendar refused the access',
    refusedCard: 'Google Calendar refused the access. Touch to see the details.',
    passedRule: 'Passed: stays 15 minutes on the lock screen, then goes.',
    failedRule: 'Failed: stays until it is touched or swiped away.',
    swipe: 'Swipe away',
    swiped: 'The activity is swiped away.',
    now: 'AREA · now',
    watch: 'See the run',
    stop: 'Stop following',
    stopped: 'This run is no longer followed.',
    followAgain: 'Follow again',
    more: 'Expand',
    less: 'Collapse',
    date: 'Saturday 19 December',
    onLock: 'Lock screen',
    otherApp: 'In another app',
  },
};

type Copy = (typeof copy)['fr'];

/** What a run is doing, as every surface of the system says it. */
interface Activity {
  state: string;
  title: string;
  detail: string;
  text: string;
  badge: ActivityBadge;
  short: string;
  outcome?: 'succeeded' | 'failed';
}

/** The time of the boards. */
const clock = '9:41';
const mark = <Logo variant="app" size="sm" />;
const isAndroid = () => Platform.OS === 'android';

function running(t: Copy, step: number): Activity {
  const detail = step === 4 ? t.todo : t.calendar;
  return {
    state: t.stepOf(step),
    title: t.release,
    detail,
    text: `${t.stepOf(step)} · ${detail}`,
    badge: { letters: step === 4 ? 'Td' : 'Gc' },
    short: `${step}/4`,
  };
}

/** The screen each touch leads to. */
const targets = { run: 'run', follow: 'live', web: 'browser' } as const;

function Page({
  lang,
  title,
  children,
}: {
  lang: Lang | undefined;
  title: (t: Copy) => string;
  children: (kit: { t: Copy; open: (screen: keyof typeof targets) => () => void }) => ReactNode;
}) {
  useStoryLang(lang);
  const t = useCopy(copy);
  const [opened, open] = useOpens();
  return (
    <Gallery
      title={`${title(t)}${isAndroid() ? ', Android' : ', iOS'}`}
      opened={opened}
      openedLabel={t.opens}
    >
      {children({ t, open: (screen) => () => open(t[screen], targets[screen]) })}
    </Gallery>
  );
}

/** A dark surface such as the lock screen behind a card, or the camera around the island. */
function Backdrop({ ground, children }: { ground: string; children: ReactNode }) {
  return (
    <View style={{ padding: 24, borderRadius: 24, gap: 12, backgroundColor: ground }}>
      {children}
    </View>
  );
}

/** The three forms of the island; the compact one expands under a press. */
function Island({ t, activity, expanded }: { t: Copy; activity: Activity; expanded: ReactNode }) {
  const [isExpanded, setExpanded] = useState(false);
  const { badge, short, outcome, title, detail } = activity;
  const label = `${title}, ${detail}, ${short}`;
  const toggle = () => setExpanded(!isExpanded);
  return (
    <>
      <Format name={t.compact}>
        <Backdrop ground="#1C1C1E">
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={label}
            accessibilityState={{ expanded: isExpanded }}
            onPress={toggle}
            onLongPress={toggle}
            hitSlop={8}
          >
            <DynamicIsland
              form="compact"
              label={label}
              badge={badge}
              short={short}
              {...(outcome && { outcome })}
            />
          </Pressable>
        </Backdrop>
      </Format>
      <Format name={t.minimal}>
        <Backdrop ground="#1C1C1E">
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
            <View
              style={{
                height: 37,
                justifyContent: 'center',
                paddingHorizontal: 24,
                borderRadius: 19,
                backgroundColor: '#000000',
              }}
            >
              <SystemText style={{ color: '#98989F', fontSize: 12 }}>{t.other}</SystemText>
            </View>
            <DynamicIsland
              form="minimal"
              label={label}
              badge={badge}
              short={short}
              {...(outcome && { outcome })}
            />
          </View>
        </Backdrop>
      </Format>
      {isExpanded && (
        <Format name={t.expanded}>
          <Backdrop ground="#1C1C1E">{expanded}</Backdrop>
        </Format>
      )}
    </>
  );
}

interface Props {
  lang?: Lang;
}

/** The buttons that move the sample run, outside the surfaces of the system. */
function Driver({ children }: { children: ReactNode }) {
  return <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12 }}>{children}</View>;
}

function useRun() {
  const [step, setStep] = useState(3);
  const [outcome, setOutcome] = useState<'succeeded' | 'failed'>();
  const next = () => (step < 4 ? setStep(step + 1) : setOutcome('succeeded'));
  const reset = () => {
    setStep(3);
    setOutcome(undefined);
  };
  return { step, outcome, next, fail: () => setOutcome('failed'), reset };
}

/** The activity of the sample run, from its state: running, passed or failed. */
function ofRun(t: Copy, run: ReturnType<typeof useRun>): Activity {
  if (run.outcome === 'succeeded') {
    return {
      state: t.passed,
      title: t.done,
      detail: t.passedDetail,
      text: t.passedDetail,
      badge: { letters: '✓' },
      short: t.passedWord,
      outcome: 'succeeded',
    };
  }
  if (run.outcome === 'failed') {
    return {
      state: t.failed,
      title: t.failedTitle,
      detail: t.refusedCard,
      text: t.refused,
      badge: { letters: '✕' },
      short: t.failedWord,
      outcome: 'failed',
    };
  }
  return running(t, run.step);
}

const progressOf = (t: Copy, run: ReturnType<typeof useRun>) => {
  const current = run.outcome === 'failed' ? 3 : run.outcome ? 4 : run.step;
  return { current, total: 4, label: t.stepOf(current) };
};

function Controls({ t, run }: { t: Copy; run: ReturnType<typeof useRun> }) {
  return (
    <Driver>
      {run.outcome ? (
        <Button variant="soft" size="sm" label={t.restart} onPress={run.reset} />
      ) : (
        <>
          <Button variant="soft" size="sm" label={t.nextStep} onPress={run.next} />
          <Button variant="soft" size="sm" label={t.fail} onPress={run.fail} />
        </>
      )}
    </Driver>
  );
}

function RunningBoard({ lang }: Props) {
  const run = useRun();
  return (
    <Page lang={lang} title={(t) => t.running}>
      {({ t, open }) => {
        const activity = ofRun(t, run);
        const progress = progressOf(t, run);
        const { outcome } = activity;
        return (
          <>
            <Controls t={t} run={run} />
            <Format name={t.lockCard}>
              <Backdrop ground="#173943">
                <LiveActivity
                  appName="AREA"
                  appMark={mark}
                  state={activity.state}
                  title={activity.title}
                  detail={activity.detail}
                  {...(!outcome && { badge: activity.badge })}
                  progress={progress}
                  {...(outcome && { outcome })}
                  openLabel={t.follow}
                  onPress={open('follow')}
                />
              </Backdrop>
            </Format>
            <Island
              t={t}
              activity={activity}
              expanded={
                <DynamicIsland
                  form="expanded"
                  label={activity.text}
                  badge={activity.badge}
                  short={activity.short}
                  eyebrow={t.release}
                  title={outcome ? activity.text : activity.detail}
                  progress={progress}
                  {...(outcome && { outcome })}
                />
              }
            />
          </>
        );
      }}
    </Page>
  );
}

/** A countdown of the system: it runs without the app, then the next try starts. */
function useCountdown() {
  const [clock, setClock] = useState({ seconds: 42, attempt: 2 });
  useEffect(() => {
    const timer = setInterval(
      () =>
        setClock(({ seconds, attempt }) => {
          if (seconds > 0) return { seconds: seconds - 1, attempt };
          return { seconds: 42, attempt: attempt < 5 ? attempt + 1 : 2 };
        }),
      1000,
    );
    return () => clearInterval(timer);
  }, []);
  return { ...clock, time: `0:${String(clock.seconds).padStart(2, '0')}` };
}

function RetryBoard({ lang }: Props) {
  const { attempt, time } = useCountdown();
  return (
    <Page lang={lang} title={(t) => t.retry}>
      {({ t, open }) => {
        const attempts = { current: attempt, total: 5, label: t.tryOf(attempt) };
        const activity: Activity = {
          state: t.tryOf(attempt),
          title: t.silent,
          detail: t.where,
          text: t.retryIn(time),
          badge: { letters: 'Di' },
          short: time,
        };
        return (
          <>
            <Format name={t.lockCard}>
              <Backdrop ground="#173943">
                <LiveActivity
                  appName="AREA"
                  appMark={mark}
                  state={activity.state}
                  title={activity.title}
                  detail={activity.detail}
                  countdown={{ value: time, caption: t.before(attempt) }}
                  attempts={attempts}
                  openLabel={t.follow}
                  onPress={open('follow')}
                />
              </Backdrop>
            </Format>
            <Island
              t={t}
              activity={activity}
              expanded={
                <DynamicIsland
                  form="expanded"
                  label={activity.text}
                  badge={activity.badge}
                  short={time}
                  title={t.silent}
                  detail={activity.text}
                  attempts={attempts}
                />
              }
            />
          </>
        );
      }}
    </Page>
  );
}

const waiting = (t: Copy): Activity => ({
  state: t.review1,
  title: t.waiting,
  detail: t.mail,
  text: `${t.release} · ${t.expires.toLowerCase()}`,
  badge: { icon: Hourglass },
  short: t.short,
});

function ReviewBoard({ lang }: Props) {
  return (
    <Page lang={lang} title={(t) => t.review}>
      {({ t, open }) => {
        const activity = waiting(t);
        const action = { label: t.openWeb, icon: ExternalLink, onPress: open('web') };
        return (
          <>
            <Format name={t.lockCard}>
              <Backdrop ground="#173943">
                <LiveActivity
                  appName="AREA"
                  appMark={mark}
                  state={activity.state}
                  title={activity.title}
                  detail={activity.detail}
                  deadline={t.expires}
                  deadlineIcon={Hourglass}
                  action={action}
                  openLabel={t.follow}
                  onPress={open('web')}
                />
              </Backdrop>
            </Format>
            <Island
              t={t}
              activity={activity}
              expanded={
                <DynamicIsland
                  form="expanded"
                  label={activity.text}
                  badge={activity.badge}
                  short={t.short}
                  eyebrow={t.review1}
                  title={t.waiting}
                  detail={t.mail}
                  action={action}
                />
              }
            />
          </>
        );
      }}
    </Page>
  );
}

/** An ended activity: touching it opens the run, swiping removes it. */
function Ended({
  t,
  outcome,
  open,
}: {
  t: Copy;
  outcome: 'succeeded' | 'failed';
  open: () => void;
}) {
  const [isGone, setGone] = useState(false);
  const failed = outcome === 'failed';
  const step = failed ? 3 : 4;
  const progress = { current: step, total: 4, label: t.stepOf(step) };
  const title = failed ? t.failedTitle : t.done;
  const short = failed ? t.failedWord : t.passedWord;
  const badge = { letters: failed ? '✕' : '✓' };
  return (
    <Shelf title={failed ? t.failedRule : t.passedRule}>
      <Format name={t.lockCard}>
        {isGone ? (
          <Driver>
            <SystemText style={{ color: '#8A6A73' }}>{t.swiped}</SystemText>
            <Button variant="soft" size="sm" label={t.restart} onPress={() => setGone(false)} />
          </Driver>
        ) : (
          <Backdrop ground="#173943">
            <LiveActivity
              appName="AREA"
              appMark={mark}
              state={failed ? t.failed : t.passed}
              title={title}
              detail={failed ? t.refusedCard : t.passedDetail}
              progress={progress}
              outcome={outcome}
              openLabel={t.watch}
              onPress={open}
            />
            <Button
              variant="soft"
              size="sm"
              icon={X}
              label={t.swipe}
              onPress={() => setGone(true)}
            />
          </Backdrop>
        )}
      </Format>
      <Island
        t={t}
        activity={{ state: short, title, detail: t.release, text: title, badge, short, outcome }}
        expanded={
          <DynamicIsland
            form="expanded"
            label={title}
            badge={badge}
            short={short}
            eyebrow={t.release}
            title={failed ? t.refused : t.passedDetail}
            progress={progress}
            outcome={outcome}
          />
        }
      />
    </Shelf>
  );
}

function EndBoard({ lang }: Props) {
  return (
    <Page lang={lang} title={(t) => t.end}>
      {({ t, open }) => (
        <>
          <Ended t={t} outcome="succeeded" open={open('run')} />
          <Ended t={t} outcome="failed" open={open('run')} />
        </>
      )}
    </Page>
  );
}

/** A phone around the surfaces of the system: all but those surfaces is scenery. */
function Handset({ ground, ink, children }: { ground: string; ink: string; children: ReactNode }) {
  const [width, height] = isAndroid() ? [380, 760] : [375, 760];
  return (
    <View
      style={{
        width,
        height,
        overflow: 'hidden',
        borderRadius: isAndroid() ? 34 : 52,
        borderWidth: 6,
        borderColor: '#000000',
        padding: 8,
        gap: 12,
        backgroundColor: ground,
      }}
    >
      <SystemText style={{ color: ink, fontSize: 15, fontWeight: '600', padding: 10 }}>
        {clock}
      </SystemText>
      {children}
    </View>
  );
}

function OtherApp() {
  return (
    <View style={{ padding: 8 }}>
      <Skeleton height="item" rows={5} />
    </View>
  );
}

function SituationBoard({ lang }: Props) {
  const run = useRun();
  const [isExpanded, setExpanded] = useState(false);
  const [isFollowed, setFollowed] = useState(true);
  return (
    <Page lang={lang} title={(t) => (isAndroid() ? t.updateSituation : t.situation)}>
      {({ t, open }) => {
        const activity = ofRun(t, run);
        const progress = progressOf(t, run);
        const { outcome } = activity;
        const chip = (
          <StatusBarChip
            mark={<Logo variant="mark" size="sm" />}
            short={activity.short}
            label={`AREA, ${progress.label}`}
          />
        );
        return (
          <>
            <Controls t={t} run={run} />
            <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 20 }}>
              <Format name={t.onLock}>
                <Handset ground={isAndroid() ? '#243A4A' : '#173943'} ink="#FFFFFF">
                  <View style={{ alignItems: 'center', paddingVertical: 32 }}>
                    <SystemText style={{ color: '#FFFFFF', fontSize: 72, fontWeight: '600' }}>
                      {clock}
                    </SystemText>
                    <SystemText style={{ color: '#FFFFFF', fontSize: 16 }}>{t.date}</SystemText>
                  </View>
                  {isAndroid() && !isFollowed ? (
                    <Button
                      variant="soft"
                      size="sm"
                      label={t.followAgain}
                      onPress={() => setFollowed(true)}
                    />
                  ) : isAndroid() ? (
                    <LiveUpdate
                      appName={t.now}
                      appMark={mark}
                      title={t.release}
                      text={activity.text}
                      progress={progress}
                      actions={[
                        { label: t.watch, onPress: open('run') },
                        { label: t.stop, onPress: () => setFollowed(false) },
                      ]}
                    />
                  ) : (
                    <>
                      <View style={{ flex: 1 }} />
                      <LiveActivity
                        appName="AREA"
                        appMark={mark}
                        state={activity.state}
                        title={activity.title}
                        detail={activity.detail}
                        {...(!outcome && { badge: activity.badge })}
                        progress={progress}
                        {...(outcome && { outcome })}
                        openLabel={t.follow}
                        onPress={open('follow')}
                      />
                      <Icon icon={Flashlight} color="#FFFFFF" />
                    </>
                  )}
                </Handset>
              </Format>
              <Format name={t.otherApp}>
                <Handset ground="#F2F2F7" ink="#000000">
                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel={activity.text}
                    accessibilityState={{ expanded: isExpanded }}
                    onPress={() => setExpanded(!isExpanded)}
                    hitSlop={8}
                    style={{ alignSelf: isAndroid() ? 'flex-start' : 'center' }}
                  >
                    {isAndroid() ? (
                      chip
                    ) : (
                      <DynamicIsland
                        form="compact"
                        label={activity.text}
                        badge={activity.badge}
                        short={activity.short}
                        {...(outcome && { outcome })}
                      />
                    )}
                  </Pressable>
                  {isExpanded &&
                    (isAndroid() && !isFollowed ? (
                      <Button
                        variant="soft"
                        size="sm"
                        label={t.followAgain}
                        onPress={() => setFollowed(true)}
                      />
                    ) : isAndroid() ? (
                      <LiveUpdate
                        appName={t.now}
                        appMark={mark}
                        title={t.release}
                        text={activity.text}
                        progress={progress}
                        actions={[
                          { label: t.watch, onPress: open('run') },
                          { label: t.stop, onPress: () => setFollowed(false) },
                        ]}
                      />
                    ) : (
                      <DynamicIsland
                        form="expanded"
                        label={activity.text}
                        badge={activity.badge}
                        short={activity.short}
                        eyebrow={t.release}
                        title={activity.detail}
                        progress={progress}
                        {...(outcome && { outcome })}
                      />
                    ))}
                  <OtherApp />
                </Handset>
              </Format>
            </View>
          </>
        );
      }}
    </Page>
  );
}

/** The Android surfaces of one activity: the chip, the Live Update folded or not, the old form. */
function Updates({
  t,
  activity,
  progress,
  bar = 'segments',
  classicBar,
  open,
  openLabel,
}: {
  t: Copy;
  activity: Activity;
  progress: { current: number; total: number; label: string };
  bar?: 'segments' | 'continuous';
  classicBar: boolean;
  open: () => void;
  openLabel: string;
}) {
  const [isExpanded, setExpanded] = useState(true);
  const [isFollowed, setFollowed] = useState(true);
  const [isShown, setShown] = useState(true);
  if (!isFollowed) {
    return (
      <Driver>
        <SystemText style={{ color: '#8A6A73' }}>{t.stopped}</SystemText>
        <Button variant="soft" size="sm" label={t.followAgain} onPress={() => setFollowed(true)} />
      </Driver>
    );
  }
  const actions = [
    { label: openLabel, onPress: open },
    { label: t.stop, onPress: () => setFollowed(false) },
  ] as const;
  const shared = { appName: t.now, appMark: mark, title: activity.title, text: activity.text };
  return (
    <>
      <Format name={t.chip}>
        <Backdrop ground="#1B1B1F">
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`AREA, ${progress.label}`}
            accessibilityState={{ expanded: isShown }}
            onPress={() => setShown(!isShown)}
            hitSlop={11}
          >
            <StatusBarChip
              mark={<Logo variant="mark" size="sm" />}
              short={activity.short}
              label={`AREA, ${progress.label}`}
            />
          </Pressable>
        </Backdrop>
      </Format>
      {isShown && (
        <Format name={t.update}>
          <View style={{ width: 380, maxWidth: '100%' }}>
            <LiveUpdate
              {...shared}
              progress={progress}
              bar={bar}
              isExpanded={isExpanded}
              onToggle={() => setExpanded(!isExpanded)}
              toggleLabel={isExpanded ? t.less : t.more}
              actions={actions}
            />
          </View>
        </Format>
      )}
      <Format name={t.classic}>
        <View style={{ width: 380, maxWidth: '100%' }}>
          <LiveUpdate
            {...shared}
            {...(classicBar && { progress, bar: 'classic' as const })}
            actions={actions}
          />
        </View>
      </Format>
    </>
  );
}

function UpdateRunningBoard({ lang }: Props) {
  const run = useRun();
  return (
    <Page lang={lang} title={(t) => t.updateRunning}>
      {({ t, open }) => (
        <>
          <Controls t={t} run={run} />
          <Updates
            t={t}
            activity={{ ...ofRun(t, run), title: t.release }}
            progress={progressOf(t, run)}
            classicBar
            open={open('run')}
            openLabel={t.watch}
          />
        </>
      )}
    </Page>
  );
}

function UpdateRetryBoard({ lang }: Props) {
  const { attempt, time } = useCountdown();
  return (
    <Page lang={lang} title={(t) => t.updateRetry}>
      {({ t, open }) => (
        <Updates
          t={t}
          activity={{
            state: t.tryOf(attempt),
            title: t.silent,
            detail: t.where,
            text: t.retryText(time, attempt),
            badge: { letters: 'Di' },
            short: time,
          }}
          progress={{ current: attempt, total: 5, label: t.tryOf(attempt) }}
          classicBar={false}
          open={open('run')}
          openLabel={t.watch}
        />
      )}
    </Page>
  );
}

function UpdateReviewBoard({ lang }: Props) {
  return (
    <Page lang={lang} title={(t) => t.updateReview}>
      {({ t, open }) => (
        <Updates
          t={t}
          activity={waiting(t)}
          // The bar is the time already gone out of what the review is given.
          progress={{ current: 58, total: 100, label: t.expires }}
          bar="continuous"
          classicBar
          open={open('web')}
          openLabel={t.openWeb}
        />
      )}
    </Page>
  );
}

const meta: Meta = { title: 'Mobile/Screens/Widgets/Live', parameters: galleryParameters };

export default meta;

type Story = StoryObj;

export const RunningIos: Story = { render: () => <RunningBoard /> };
export const RunningAndroid: Story = { render: () => <UpdateRunningBoard /> };
export const RetryIos: Story = { render: () => <RetryBoard /> };
export const RetryAndroid: Story = { render: () => <UpdateRetryBoard /> };
export const ReviewIos: Story = { render: () => <ReviewBoard /> };
export const ReviewAndroid: Story = { render: () => <UpdateReviewBoard /> };
export const EndedIos: Story = { render: () => <EndBoard /> };
export const SituationIos: Story = { render: () => <SituationBoard /> };
export const SituationAndroid: Story = { render: () => <SituationBoard /> };
export const EnglishIos: Story = { render: () => <RunningBoard lang="en" /> };
export const EnglishAndroid: Story = { render: () => <UpdateRunningBoard lang="en" /> };
