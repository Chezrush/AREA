import type { Meta, StoryObj } from '@storybook/react-vite';
import { Eye, Search } from 'lucide-react';
import { Timeline } from './Timeline';

const days = [
  {
    id: 'today',
    label: 'Today',
    events: [
      {
        id: '2',
        time: '09:30',
        title: 'Watching',
        text: 'Errors are going down.',
        author: 'Team',
        icon: Eye,
        tone: 'mandarine' as const,
      },
      { id: '1', time: '08:58', title: 'Identified', icon: Search, tone: 'orgeat' as const },
    ],
  },
];

const meta: Meta = { title: 'Data/Timeline' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-5">
      <Timeline days={days} />
      <Timeline days={days} variant="log" />
    </div>
  ),
};
