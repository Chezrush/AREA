import type { Meta, StoryObj } from '@storybook/react-vite';
import { Check, Hourglass, Trash2, X } from 'lucide-react';
import { ApprovalCard } from './ApprovalCard';
import { Button } from './Button';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'Back-office/ApprovalCard' };

export default meta;

export const Approved: StoryObj = {
  render: () => (
    <ApprovalCard
      title="Deletion approved"
      status={<StatusBadge kind="ok" icon={Check} label="Approved" />}
      summary="Asked by Sofia Alves, approved by Camille Roux. The deletion has started."
      meta="Asked on 15 December"
    />
  ),
};

export const Default: StoryObj = {
  render: () => (
    <ApprovalCard
      title="Delete the account of Théo Lambert"
      status={<StatusBadge kind="warn" icon={Hourglass} label="Pending" />}
      facts={[{ icon: Trash2, text: 'The account and its 3 AREAs are deleted.' }]}
      meta="Asked by Sofia Alves, 25 min ago"
      actions={
        <>
          <Button label="Reject" icon={X} variant="soft" size="sm" />
          <Button label="Approve" icon={Check} size="sm" />
        </>
      }
    />
  ),
};
