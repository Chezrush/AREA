import { CircleCheck, Eye, Plus, Search, Send, Siren, TriangleAlert } from 'lucide-react';
import { useState } from 'react';
import { Banner } from '../components/Banner';
import { Button } from '../components/Button';
import { Checkbox } from '../components/Checkbox';
import { Chip } from '../components/Chip';
import { KeyValue } from '../components/KeyValue';
import { Menu } from '../components/Menu';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { RolloutSteps } from '../components/RolloutSteps';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { Timeline } from '../components/Timeline';
import { adminHref } from './frame';
import { useToasts } from './list-kit';
import { Action, ConfirmDialog } from './screen-kit';

export const incidentBanner = 'Some Twitch AREAs may run late. We are on it.';

const stages = ['Detected', 'Identified', 'Monitoring', 'Resolved'] as const;

/** The follow-up of one incident: where it stands, what was said, what users see. */
export function IncidentDetail({ lockedReason }: { lockedReason?: string | undefined }) {
  const [isResolved, setResolved] = useState(false);
  const [services, setServices] = useState(['Twitch']);
  const [draft, setDraft] = useState('');
  const [updatesBanner, setUpdatesBanner] = useState(true);
  const [banner, setBanner] = useState(incidentBanner);
  const [isResolving, setResolving] = useState(false);
  const [updates, setUpdates] = useState([
    {
      id: '3',
      time: '09:30',
      title: 'Monitoring',
      text: 'Twitch fixed it on their side; 12 % of refusals, going down. We watch for 1 h.',
      author: 'Team',
      icon: Eye,
      tone: 'mandarine' as const,
    },
    {
      id: '2',
      time: '08:58',
      title: 'Identified',
      text: 'Twitch rejects the tokens issued before 18 December. The users concerned see "Twitch to reconnect".',
      author: 'Team',
      icon: Search,
      tone: 'orgeat' as const,
    },
    {
      id: '1',
      time: '08:52',
      title: 'Incident declared',
      text: 'Banner published in the web and mobile apps.',
      author: 'Team',
      icon: Siren,
      tone: 'grenadine' as const,
    },
  ]);
  const { say, region } = useToasts();
  const times = ['08:40', '08:58', '09:30', isResolved ? 'Now' : '—'];
  const current = isResolved ? 3 : 2;
  const publish = () => {
    setUpdates((all) => [
      {
        id: String(all.length + 1),
        time: 'Now',
        title: 'Update',
        text: draft,
        author: 'Camille Roux',
        icon: Send,
        tone: 'mandarine' as const,
      },
      ...all,
    ]);
    if (updatesBanner) setBanner(draft);
    setDraft('');
    say('Update published');
  };
  const strip = isResolved ? undefined : (
    <Banner icon={TriangleAlert} tone="mandarine" title="Twitch is having trouble.">
      {banner}
    </Banner>
  );

  return (
    <>
      <PageHeader
        title="Twitch refuses some of the calls"
        back={{ href: adminHref('incidents'), label: 'Incidents and maintenance' }}
        intro="Incident declared by Hugo Petit at 08:52 · detected at 08:40"
        actions={
          isResolved ? (
            <StatusBadge kind="ok" icon={CircleCheck} label="Resolved" />
          ) : (
            <Action
              label="Mark as resolved"
              icon={CircleCheck}
              size="sm"
              lockedReason={lockedReason}
              onPress={() => setResolving(true)}
            />
          )
        }
      />
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-5 min-[1100px]:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div className="flex flex-col gap-5">
          <Panel title="Follow-up">
            <RolloutSteps
              label="Stages of the incident"
              stateLabels={{ done: 'Done', current: 'Current', todo: 'To come' }}
              steps={stages.map((label, index) => ({
                id: label,
                label,
                note: times[index] ?? '—',
                state:
                  index < current || isResolved ? 'done' : index === current ? 'current' : 'todo',
                ...(index === 2 && { icon: Eye }),
              }))}
            />
          </Panel>
          <Panel title="Updates">
            <Timeline days={[{ id: 'today', label: 'Today', events: updates }]} />
            <TextField
              label="New update"
              isMultiline
              placeholder="What changed, in one sentence"
              value={draft}
              onChange={setDraft}
              isDisabled={lockedReason !== undefined}
            />
            <div className="flex flex-wrap items-center gap-4">
              <Action
                label="Publish the update"
                icon={Send}
                size="sm"
                isDisabled={draft.trim() === ''}
                lockedReason={lockedReason}
                onPress={publish}
              />
              <Checkbox
                label="Update the banner too"
                isSelected={updatesBanner}
                onChange={setUpdatesBanner}
              />
            </div>
          </Panel>
        </div>
        <div className="flex flex-col gap-5">
          <Panel title="Services affected">
            <div className="flex flex-wrap items-center gap-2">
              {services.map((service) => (
                <Chip key={service} label={service} tone="litchi" />
              ))}
              {lockedReason === undefined && (
                <Menu
                  trigger={<Button label="Add" icon={Plus} variant="soft" size="sm" />}
                  items={['GitHub', 'Discord', 'Google', 'Spotify']
                    .filter((name) => !services.includes(name))
                    .map((name) => ({ id: name, label: name }))}
                  onAction={(name) => setServices([...services, name])}
                />
              )}
            </div>
            <KeyValue
              rows={[
                {
                  label: 'Severity',
                  value: <StatusBadge kind="warn" icon={TriangleAlert} label="Degraded" />,
                },
                { label: 'AREAs affected', value: '214' },
                { label: 'Users', value: '1 892' },
              ]}
            />
          </Panel>
          <Panel title="The banner">
            {strip ? (
              <>
                <Text variant="caption" tone="muted">
                  Web · on top of every page
                </Text>
                {strip}
                <Text variant="caption" tone="muted">
                  Mobile · under the title bar, 393 pt
                </Text>
                <div className="max-w-[360px]">{strip}</div>
              </>
            ) : (
              <Text>No banner is shown any more.</Text>
            )}
            <Text variant="caption" tone="muted">
              One version per language: French and English.
            </Text>
          </Panel>
        </div>
      </div>
      {isResolving && (
        <ConfirmDialog
          title="Mark the incident as resolved?"
          icon={CircleCheck}
          confirmLabel="Resolve"
          facts={[
            { icon: CircleCheck, text: 'The banner disappears from the web and mobile apps.' },
          ]}
          onClose={() => setResolving(false)}
          onConfirm={() => {
            setResolving(false);
            setResolved(true);
            say('Incident resolved');
          }}
        />
      )}
      {region}
    </>
  );
}
