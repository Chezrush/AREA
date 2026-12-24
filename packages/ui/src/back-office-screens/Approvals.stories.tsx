import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  Ban,
  Check,
  Hourglass,
  type LucideIcon,
  Plug,
  Send,
  ShieldCheck,
  Stamp,
  Trash2,
  User,
  Users,
  X,
} from 'lucide-react';
import { useState } from 'react';
import { ApprovalCard } from '../components/ApprovalCard';
import { EmptyState } from '../components/EmptyState';
import { Heading } from '../components/Heading';
import { PageHeader } from '../components/PageHeader';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { AdminFrame, screenMeta } from './frame';
import { LoadError, RoleBanner, useToasts, useView, type View } from './list-kit';
import { Action, atWidth, ConfirmDialog, LoadingCards } from './screen-kit';

interface Request {
  id: string;
  title: string;
  /** What the request does, as the dialogs name it. */
  what: string;
  facts: readonly { icon: LucideIcon; text: string }[];
  onApproval: readonly { icon: LucideIcon; text: string }[];
  onRefusal: string;
  author: string;
  meta: string;
  isMine?: boolean;
  outcome?: 'approved' | 'refused' | 'cancelled';
}

const requests: readonly Request[] = [
  {
    id: 'delete-theo',
    title: 'Delete the account of Théo Lambert',
    what: 'the deletion of the account of Théo Lambert',
    facts: [
      { icon: Trash2, text: 'The account, its 3 AREAs and its 1 204 runs will be deleted.' },
      { icon: Plug, text: 'Its 4 services will be disconnected at the providers.' },
    ],
    onApproval: [
      {
        icon: Trash2,
        text: 'The deletion starts as soon as you approve: account, 3 AREAs, 1 204 runs.',
      },
      { icon: Plug, text: 'Its 4 services are disconnected at the providers.' },
      { icon: User, text: 'Sofia Alves is told and follows the progress in GDPR.' },
    ],
    onRefusal: 'Nothing is deleted. The request stays open in GDPR.',
    author: 'Sofia Alves',
    meta: 'Proposed by Sofia Alves · Privacy, 25 min ago · "Written GDPR request, identity verified" · GDPR request of 14 Dec',
  },
  {
    id: 'send-maintenance',
    title: 'Send "Maintenance Sunday 6:00" to everyone',
    what: 'the sending to everyone',
    facts: [
      { icon: Send, text: '18 240 users, 24 902 devices, in French and English.' },
      { icon: Ban, text: 'Cannot be called back once sent.' },
    ],
    onApproval: [
      { icon: Send, text: 'The notification is sent as scheduled, on 26 Dec at 18:00.' },
      { icon: Ban, text: 'Cannot be called back once sent.' },
    ],
    onRefusal: 'The notification "Maintenance Sunday 6:00" is not sent. It stays a draft.',
    author: 'Yanis Kaci',
    meta: 'Proposed by Yanis Kaci · Product, 1 h ago · "Maintenance planned on 27 December" · Notification scheduled for 26 Dec at 18:00',
  },
  {
    id: 'disable-webhook',
    title: 'Disable Webhook in production',
    what: 'the disabling of Webhook',
    facts: [
      { icon: Ban, text: '1 760 AREAs will stop firing.' },
      { icon: Users, text: 'Their owners will see "Webhook unavailable".' },
    ],
    onApproval: [{ icon: Ban, text: '1 760 AREAs stop firing at once.' }],
    onRefusal: 'Webhook stays available in production.',
    author: 'Hugo Petit',
    meta: 'Proposed by Hugo Petit · Ops, 2 h ago · "Looping calls from one address" · Incident of 19 Dec',
  },
  {
    id: 'role-lea',
    title: 'Change the role of Léa Martin: User → Support',
    what: 'the role change of Léa Martin',
    facts: [
      {
        icon: ShieldCheck,
        text: 'Léa Martin will be able to open the back-office and act on users, AREAs and runs.',
      },
    ],
    onApproval: [],
    onRefusal: '',
    author: 'Camille Roux',
    meta: 'Proposed by you, 3 min ago · "Joins the support team on 4 January" · Team and roles',
    isMine: true,
  },
];

const outcomes = {
  approved: <StatusBadge kind="ok" icon={Check} label="Approved" />,
  refused: <StatusBadge kind="bad" icon={X} label="Refused" />,
  cancelled: <StatusBadge kind="neutral" icon={X} label="Cancelled" />,
};

interface ApprovalsProps {
  initialView?: View;
  viewer?: 'admin' | 'support';
  initialDialog?: { id: string; kind: 'approve' | 'refuse' };
}

