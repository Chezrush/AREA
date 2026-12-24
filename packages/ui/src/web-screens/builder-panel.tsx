import { ArrowDownUp, Plug, Plus, Trash2, X } from 'lucide-react';
import { type ReactNode, useRef, useState } from 'react';
import { Button } from '../components/Button';
import { Divider } from '../components/Divider';
import { Highlight } from '../components/Highlight';
import { InspectorPanel } from '../components/InspectorPanel';
import { List, ListRow } from '../components/ListRow';
import { Menu } from '../components/Menu';
import { Notice } from '../components/Notice';
import { RichField, type RichFieldHandle, type RichPart } from '../components/RichField';
import { runStatus } from '../components/run-status';
import { SearchField } from '../components/SearchField';
import { Select } from '../components/Select';
import { ServiceDrop } from '../components/ServiceDrop';
import { ServiceRow } from '../components/ServiceRow';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { ValuePill } from '../components/ValuePill';
import {
  type Connection,
  catalog,
  type Field,
  type Locale,
  pickerServices,
  type ServiceId,
  serviceById,
  type Texts,
} from './builder-data';
import {
  before,
  type Condition,
  configured,
  type Graph,
  isAvailable,
  type Operator,
  operationOf,
  type Problem,
  type Step,
  valueLabel,
} from './builder-model';

/** The drop of a service, small in a pill or a list. */
export function Mark({ service, size = 'md' }: { service: ServiceId; size?: 'sm' | 'md' | 'lg' }) {
  const { mark, provider, color } = serviceById(service);
  return <ServiceDrop mark={mark} color={color} size={size} {...(provider && { provider })} />;
}

interface Shared {
  graph: Graph;
  locale: Locale;
  t: Texts;
}

/** The values of the earlier steps, each inserted at the caret. */
function RichValueField({
  field,
  step,
  value,
  error,
  isDisabled,
  onChange,
  graph,
  locale,
  t,
}: Shared & {
  field: Field;
  step: Step;
  value: readonly RichPart[];
  error: string | undefined;
  isDisabled: boolean;
  onChange: (value: RichPart[]) => void;
}) {
  const handle = useRef<RichFieldHandle>(null);
  const [isPicking, setPicking] = useState(false);
  const sources = before(graph, step.id);
  const references = Object.fromEntries(
    value
      .filter((part): part is { ref: string } => typeof part !== 'string')
      .concat(
        sources.flatMap((source) =>
          (operationOf(source, locale)?.outputs ?? []).map((out) => ({
            ref: `${source.id}.${out.id}`,
          })),
        ),
      )
      .map(({ ref }) => {
        const source = ref.split('.')[0];
        const service = [graph.trigger, ...graph.yes, ...graph.no].find(
          (candidate) => candidate?.id === source,
        )?.service;
        return [
          ref,
          {
            label: valueLabel(graph, ref, locale),
            ...(service && { mark: <Mark service={service} size="sm" /> }),
            error: !isAvailable(graph, step.id, ref, locale),
          },
        ];
      }),
  );
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <RichField
        ref={handle}
        label={field.label}
        value={value}
        onChange={onChange}
        references={references}
        missingLabel={t.missingValue}
        isMultiline={field.isMultiline ?? false}
        isDisabled={isDisabled}
        {...(error !== undefined && { error })}
        {...(!isDisabled && {
          labelAction: (
            <ToolButton
              icon={isPicking ? X : Plus}
              label={t.insertValue}
              onPress={() => setPicking(!isPicking)}
            />
          ),
        })}
      />
      {isPicking && !isDisabled && (
        <section aria-label={t.insertValue} className="flex flex-col gap-3">
          {sources.length === 0 && (
            <Text variant="label" tone="muted">
              {t.noValues}
            </Text>
          )}
          {sources.map((source) => {
            const operation = operationOf(source, locale);
            if (!operation || !source.service) return null;
            return (
              <div key={source.id} className="flex flex-col gap-2">
                <Text variant="caption" tone="muted">
                  {t.valuesFrom(operation.name)}
                </Text>
                <div className="flex flex-wrap gap-2">
                  {operation.outputs.map((out) => (
                    <ValuePill
                      key={out.id}
                      size="pick"
                      label={out.label}
                      mark={<Mark service={operation.service} size="sm" />}
                      onPress={() => {
                        handle.current?.insert(`${source.id}.${out.id}`);
                        setPicking(false);
                      }}
                    />
                  ))}
                </div>
              </div>
            );
          })}
        </section>
      )}
    </div>
  );
}

