import { CirclePause, CirclePlay, ExternalLink, Hand, RotateCw, User } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { DividedList, DividedRow } from '../components/DividedList';
import { FactList } from '../components/FactList';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { PreviewBox } from '../components/PreviewBox';
import { runStatus } from '../components/run-status';
import { ServiceDrop } from '../components/ServiceDrop';
import { Skeleton } from '../components/Skeleton';
import { StatusBadge } from '../components/StatusBadge';
import { StepChain } from '../components/StepChain';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { type Area, type AreaState, areaStates, areas, drops } from './areas-data';
import { type AdminRole, adminHref } from './frame';
import { AuditNote, LoadError, RoleBanner, useToasts, useView, type View } from './list-kit';

const stateIcons = { active: runStatus.succeeded.icon, paused: CirclePause, team: Hand };

/** The state of an AREA, as written in the list and on its page. */
export function AreaBadge({ state }: { state: AreaState }) {
  return <StatusBadge {...areaStates[state]} icon={stateIcons[state]} />;
}

const stepTitles: Record<string, string> = {
  Gh: 'A release is published',
  If: 'It is not a pre-release',
  Di: 'Message in #announcements',
  Gm: 'Mail to the testers',
  Gc: 'Event "Deployment"',
  Td: 'Task "Check production"',
  Tw: 'The stream goes live',
  Wh: 'A webhook is received',
  Sp: 'A song is saved',
};

const lastRuns = [
  { id: '1', when: 'Today 14:32', what: 'Release v2.4.0 · 3.3 s', isOk: true },
  { id: '2', when: 'Today 09:10', what: 'Gmail refused the send · 6 min 2 s', isOk: false },
  { id: '3', when: 'Yesterday 16:40', what: 'After review · 2 h 12 min', isOk: true },
  { id: '4', when: 'Tue 11:05', what: 'Release v2.3.7 · 2.9 s', isOk: true },
];

const defaultReason =
  'Your AREA sends the same mail in a loop to testers@example.com. We paused it while we check.';

export interface AreaDetailProps {
  area?: Area;
  role?: AdminRole;
  view?: View;
  /** Told when the team pauses or resumes the AREA. */
  onStateChange?: (state: AreaState) => void;
}

