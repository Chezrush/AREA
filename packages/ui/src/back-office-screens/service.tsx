import { Ban, Check, RefreshCw, Users } from 'lucide-react';
import { useId, useState } from 'react';
import { Button } from '../components/Button';
import { DisabledWithReason } from '../components/DisabledWithReason';
import { KeyValue } from '../components/KeyValue';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { NumberStepper } from '../components/NumberStepper';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { Text } from '../components/Text';
import type { AdminRole } from './frame';
import { adminHref } from './frame';
import { RoleBanner, useToasts } from './list-kit';
import { ConfirmDialog } from './screen-kit';
import { type Service, services } from './services-data';

export interface ServiceDetailProps {
  service?: Service;
  role?: AdminRole;
  /** Opens the confirmation at once, as on its board. */
  isAskingAtStart?: boolean;
}

/** The settings of one service, and the way to switch it off. */
export function ServiceDetail({
  service = services[5] as Service,
  role = 'admin',
  isAskingAtStart = false,
}: ServiceDetailProps) {
  const start = { interval: service.interval ?? 60, quota: 300 };
  const [saved, setSaved] = useState(start);
  const [draft, setDraft] = useState(start);
  const [change, setChange] = useState('Camille Roux, 09:12: interval 120 → 60 s');
  const [isAsking, setAsking] = useState(isAskingAtStart);
  const [isProposed, setProposed] = useState(false);
  const toasts = useToasts();
  const intervalId = useId();
  const quotaId = useId();
  const canAct = role !== 'readonly';
  const isDirty = draft.interval !== saved.interval || draft.quota !== saved.quota;

  return (
    <>
      <RoleBanner role={role} />
      <PageHeader
        title={service.name}
        back={{ href: adminHref('services'), label: 'Services' }}
        meta={`${service.users?.toLocaleString('en') ?? 'No'} connected users · ${service.areas.toLocaleString('en')} AREAs depend on it`}
        actions={
          <Button
            label="Save"
            icon={Check}
            isDisabled={!canAct || !isDirty}
            onPress={() => {
              setChange(
                `Camille Roux, just now: interval ${saved.interval} → ${draft.interval} s, quota ${draft.quota} / h`,
              );
              setSaved(draft);
              toasts.say(`Settings of ${service.name} saved`);
            }}
          />
        }
      />
      {service.state === 'failing' && (
        <Notice
          kind="danger"
          title="Failing since 08:40"
          body={`38% of the calls are refused: tokens expired on the side of ${service.name}. The users concerned see "${service.name} to reconnect" in the application.`}
        />
      )}
      {isProposed && (
        <Notice
          kind="warning"
          title="Disabling proposed"
          body="Nothing is applied until another administrator approves it."
        />
      )}
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 min-[1240px]:grid-cols-[minmax(0,1fr)_340px]">
        <div className="flex min-w-0 flex-col gap-4">
          <Panel title="Settings">
            <div className="flex flex-col gap-2">
              <span id={intervalId} className="type-label">
                Check interval
              </span>
              <div className="flex flex-wrap items-center gap-3">
                <NumberStepper
                  aria-labelledby={intervalId}
                  value={draft.interval}
                  onChange={(interval) => setDraft({ ...draft, interval })}
                  minValue={30}
                  maxValue={900}
                  unit="s"
                  decrementLabel="Shorter interval"
                  incrementLabel="Longer interval"
                  isDisabled={!canAct}
                />
                <Text variant="caption" tone="muted">
                  Between 30 s and 15 min · default 60 s · shorter is more reactive and calls more
                </Text>
              </div>
            </div>
            <div className="flex flex-col gap-2">
              <span id={quotaId} className="type-label">
                Call quota, per user
              </span>
              <div className="flex flex-wrap items-center gap-3">
                <NumberStepper
                  aria-labelledby={quotaId}
                  value={draft.quota}
                  onChange={(quota) => setDraft({ ...draft, quota })}
                  minValue={60}
                  maxValue={800}
                  unit="/ h"
                  decrementLabel="Lower quota"
                  incrementLabel="Higher quota"
                  isDisabled={!canAct}
                />
                <Text variant="caption" tone="muted">
                  Between 60 / h and 800 / h · default 300 / h · {service.name} limits the whole
                  server to {service.quota}
                </Text>
              </div>
            </div>
          </Panel>
          <Panel title="Sensitive area" tone="danger">
            <Text>
              Disabling {service.name} stops the {service.areas.toLocaleString('en')} AREAs that
              depend on it. Accounts stay connected; nothing is deleted.
            </Text>
            {canAct && !isProposed ? (
              <Button
                label={`Disable ${service.name}`}
                icon={Ban}
                variant="danger"
                isFullWidth
                onPress={() => setAsking(true)}
              />
            ) : (
              <DisabledWithReason
                isFullWidth
                reason={
                  canAct
                    ? 'Waiting for another administrator'
                    : 'Reserved for the Ops and Administrator roles'
                }
              >
                {(describedBy) => (
                  <Button
                    label={`Disable ${service.name}`}
                    icon={Ban}
                    variant="danger"
                    isDisabled
                    aria-describedby={describedBy}
                  />
                )}
              </DisabledWithReason>
            )}
          </Panel>
        </div>
        <Panel title="In numbers">
          <KeyValue
            layout="stacked"
            rows={[
              { label: 'Calls, last hour', value: '41,280' },
              { label: 'Refused', value: '15,686 · 38%' },
              { label: 'Response time', value: 'p95 420 ms' },
              { label: 'Last change', value: change },
            ]}
          />
          <Link href="https://grafana.example.com" external newTabLabel="(new tab)">
            Open in Grafana
          </Link>
        </Panel>
      </div>
      {isAsking && (
        <ConfirmDialog
          title={`Disable ${service.name} in production?`}
          icon={Ban}
          isDanger
          isTwoPerson
          typeToConfirm={service.name}
          confirmLabel="Propose the disabling"
          onClose={() => setAsking(false)}
          onConfirm={() => {
            setAsking(false);
            setProposed(true);
            toasts.say('Sent to the administrators for approval');
          }}
          facts={[
            {
              icon: Ban,
              text: `${service.areas.toLocaleString('en')} AREAs will stop starting. Their owners will see "${service.name} unavailable".`,
            },
            {
              icon: Users,
              text: `${service.users?.toLocaleString('en') ?? 'No'} users keep their ${service.name} account connected.`,
            },
            {
              icon: RefreshCw,
              text: `Enabling ${service.name} again starts the checks again, without catching up.`,
            },
          ]}
        />
      )}
      {toasts.region}
    </>
  );
}
