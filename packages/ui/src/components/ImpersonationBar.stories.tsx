import type { Meta, StoryObj } from '@storybook/react-vite';
import { ImpersonationBar } from './ImpersonationBar';

const meta: Meta = { title: 'Back-office/ImpersonationBar' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <ImpersonationBar
      title="AREA team · account of Léa Martin"
      detail="Read only · SUP-2318 · Nadia Benali"
      timeLeft="24:12"
      timeLabel="Time left"
      endLabel="End"
      onEnd={() => {}}
    >
      <p className="p-5">The account</p>
    </ImpersonationBar>
  ),
};