/** One AREA, read only, which the team can pause with a reason its owner reads. */
export function AreaDetail({
  area = areas[0] as Area,
  role = 'admin',
  view: initial = 'ready',
  onStateChange,
}: AreaDetailProps) {
  const { view, retry } = useView(initial);
  const [state, setState] = useState(area.state);
  const [isAsking, setAsking] = useState(false);
  const [draft, setDraft] = useState(defaultReason);
  const [paused, setPaused] = useState<{ by: string; reason: string }>();
  const toasts = useToasts();
  const isEmpty = initial === 'empty';
  const canAct = role !== 'readonly';
  const back = { href: adminHref('areas'), label: 'AREAs' };

  const change = (next: AreaState) => {
    setState(next);
    onStateChange?.(next);
  };

  if (view === 'loading')
    return (
      <div aria-busy="true" className="flex flex-col gap-4">
        <p role="status" className="sr-only">
          Loading…
        </p>
        <Skeleton height="card" />
        <Skeleton height="row" rows={6} />
      </div>
    );
  if (view === 'error')
    return (
      <>
        <PageHeader title="AREA" back={back} />
        <LoadError what="This AREA" reference="adm-d1x8m" onRetry={retry} />
      </>
    );

  const steps = isEmpty ? area.services.slice(0, 3) : area.services;
  const action =
    state === 'active'
      ? { label: 'Pause', icon: CirclePause, onPress: () => setAsking(true) }
      : {
          label: 'Resume',
          icon: CirclePlay,
          onPress: () => {
            change('active');
            setPaused(undefined);
            toasts.say(`${area.name} is active again`);
          },
        };

  return (
    <>
      <RoleBanner role={role} />
      <PageHeader
        title={area.name}
        back={back}
        meta={
          <Text as="span" variant="label" tone="muted">
            By{' '}
            <Link href={adminHref('user')} isInline>
              {area.owner}
            </Link>{' '}
            · created {isEmpty ? 'yesterday' : 'on 4 September'} · read only
          </Text>
        }
        actions={
          canAct ? (
            <Button {...action} />
          ) : (
            <DisabledWithReason reason="Reserved for the Support and Administrator roles">
              {(describedBy) => (
                <Button
                  label="Pause"
                  icon={CirclePause}
                  isDisabled
                  aria-describedby={describedBy}
                />
              )}
            </DisabledWithReason>
          )
        }
      />
      {state === 'team' && (
        <Notice
          kind="warning"
          icon={Hand}
          title={paused ? `Paused by ${paused.by}, just now` : 'Paused by the team'}
          body={`${area.owner} reads this reason on the AREA, in the application: "${paused?.reason ?? 'This webhook is called in a loop. We paused it while we check.'}"`}
        />
      )}
      <div className="flex flex-wrap items-center gap-3">
        <AreaBadge state={state} />
        <Text as="span" variant="label" tone="muted">
          Starts on {drops[area.services[0] ?? 'Gh']?.name} ·{' '}
          {isEmpty ? '0 runs' : '38 runs this month'}
        </Text>
      </div>
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 min-[1240px]:grid-cols-[minmax(0,1fr)_380px]">
        <Panel title="The chain">
          <StepChain
            label="The chain"
            steps={steps.map((mark, index) => ({
              id: mark,
              mark: <ServiceDrop mark={mark} color={drops[mark]?.color ?? 'off'} />,
              title: stepTitles[mark] ?? mark,
              subtitle: drops[mark]?.name ?? mark,
              position: `Step ${index + 1}`,
              ...(mark === 'If' && { note: 'Otherwise: nothing, the AREA stops there' }),
            }))}
          />
        </Panel>
        <Panel title="Latest runs">
          {isEmpty ? (
            <Text tone="muted">
              No run yet. It will start at the next release published on the repository.
            </Text>
          ) : (
            <>
              <DividedList label="Latest runs">
                {lastRuns.map((run) => (
                  <DividedRow
                    key={run.id}
                    title={run.when}
                    subtitle={run.what}
                    trailing={
                      <>
                        <StatusBadge
                          {...(run.isOk ? runStatus.succeeded : runStatus.failed)}
                          label={run.isOk ? 'Succeeded' : 'Failed'}
                        />
                        <ToolButton
                          icon={ExternalLink}
                          aria-label={`Open the run of ${run.when} in the history`}
                          href={adminHref('runs')}
                        />
                      </>
                    }
                  />
                ))}
              </DividedList>
              <Text variant="caption" tone="muted">
                The detail opens in the existing history, as for the owner.
              </Text>
            </>
          )}
        </Panel>
      </div>
      <Dialog
        isOpen={isAsking}
        onOpenChange={setAsking}
        title="Pause this AREA?"
        icon={CirclePause}
        color="grenadine"
        actions={
          <>
            <Button variant="soft" label="Cancel" onPress={() => setAsking(false)} />
            <Button
              label="Pause"
              isDisabled={draft.trim() === ''}
              onPress={() => {
                setAsking(false);
                setPaused({ by: 'Camille Roux', reason: draft.trim() });
                change('team');
                toasts.say(`${area.name} is paused`);
              }}
            />
          </>
        }
      >
        <FactList
          facts={[
            { icon: CirclePause, text: `"${area.name}" of ${area.owner} will no longer start.` },
            {
              icon: User,
              text: `${area.owner} will read the reason below in the application, on the AREA.`,
            },
            { icon: RotateCw, text: 'The owner can resume it once the problem is fixed.' },
          ]}
        />
        <PreviewBox label={`What ${area.owner} will see`} icon={Hand}>
          Paused by the AREA team: "{draft}"
        </PreviewBox>
        <TextField
          label="Reason, visible to the owner"
          isMultiline
          value={draft}
          onChange={setDraft}
        />
        <AuditNote />
      </Dialog>
      {toasts.region}
    </>
  );
}
