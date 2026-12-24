import type { Meta, StoryObj } from '@storybook/react-vite';
import { FlagDetail, type FlagDetailProps } from './flag-detail';
import { AdminFrame, screenMeta } from './frame';
import { RoleBanner } from './list-kit';
import { atWidth } from './screen-kit';

const screen = (props: FlagDetailProps = {}) => {
  const viewer = props.isReadOnly ? 'readonly' : 'admin';
  return (
    <AdminFrame current="flags" viewer={viewer}>
      {props.isReadOnly && <RoleBanner role={viewer} />}
      <FlagDetail {...props} />
    </AdminFrame>
  );
};

const meta = { title: 'Back-office/Screens/Flag', ...screenMeta } satisfies Meta;
export default meta;
type Story = StoryObj;

export const Default: Story = { render: () => screen() };
export const KillConfirmation: Story = { render: () => screen({ initialDialog: 'kill' }) };
export const ExtendConfirmation: Story = { render: () => screen({ initialDialog: 'extend' }) };
export const ReadOnly: Story = { render: () => screen({ isReadOnly: true }) };
export const Phone390: Story = { ...atWidth('phone390'), render: () => screen() };
