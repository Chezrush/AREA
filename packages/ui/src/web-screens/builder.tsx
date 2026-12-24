import {
  ArrowDown,
  ArrowUp,
  Check,
  CircleAlert,
  CircleDashed,
  CircleSlash,
  Pencil,
  Play,
  Plug,
  Plus,
  Split,
  Store,
  Trash2,
} from 'lucide-react';
import { type KeyboardEvent, useEffect, useRef, useState } from 'react';
import { RouterProvider } from 'react-aria-components';
import { AppBar } from '../components/AppBar';
import { BuilderCanvas, type CanvasStep } from '../components/BuilderCanvas';
import { BuilderStep, EmptyStep } from '../components/BuilderStep';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { Notice } from '../components/Notice';
import { NumberedList } from '../components/NumberedList';
import { Panel } from '../components/Panel';
import { PointList } from '../components/PointList';
import { runStatus } from '../components/run-status';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { StatusBadge, type StatusBadgeProps } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { createToasts, ToastRegion } from '../components/Toast';
import { ToolButton } from '../components/ToolButton';
import { type Connection, type Locale, type ServiceId, serviceById, texts } from './builder-data';
import {
  allSteps,
  type Branch,
  blank,
  branchOf,
  changes,
  type Graph,
  holds,
  insert,
  isComplete,
  missingServices,
  move,
  operationOf,
  problems,
  remove,
  type Step,
  update,
  valueLabel,
} from './builder-model';
import { ConditionPanel, Mark, StepPanel } from './builder-panel';
import { openScreen, useWebLang, useWebTheme, webHref } from './frame';

/** How often a test run goes to its next step. */
const RUN_STEP_MS = 900;

export interface BuilderScreenProps {
  locale?: Locale;
  /** The AREA on opening. */
  graph: Graph;
  /** The last saved version, null for a draft. */
  saved: Graph | null;
  connections?: Partial<Record<ServiceId, Connection>>;
  /** The step or "condition" whose settings are open. */
  selected?: string | null;
  search?: string;
  /** Problems are written from the start, as after a refused save. */
  isTried?: boolean;
  isActive?: boolean;
  dialog?: 'leave' | 'test' | 'removeCondition' | null;
  /** A run frozen on this step, for a picture of a run. */
  frozenStep?: number;
  isReadOnly?: boolean;
  isOffline?: boolean;
  isLoading?: boolean;
}

/** The path a run takes: the trigger, the condition, then the reactions of one branch. */
function pathOf(graph: Graph, sample: string): string[] {
  const branch: Branch = !graph.condition || holds(graph.condition, sample) ? 'yes' : 'no';
  return ['t', ...(graph.condition ? ['condition'] : []), ...graph[branch].map((step) => step.id)];
}

