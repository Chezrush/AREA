import type { Meta, StoryObj } from '@storybook/react-vite';
import { NotificationPreview } from './NotificationPreview';

const meta: Meta = { title: 'Data/NotificationPreview' };

export default meta;

const message = {
  appName: 'AREA',
  time: 'now',
  title: 'Twitch: reconnect your account',
  body: 'Twitch withdrew the access of AREA. Your Twitch AREA are paused.',
};

export const BothSystems: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <NotificationPreview platform="ios" caption="iOS · lock screen" {...message} />
      <NotificationPreview platform="android" caption="Android · notification shade" {...message} />
    </div>
  ),
};