export interface StepPanelProps extends Shared {
  step: Step;
  problem: Problem | null;
  connections: Partial<Record<ServiceId, Connection>>;
  isReadOnly: boolean;
  search: string;
  onSearch: (search: string) => void;
  onChange: (step: Step) => void;
  onConnect: (service: ServiceId) => void;
  onClose: () => void;
}

/** The settings of a step: its service, then what it does, then its fields. */
export function StepPanel({
  step,
  graph,
  locale,
  t,
  problem,
  connections,
  isReadOnly,
  search,
  onSearch,
  onChange,
  onConnect,
  onClose,
}: StepPanelProps) {
  const isTrigger = step.id === graph.trigger?.id;
  const kind = isTrigger ? 'trigger' : 'reaction';
  const operations = catalog(locale).filter((operation) => operation.kind === kind);
  const needle = search.trim().toLowerCase();
  const close = { onClose, closeLabel: t.close };
  const clear = needle !== '' && (
    <ToolButton icon={X} label={t.clearSearch} onPress={() => onSearch('')} />
  );

  if (!step.service) {
    const offered = pickerServices.filter(
      (service) =>
        operations.some((operation) => operation.service === service.id) &&
        service.name.toLowerCase().includes(needle),
    );
    return (
      <InspectorPanel
        title={isTrigger ? t.newTrigger : t.newReaction}
        subtitle={t.pickService}
        {...close}
      >
        <SearchField
          label={t.searchService}
          placeholder={t.searchService}
          clearLabel={t.clearSearch}
          value={search}
          onChange={onSearch}
        />
        <section aria-label={t.services} className="flex flex-col">
          {offered.map((service) => {
            const state = connections[service.id] ?? 'connected';
            const account = serviceById(service.id).accounts[0];
            return (
              <ServiceRow
                key={service.id}
                mark={<Mark service={service.id} />}
                name={service.name}
                detail={account ?? t.webhookDetail}
                {...(account !== undefined && {
                  trailing: (
                    <StatusBadge
                      {...(state === 'connected'
                        ? {
                            kind: 'ok' as const,
                            icon: runStatus.succeeded.icon,
                            label: t.connected,
                          }
                        : {
                            kind: 'warn' as const,
                            icon: Plug,
                            label: state === 'off' ? t.toConnect : t.toReconnect,
                          })}
                    />
                  ),
                })}
                onPress={() => {
                  onSearch('');
                  onChange({ ...step, service: service.id });
                }}
              />
            );
          })}
        </section>
        {offered.length === 0 && (
          <Text variant="label" tone="muted">
            {t.noResult}
          </Text>
        )}
        {clear}
        <Text variant="caption" tone="muted">
          {t.notYet}
        </Text>
      </InspectorPanel>
    );
  }

  const service = serviceById(step.service);
  const offered = operations.filter((operation) => operation.service === step.service);
  const operation = operationOf(step, locale);

  if (!operation) {
    const found = offered.filter((candidate) => candidate.name.toLowerCase().includes(needle));
    const searchLabel = isTrigger ? t.searchTrigger : t.searchReaction;
    return (
      <InspectorPanel
        title={service.name}
        subtitle={isTrigger ? t.pickTrigger : t.pickReaction}
        mark={<Mark service={service.id} />}
        onBack={() => {
          onSearch('');
          onChange({ ...step, service: null });
        }}
        backLabel={t.backToServices}
        {...close}
      >
        <SearchField
          label={searchLabel}
          placeholder={searchLabel}
          clearLabel={t.clearSearch}
          value={search}
          onChange={onSearch}
        />
        <Text variant="label" tone="muted" as="p">
          {t.results(found.length, offered.length, isTrigger)}
        </Text>
        <List label={searchLabel} isBare>
          {found.map((candidate) => (
            <ListRow
              key={candidate.id}
              title={<Highlight text={candidate.name} query={search} />}
              subtitle={candidate.detail}
              onPress={() => {
                onSearch('');
                onChange(configured(step.id, candidate.id, locale));
              }}
            />
          ))}
        </List>
        {found.length === 0 && (
          <Text variant="label" tone="muted">
            {t.noResult}
          </Text>
        )}
        {clear}
      </InspectorPanel>
    );
  }

  const isOff = connections[service.id] === 'off';
  const set = (id: string, value: string | readonly RichPart[]) =>
    onChange({ ...step, values: { ...step.values, [id]: value } });
  const fieldError = (id: string) => {
    const error = problem?.fields[id];
    return error === undefined ? {} : { error };
  };
  return (
    <InspectorPanel
      title={operation.name}
      subtitle={service.name}
      mark={<Mark service={service.id} />}
      {...close}
    >
      {isOff && (
        <>
          <Notice
            kind="warning"
            icon={Plug}
            title={t.notConnected(service.name)}
            body={t.notConnectedBody(service.name)}
          />
          <Button
            isFullWidth
            label={t.connect(service.name)}
            onPress={() => onConnect(service.id)}
          />
          <Text variant="caption" tone="muted">
            {t.backHere}
          </Text>
          <Divider />
        </>
      )}
      <Select
        label={isTrigger ? t.trigger : t.reaction}
        placeholder={t.trigger}
        options={offered.map((candidate) => ({ id: candidate.id, label: candidate.name }))}
        value={operation.id}
        isDisabled={isReadOnly}
        onChange={(id) => id !== step.op && onChange(configured(step.id, id, locale))}
      />
      {!isOff && service.accounts.length > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex min-w-0 flex-col items-start gap-1">
            <Text variant="label" tone="muted">
              {t.account}
            </Text>
            <Text>{step.account}</Text>
            <StatusBadge kind="ok" icon={runStatus.succeeded.icon} label={t.connected} />
          </div>
          {!isReadOnly && service.accounts.length > 1 && (
            <Menu
              trigger={<Button variant="soft" size="sm" label={t.change} />}
              items={service.accounts.map((account) => ({ id: account, label: account }))}
              onAction={(account) => onChange({ ...step, account })}
            />
          )}
        </div>
      )}
      {!isOff && operation.fields.length > 0 && <Divider />}
      {operation.fields.map((field) => {
        const value = step.values[field.id] ?? (field.kind === 'rich' ? [] : '');
        const isDisabled = isReadOnly || isOff;
        if (field.kind === 'rich') {
          return (
            <RichValueField
              key={`${step.id}-${operation.id}-${field.id}`}
              field={field}
              step={step}
              graph={graph}
              locale={locale}
              t={t}
              value={typeof value === 'string' ? [value] : value}
              error={problem?.fields[field.id]}
              isDisabled={isDisabled}
              onChange={(parts) => set(field.id, parts)}
            />
          );
        }
        const text = typeof value === 'string' ? value : '';
        return field.kind === 'select' ? (
          <Select
            key={field.id}
            label={field.label}
            placeholder={isOff ? t.afterConnection : field.label}
            options={(field.options ?? []).map((option) => ({ id: option, label: option }))}
            value={isOff ? null : text}
            isDisabled={isDisabled}
            onChange={(next) => set(field.id, next)}
            {...fieldError(field.id)}
          />
        ) : (
          <TextField
            key={field.id}
            label={field.label}
            {...(field.placeholder !== undefined && { placeholder: field.placeholder })}
            value={text}
            isDisabled={isDisabled}
            onChange={(next) => set(field.id, next)}
            {...fieldError(field.id)}
          />
        );
      })}
      {!isTrigger && operation.outputs.length > 0 && (
        <>
          <Divider />
          <div className="flex flex-col gap-2">
            <Text variant="label" tone="muted">
              {t.nextValues}
            </Text>
            <div className="flex flex-wrap gap-2">
              {operation.outputs.map((out) => (
                <ValuePill
                  key={out.id}
                  label={out.label}
                  mark={<Mark service={service.id} size="sm" />}
                />
              ))}
            </div>
          </div>
        </>
      )}
    </InspectorPanel>
  );
}