/** The builder of an AREA: one trigger, at most one condition, the reactions. */
export function BuilderScreen({
  locale: forced,
  graph: initial,
  saved: initialSaved,
  connections: initialConnections = {},
  selected = null,
  search: initialSearch = '',
  isTried = false,
  isActive = true,
  dialog: initialDialog = null,
  frozenStep,
  isReadOnly = false,
  isOffline = false,
  isLoading = false,
}: BuilderScreenProps) {
  const [locale] = useWebLang(forced);
  useWebTheme();
  const t = texts[locale];
  const [graph, setGraph] = useState(initial);
  const [saved, setSaved] = useState(initialSaved);
  const [isSavedNow, setSavedNow] = useState(false);
  const [tried, setTried] = useState(isTried);
  const [sel, setSel] = useState<string | null>(selected);
  const [search, setSearch] = useState(initialSearch);
  const [connections, setConnections] = useState(initialConnections);
  const [active, setActive] = useState(isActive);
  const [dialog, setDialog] = useState(initialDialog);
  const [sample, setSample] = useState('no');
  const [run, setRun] = useState<{ path: string[]; at: number } | null>(() =>
    frozenStep === undefined ? null : { path: pathOf(initial, 'no'), at: frozenStep },
  );
  const [hasLeft, setLeft] = useState(false);
  /** Where a refused link was leading. */
  const destination = useRef(webHref('areas'));
  const [toasts] = useState(createToasts);
  const root = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const counter = useRef(0);
  /** What must get the focus once drawn: the panel, or a step. */
  const focusNext = useRef<string | null>(null);

  const found = problems(graph, locale, t);
  const shown = tried ? found : {};
  const missing = missingServices(graph, connections);
  const changed = saved ? changes(saved, graph) : [];
  const isDirty = saved ? changed.length > 0 : graph.trigger !== null || graph.yes.length > 0;
  const isRunning = run !== null;
  const canEdit = !isReadOnly && !isRunning;
  const isOn = active && missing.length === 0;

  useEffect(() => {
    if (!run || frozenStep !== undefined || run.at >= run.path.length) return;
    const timer = setTimeout(() => setRun({ ...run, at: run.at + 1 }), RUN_STEP_MS);
    return () => clearTimeout(timer);
  }, [run, frozenStep]);

  useEffect(() => {
    if (!isDirty) return;
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [isDirty]);

  useEffect(() => {
    const target = focusNext.current;
    if (target === null) return;
    focusNext.current = null;
    const element =
      target === 'panel'
        ? (panel.current?.querySelector<HTMLElement>('input') ??
          panel.current?.querySelector<HTMLElement>('button'))
        : root.current?.querySelector<HTMLElement>(`[data-step="${target}"] button`);
    element?.focus({ preventScroll: target !== 'panel' });
  });

  const edit = (next: Graph) => {
    setGraph(next);
    setSavedNow(false);
  };
  const open = (id: string | null) => {
    setSearch('');
    setSel(id);
    if (id !== null) focusNext.current = 'panel';
  };
  const nameOf = (step: Step) =>
    operationOf(step, locale)?.name ??
    (step.service ? serviceById(step.service).name : t.newReaction);

  /** Leaves out a step that was added and never set up. */
  const tidy = (next: Graph, keep: string | null): Graph => ({
    ...next,
    yes: next.yes.filter((step) => step.service !== null || step.id === keep),
    no: next.no.filter((step) => step.service !== null || step.id === keep),
    trigger: next.trigger?.service === null && keep !== 't' ? null : next.trigger,
  });
  const select = (id: string) => {
    const next = sel === id ? null : id;
    setGraph(tidy(graph, next));
    open(next);
  };
  const close = () => {
    // A step left blank goes away: the focus moves to the one before it.
    const branch = sel ? branchOf(graph, sel) : undefined;
    const chain = branch ? graph[branch] : [];
    const at = chain.findIndex((step) => step.id === sel);
    const isDropped = at >= 0 && chain[at]?.service === null;
    focusNext.current = isDropped ? (chain[at - 1]?.id ?? 't') : sel;
    setGraph(tidy(graph, null));
    setSel(null);
  };

  const add = (branch: Branch, index: number) => {
    counter.current += 1;
    const id = `n${counter.current}`;
    edit(tidy(insert(graph, branch, index, blank(id)), id));
    open(id);
  };

  const deleteStep = (step: Step) => {
    const branch = branchOf(graph, step.id);
    const chain = branch ? graph[branch] : [];
    const at = chain.findIndex((candidate) => candidate.id === step.id);
    edit(remove(graph, step.id));
    focusNext.current = (chain[at + 1] ?? chain[at - 1])?.id ?? 't';
    setSel(null);
    toasts.show({
      message: t.deletedToast(nameOf(step)),
      action: {
        label: t.undo,
        // Only the deleted step comes back: what was edited since stays.
        onPress: () => {
          if (!branch) return;
          setGraph((now) => insert(now, branch, Math.min(at, now[branch].length), step));
          setSavedNow(false);
        },
      },
    });
  };

  const addCondition = () => {
    const outputs = (graph.trigger && operationOf(graph.trigger, locale)?.outputs) ?? [];
    const output = outputs.find((out) => out.isBoolean) ?? outputs[0];
    edit({
      ...graph,
      condition: {
        ref: output ? `t.${output.id}` : '',
        op: 'eq',
        value: output?.isBoolean ? 'no' : '',
      },
    });
    open('condition');
  };
  const removeCondition = () => {
    edit({ ...graph, condition: null, no: [] });
    setSel(null);
    setDialog(null);
    focusNext.current = 't';
  };

  /** Says what keeps the AREA from being saved or tested, and shows where. */
  const check = (): boolean => {
    setTried(true);
    if (!isComplete(graph)) {
      toasts.show({ message: t.needReaction, kind: 'error' });
      return false;
    }
    const order = [
      't',
      'condition',
      ...graph.yes.map((step) => step.id),
      ...graph.no.map((step) => step.id),
    ];
    const first = order.find((id) => found[id]);
    if (first !== undefined) {
      open(first);
      return false;
    }
    return true;
  };
  const save = (): boolean => {
    if (!check()) return false;
    setSaved(graph);
    setSavedNow(true);
    toasts.show({ message: t.savedToast, kind: 'success' });
    return true;
  };
  const activate = (next: boolean) => {
    const isReady =
      saved !== null &&
      !isDirty &&
      isComplete(graph) &&
      missing.length === 0 &&
      Object.keys(found).length === 0;
    if (next && !isReady) {
      toasts.show({ message: t.cannotActivate, kind: 'error' });
      return;
    }
    setActive(next);
  };

  const conditionWords = (): { title: string; test: string; plain: string } | null => {
    const { condition } = graph;
    if (!condition) return null;
    const label = valueLabel(graph, condition.ref, locale);
    const expected =
      condition.value === 'no'
        ? t.no.toLowerCase()
        : condition.value === 'yes'
          ? t.yes.toLowerCase()
          : condition.value;
    const test = `${label} ${t.operators[condition.op]}${condition.op === 'empty' ? '' : ` ${expected}`}`;
    const isPrerelease = condition.ref === 't.prerelease' && condition.op === 'eq';
    if (!isPrerelease) return { title: test, test, plain: test };
    const isNot = condition.value === 'no';
    return {
      title: isNot ? t.notPrerelease : t.prerelease,
      test,
      plain: isNot ? t.releaseIsNot : t.releaseIs,
    };
  };
  const words = conditionWords();

  const phaseOf = (id: string) => {
    if (!run) return null;
    const at = run.path.indexOf(id);
    if (at < 0) return 'skipped';
    return at < run.at ? 'done' : at === run.at ? 'live' : 'wait';
  };

  const statusOf = (id: string, step: Step | null): StatusBadgeProps | null => {
    const phase = phaseOf(id);
    if (phase === 'done') {
      return {
        ...runStatus.succeeded,
        label:
          id === 'condition'
            ? run?.path.length && graph.condition && holds(graph.condition, sample)
              ? t.yes
              : t.no
            : t.succeeded,
      };
    }
    if (phase === 'live') return { ...runStatus.running, label: t.running };
    if (phase === 'wait') return { ...runStatus.queued, label: t.queued };
    if (phase === 'skipped') return { ...runStatus.skipped, label: t.skipped };
    if (shown[id]) return { kind: 'bad', icon: CircleAlert, label: t.fix };
    if (step && !step.op) {
      return step.service ? { kind: 'neutral', icon: CircleDashed, label: t.toSet } : null;
    }
    if (step?.service && connections[step.service] === 'off') {
      return { kind: 'warn', icon: Plug, label: t.toConnect };
    }
    const isChanged = changed.some((c) => c.step !== 'condition' && c.step?.id === id);
    if (dialog === 'leave' && isChanged) {
      return { kind: 'warn', icon: Pencil, label: t.modified };
    }
    return { kind: 'neutral', icon: Check, label: t.ready };
  };

  const subtitleOf = (step: Step) => {
    if (!step.service) return t.step1;
    const operation = operationOf(step, locale);
    if (!operation) return step.id === 't' ? t.step2Trigger : t.step2Reaction;
    const { name } = serviceById(step.service);
    if (connections[step.service] === 'off') return `${name} · ${t.afterConnection}`;
    const shownField = operation.fields.find((field) => field.kind === 'select' || field.isEmail);
    const value = shownField && step.values[shownField.id];
    return typeof value === 'string' && value !== '' ? `${name} · ${value}` : name;
  };

  const node = (step: Step, isTrigger: boolean) => {
    const problem = shown[step.id];
    const status = statusOf(step.id, step);
    const branch = branchOf(graph, step.id);
    const chain = branch ? graph[branch] : [];
    const at = chain.findIndex((candidate) => candidate.id === step.id);
    const isSelected = sel === step.id;
    const phase = phaseOf(step.id);
    const isOff = step.service !== null && connections[step.service] === 'off';
    const mark =
      step.service === null ? (
        <ServiceDrop mark="" icon={Plus} size="lg" />
      ) : !step.op || isOff || phase === 'wait' || phase === 'skipped' ? (
        <ServiceDrop mark={serviceById(step.service).mark} size="lg" />
      ) : (
        <Mark service={step.service} size="lg" />
      );
    return (
      <div data-step={step.id} className="contents">
        <BuilderStep
          isTrigger={isTrigger && step.op !== null}
          mark={mark}
          title={step.service === null ? (isTrigger ? t.newTrigger : t.newReaction) : nameOf(step)}
          subtitle={subtitleOf(step)}
          {...(status && { status: <StatusBadge {...status} /> })}
          {...(problem && { error: problem.message })}
          isSelected={isSelected}
          isLive={phase === 'live'}
          isNew={step.id.startsWith('n')}
          onPress={() => !isRunning && select(step.id)}
          {...(isSelected &&
            canEdit &&
            branch &&
            step.service && {
              tools: (
                <>
                  <ToolButton
                    icon={ArrowUp}
                    label={t.moveUp}
                    isDisabled={at === 0}
                    onPress={() => {
                      focusNext.current = step.id;
                      edit(move(graph, step.id, -1));
                    }}
                  />
                  <ToolButton
                    icon={ArrowDown}
                    label={t.moveDown}
                    isDisabled={at === chain.length - 1}
                    onPress={() => {
                      focusNext.current = step.id;
                      edit(move(graph, step.id, 1));
                    }}
                  />
                  <ToolButton icon={Trash2} label={t.remove} onPress={() => deleteStep(step)} />
                </>
              ),
            })}
        />
      </div>
    );
  };

  const canvasStep = (step: Step): CanvasStep => {
    const phase = phaseOf(step.id);
    return {
      id: step.id,
      node: node(step, false),
      ...((phase === 'done' || phase === 'live') && { run: phase }),
    };
  };

  const emptyMark = <ServiceDrop mark="" icon={Plus} size="lg" />;
  const trigger = graph.trigger ? (
    node(graph.trigger, true)
  ) : (
    <div data-step="t" className="contents">
      <EmptyStep
        label={t.chooseTrigger}
        description={t.chooseTriggerDetail}
        mark={emptyMark}
        {...(canEdit && {
          onPress: () => {
            edit({ ...graph, trigger: blank('t') });
            open('t');
          },
        })}
      />
    </div>
  );

  const conditionStatus = statusOf('condition', null);
  const condition =
    graph.condition && words ? (
      <div data-step="condition" className="contents">
        <BuilderStep
          mark={<ServiceDrop mark="" icon={Split} color="litchi" size="lg" />}
          title={words.title}
          subtitle={`${t.condition} · ${words.test}`}
          {...(conditionStatus && { status: <StatusBadge {...conditionStatus} /> })}
          {...(shown.condition && { error: shown.condition.message })}
          isSelected={sel === 'condition'}
          isLive={phaseOf('condition') === 'live'}
          onPress={() => !isRunning && select('condition')}
        />
      </div>
    ) : graph.trigger?.op && canEdit ? (
      <EmptyStep
        icon={Split}
        label={t.addCondition}
        description={t.addConditionDetail}
        onPress={addCondition}
      />
    ) : undefined;

  const otherwiseSkipped =
    run !== null && graph.condition !== null && holds(graph.condition, sample);

  const selectedStep = sel === null ? undefined : allSteps(graph).find((step) => step.id === sel);
  const isBlank = graph.trigger === null && graph.yes.length === 0;
  const side = isRunning ? undefined : selectedStep ? (
    <StepPanel
      key={selectedStep.id}
      step={selectedStep}
      graph={graph}
      locale={locale}
      t={t}
      problem={shown[selectedStep.id] ?? null}
      connections={connections}
      isReadOnly={isReadOnly}
      search={search}
      onSearch={setSearch}
      onChange={(next) => {
        if (next.service !== selectedStep.service || next.op !== selectedStep.op) {
          focusNext.current = 'panel';
        }
        edit(update(graph, next.id, () => next));
      }}
      onConnect={(service) => {
        setConnections({ ...connections, [service]: 'connected' });
        toasts.show({ message: t.connectedToast(serviceById(service).name), kind: 'success' });
      }}
      onClose={close}
    />
  ) : sel === 'condition' && graph.condition && words ? (
    <ConditionPanel
      condition={graph.condition}
      graph={graph}
      locale={locale}
      t={t}
      problem={shown.condition ?? null}
      isReadOnly={isReadOnly}
      sentence={graph.no.length > 0 ? t.sentence(words.plain) : t.sentenceStop(words.plain)}
      mark={<ServiceDrop mark="" icon={Split} color="litchi" />}
      onChange={(next) => edit({ ...graph, condition: next })}
      onRemove={() => (graph.no.length > 0 ? setDialog('removeCondition') : removeCondition())}
      onClose={close}
    />
  ) : isBlank ? (
    <div className="w-full max-w-[392px]">
      <Panel title={t.helpTitle} size="poster">
        <div className="flex flex-col gap-5">
          <NumberedList items={t.help} />
          <Text variant="label" tone="muted">
            {t.helpExample}
          </Text>
          <Button
            variant="soft"
            icon={Store}
            isFullWidth
            label={t.templates}
            href={webHref('store')}
          />
        </div>
      </Panel>
    </div>
  ) : undefined;

  const reactionCount = run?.path.length ?? 0;
  const badge: StatusBadgeProps = run
    ? run.at >= run.path.length
      ? { ...runStatus.succeeded, label: t.runDone(reactionCount) }
      : { ...runStatus.running, label: t.runStep(run.at + 1, reactionCount) }
    : tried && isDirty && Object.keys(found).length > 0
      ? { kind: 'bad', icon: CircleAlert, label: t.toFix(Object.keys(found).length) }
      : missing.length > 0
        ? { kind: 'warn', icon: Plug, label: t.toConnectCount(missing.length) }
        : saved === null
          ? { kind: 'neutral', icon: CircleDashed, label: t.draft }
          : isDirty
            ? {
                kind: 'warn',
                icon: Pencil,
                label: changed.length > 1 ? t.unsavedCount(changed.length) : t.unsaved,
              }
            : {
                kind: 'ok',
                icon: runStatus.succeeded.icon,
                label: isSavedNow ? t.savedNow : t.savedAt,
              };

  const name = saved === null && graph.name === '' ? t.newName : graph.name;
  const changeLines = changed.map((change, i) => {
    const step = change.step === 'condition' ? t.condition : change.step && nameOf(change.step);
    const text =
      change.kind === 'renamed'
        ? t.renamed
        : change.kind === 'reordered'
          ? t.reordered
          : t[change.kind](step ?? '');
    return { id: `${i}`, text };
  });
  const sampleOutput =
    graph.condition && graph.trigger
      ? operationOf(graph.trigger, locale)?.outputs.find(
          (out) => `t.${out.id}` === graph.condition?.ref,
        )
      : undefined;

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || event.defaultPrevented || dialog || sel === null) return;
    close();
  };

  const leave = () => {
    setLeft(true);
    void openScreen(destination.current);
  };

  const bar = (
    <>
      <AppBar
        back={{ href: webHref('areas'), label: t.back }}
        overline={t.overline}
        title={name}
        {...(canEdit && { onTitleChange: (next: string) => edit({ ...graph, name: next }) })}
      >
        <span role="status" aria-live="polite">
          <StatusBadge {...badge} />
        </span>
        <Switch
          label={isOn ? t.on : t.off}
          isLabelFirst
          isSelected={isOn}
          isDisabled={isReadOnly || isLoading}
          onChange={activate}
        />
        {isRunning ? (
          <Button variant="soft" size="sm" label={t.stop} onPress={() => setRun(null)} />
        ) : (
          <Button
            variant="soft"
            size="sm"
            icon={Play}
            label={t.test}
            isDisabled={isReadOnly || isOffline || isLoading || !graph.trigger}
            onPress={() => {
              if (check()) setDialog('test');
            }}
          />
        )}
        <Button
          size="sm"
          label={t.save}
          isDisabled={!canEdit || isOffline || isLoading || !graph.trigger}
          onPress={save}
        />
      </AppBar>
      {(isOffline || isReadOnly) && (
        <div className="mx-4 mt-6">
          <Notice
            kind={isOffline ? 'warning' : 'info'}
            title={isOffline ? t.offlineTitle : t.readOnlyTitle}
            body={isOffline ? t.offlineBody : t.readOnlyBody}
          />
        </div>
      )}
    </>
  );

  let content = null;
  if (hasLeft) {
    content = (
      <div className="flex min-h-dvh items-center justify-center bg-ground p-5 text-ink">
        <EmptyState
          title={t.leftTitle}
          body={t.leftBody}
          action={<Button label={t.reopen} onPress={() => setLeft(false)} />}
        />
      </div>
    );
  } else if (isLoading) {
    content = (
      <div aria-busy="true" className="min-h-dvh bg-ground pt-4 text-ink">
        {bar}
        <div className="mx-auto flex max-w-[436px] flex-col gap-5 p-5">
          <p className="sr-only">{t.loading}</p>
          <Skeleton height="item" rows={3} />
        </div>
      </div>
    );
  } else {
    content = (
      // biome-ignore lint/a11y/noStaticElementInteractions: Escape closes the settings from anywhere.
      <div ref={root} onKeyDown={onKeyDown} className="grid min-h-dvh grid-cols-[minmax(0,1fr)]">
        <h1 className="sr-only">{t.builder(name)}</h1>
        <BuilderCanvas
          label={t.builder(name)}
          words={{ when: t.when, condition: t.if, reactions: t.reactions }}
          trigger={trigger}
          hasTrigger={Boolean(graph.trigger?.op)}
          {...(condition !== undefined && { condition })}
          steps={graph.yes.map(canvasStep)}
          {...(graph.yes.length === 0 && {
            placeholder: (
              <EmptyStep
                label={t.addReaction}
                description={t.addReactionDetail}
                mark={emptyMark}
                {...(canEdit && { onPress: () => add('yes', 0) })}
              />
            ),
          })}
          {...(graph.condition && {
            otherwise: {
              yesLabel: t.ifYes,
              label: t.otherwise,
              steps: graph.no.map(canvasStep),
              placeholder: (
                <EmptyStep
                  icon={CircleSlash}
                  label={t.nothing}
                  description={otherwiseSkipped ? t.notFollowed : t.stopsThere}
                />
              ),
            },
          })}
          endLabel={t.end}
          insertLabel={t.insert}
          addLabel={t.add}
          {...(canEdit && {
            onInsert: (branch: 'then' | 'otherwise', index: number) =>
              add(branch === 'then' ? 'yes' : 'no', index),
          })}
          bar={bar}
          {...(side !== undefined && {
            panel: (
              <div ref={panel} className="contents">
                {side}
              </div>
            ),
          })}
        />
      </div>
    );
  }

  return (
    <RouterProvider
      navigate={(href) => {
        destination.current = href;
        if (isDirty) setDialog('leave');
        else leave();
      }}
    >
      {content}
      <Dialog
        isOpen={dialog === 'leave'}
        onOpenChange={(isOpen) => !isOpen && setDialog(null)}
        title={t.leaveTitle}
        actions={
          <>
            <Button variant="soft" label={t.cancel} onPress={() => setDialog(null)} />
            <Button
              variant="line"
              label={t.leave}
              onPress={() => {
                setGraph(saved ?? initial);
                setDialog(null);
                leave();
              }}
            />
            <Button
              label={t.saveLeave}
              onPress={() => {
                setDialog(null);
                if (save()) leave();
              }}
            />
          </>
        }
      >
        <Text>{t.leaveBody(changeLines.length)}</Text>
        <PointList points={changeLines} />
      </Dialog>
      <Dialog
        isOpen={dialog === 'removeCondition'}
        onOpenChange={(isOpen) => !isOpen && setDialog(null)}
        title={t.removeConditionTitle}
        isDanger
        icon={Trash2}
        actions={
          <>
            <Button variant="soft" label={t.cancel} onPress={() => setDialog(null)} />
            <Button variant="danger" label={t.removeCondition} onPress={removeCondition} />
          </>
        }
      >
        <Text>{t.removeConditionBody(graph.no.length)}</Text>
      </Dialog>
      <Dialog
        isOpen={dialog === 'test'}
        onOpenChange={(isOpen) => !isOpen && setDialog(null)}
        title={t.testTitle}
        icon={Play}
        actions={
          <>
            <Button variant="soft" label={t.cancel} onPress={() => setDialog(null)} />
            <Button
              label={t.testRun}
              onPress={() => {
                setDialog(null);
                setSel(null);
                setRun({ path: pathOf(graph, sample), at: 0 });
              }}
            />
          </>
        }
      >
        <Text>{t.testBody}</Text>
        {sampleOutput?.isBoolean && (
          <Select
            label={sampleOutput.label}
            placeholder={sampleOutput.label}
            options={[
              { id: 'no', label: t.no.toLowerCase() },
              { id: 'yes', label: t.yes.toLowerCase() },
            ]}
            value={sample}
            onChange={setSample}
          />
        )}
        {sampleOutput && !sampleOutput.isBoolean && (
          <TextField label={sampleOutput.label} value={sample} onChange={setSample} />
        )}
      </Dialog>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.closeToast} />
    </RouterProvider>
  );
}