function ApprovalsScreen({
  initialView = 'ready',
  viewer = 'admin',
  initialDialog,
}: ApprovalsProps) {
  const [items, setItems] = useState<readonly Request[]>(initialView === 'empty' ? [] : requests);
  const [dialog, setDialog] = useState(initialDialog);
  const [tab, setTab] = useState('approve');
  const { view, retry } = useView(initialView);
  const { say, region } = useToasts();
  const waiting = items.filter((item) => !item.outcome && !item.isMine);
  const mine = items.filter((item) => !item.outcome && item.isMine);
  const past = items.filter((item) => item.outcome);
  const asked = items.find((item) => item.id === dialog?.id);
  const decide = (id: string, outcome: NonNullable<Request['outcome']>, message: string) => {
    setItems((all) => all.map((item) => (item.id === id ? { ...item, outcome } : item)));
    setDialog(undefined);
    say(message);
  };
  const locked = viewer === 'support' ? 'Reserved for administrators' : undefined;

  const card = (request: Request) => (
    <ApprovalCard
      key={request.id}
      title={request.title}
      facts={request.facts}
      meta={request.meta}
      status={
        request.outcome ? (
          outcomes[request.outcome]
        ) : (
          <StatusBadge kind="warn" icon={Hourglass} label="Waiting" />
        )
      }
      actions={
        request.outcome ? undefined : request.isMine ? (
          <>
            <Action label="Approve" size="sm" lockedReason="You cannot approve your own request" />
            <Action
              label="Cancel my request"
              icon={X}
              variant="soft"
              size="sm"
              onPress={() => decide(request.id, 'cancelled', 'Your request is cancelled')}
            />
          </>
        ) : (
          <>
            <Action
              label="Refuse"
              icon={X}
              variant="soft"
              size="sm"
              lockedReason={locked}
              onPress={() => setDialog({ id: request.id, kind: 'refuse' })}
            />
            <Action
              label="Approve"
              icon={Check}
              size="sm"
              lockedReason={locked}
              onPress={() => setDialog({ id: request.id, kind: 'approve' })}
            />
          </>
        )
      }
    />
  );

  const list = (shown: readonly Request[], title: string, body: string) => (
    <div className="flex flex-col gap-4">
      {view === 'error' ? (
        <LoadError what="The approvals" reference="adm-a7p0d" onRetry={retry} />
      ) : view === 'loading' ? (
        <LoadingCards label="Loading the approvals" />
      ) : shown.length === 0 ? (
        <EmptyState size="compact" icon={Stamp} title={title} body={body} />
      ) : (
        shown.map(card)
      )}
    </div>
  );

  return (
    <AdminFrame current="approvals" viewer={viewer} approvals={waiting.length}>
      {viewer === 'support' && <RoleBanner role={viewer} />}
      <PageHeader
        title="Pending approvals"
        intro="The most serious actions wait for a second person to agree before they apply."
      />
      <Tabs
        label="Approvals"
        selected={tab}
        onChange={setTab}
        items={[
          {
            id: 'approve',
            label: 'To approve',
            count: waiting.length,
            content: (
              <div className="flex flex-col gap-4">
                {list(
                  waiting,
                  'Nothing to approve',
                  'No action of your colleagues waits for your agreement. Account deletions, sendings to everyone, services disabled in production and role changes come through here.',
                )}
                {view === 'ready' && viewer === 'admin' && mine.length > 0 && (
                  <>
                    <Heading level={2} size="section">
                      Your request, waiting for a colleague
                    </Heading>
                    {mine.map(card)}
                  </>
                )}
              </div>
            ),
          },
          {
            id: 'mine',
            label: 'My requests',
            count: mine.length,
            content: list(
              mine,
              'No request of yours',
              'What you propose waits here until a colleague decides.',
            ),
          },
          {
            id: 'history',
            label: 'History',
            content: list(
              past,
              'No decision yet',
              'Approved, refused and cancelled requests are kept here.',
            ),
          },
        ]}
      />
      {asked && dialog?.kind === 'approve' && (
        <ConfirmDialog
          title={`Approve ${asked.what}?`}
          icon={Stamp}
          isDanger
          confirmLabel="Approve"
          facts={asked.onApproval}
          onClose={() => setDialog(undefined)}
          onConfirm={() => decide(asked.id, 'approved', 'Request approved')}
        />
      )}
      {asked && dialog?.kind === 'refuse' && (
        <ConfirmDialog
          title={`Refuse ${asked.what}?`}
          icon={X}
          confirmLabel="Refuse"
          reason="required"
          facts={[
            { icon: X, text: asked.onRefusal },
            { icon: User, text: `${asked.author} is told, with your reason.` },
          ]}
          onClose={() => setDialog(undefined)}
          onConfirm={() => decide(asked.id, 'refused', 'Request refused')}
        />
      )}
      {region}
    </AdminFrame>
  );
}

const meta = { title: 'Back-office/Screens/Approvals', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => <ApprovalsScreen /> };
export const Approve: Story = {
  render: () => <ApprovalsScreen initialDialog={{ id: 'delete-theo', kind: 'approve' }} />,
};
export const Refuse: Story = {
  render: () => <ApprovalsScreen initialDialog={{ id: 'send-maintenance', kind: 'refuse' }} />,
};
export const Loading: Story = { render: () => <ApprovalsScreen initialView="loading" /> };
export const LoadFailed: Story = { render: () => <ApprovalsScreen initialView="error" /> };
export const Empty: Story = { render: () => <ApprovalsScreen initialView="empty" /> };
export const Support: Story = { render: () => <ApprovalsScreen viewer="support" /> };
export const Tablet1024: Story = { ...atWidth('tablet1024'), render: () => <ApprovalsScreen /> };
export const Phone390: Story = { ...atWidth('phone390'), render: () => <ApprovalsScreen /> };