export interface ConditionPanelProps extends Shared {
  condition: Condition;
  problem: Problem | null;
  isReadOnly: boolean;
  /** The test in plain words, such as "the release is not a pre-release". */
  sentence: string;
  onChange: (condition: Condition) => void;
  onRemove: () => void;
  onClose: () => void;
  mark: ReactNode;
}

const operators: readonly Operator[] = ['eq', 'ne', 'contains', 'empty'];

export function ConditionPanel({
  condition,
  graph,
  locale,
  t,
  problem,
  isReadOnly,
  sentence,
  onChange,
  onRemove,
  onClose,
  mark,
}: ConditionPanelProps) {
  const outputs = (graph.trigger && operationOf(graph.trigger, locale)?.outputs) ?? [];
  const output = outputs.find((out) => `t.${out.id}` === condition.ref);
  const isBoolean = output?.isBoolean === true;
  const fieldError = (id: string) => {
    const error = problem?.fields[id];
    return error === undefined ? {} : { error };
  };
  return (
    <InspectorPanel
      title={t.condition}
      subtitle={t.conditionDetail}
      mark={mark}
      onClose={onClose}
      closeLabel={t.close}
    >
      <Select
        label={t.valueToTest}
        placeholder={t.valueToTest}
        hint={t.fromTrigger}
        options={outputs.map((out) => ({ id: `t.${out.id}`, label: out.label }))}
        value={output ? condition.ref : null}
        isDisabled={isReadOnly}
        onChange={(ref) => {
          const next = outputs.find((out) => `t.${out.id}` === ref);
          onChange({
            ref,
            op: next?.isBoolean ? 'eq' : condition.op,
            value: next?.isBoolean ? 'no' : '',
          });
        }}
        {...fieldError('ref')}
      />
      <Select
        label={t.comparison}
        placeholder={t.comparison}
        options={operators
          .filter((op) => !isBoolean || op === 'eq' || op === 'ne')
          .map((op) => ({ id: op, label: t.operators[op] }))}
        value={condition.op}
        isDisabled={isReadOnly}
        onChange={(op) => onChange({ ...condition, op: op as Operator })}
      />
      {condition.op !== 'empty' &&
        (isBoolean ? (
          <Select
            label={t.value}
            placeholder={t.value}
            options={[
              { id: 'no', label: t.no.toLowerCase() },
              { id: 'yes', label: t.yes.toLowerCase() },
            ]}
            value={condition.value}
            isDisabled={isReadOnly}
            onChange={(value) => onChange({ ...condition, value })}
          />
        ) : (
          <TextField
            label={t.value}
            value={condition.value}
            isDisabled={isReadOnly}
            onChange={(value) => onChange({ ...condition, value })}
            {...fieldError('value')}
          />
        ))}
      <Notice icon={ArrowDownUp} title={t.plain} body={sentence} />
      <Text variant="caption" tone="muted">
        {t.onlyOne}
      </Text>
      {!isReadOnly && <ToolButton icon={Trash2} label={t.removeCondition} onPress={onRemove} />}
    </InspectorPanel>
  );
}
