import type { Meta, StoryObj } from '@storybook/react-vite';
import { AuthLayout, AuthSeparator } from './AuthLayout';
import { Button } from './Button';
import { FlowChain } from './FlowChain';
import { Logo } from './Logo';
import { PasswordStrength } from './PasswordStrength';
import { ProviderButton } from './ProviderButton';
import { TextField } from './TextField';

const meta: Meta = { title: 'Layout/AuthLayout' };

export default meta;

export const SignIn: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => (
    <AuthLayout
      logo={<Logo />}
      title="Sign in"
      tagline="An email leaves for the testers"
      cardLabel="Sign in"
      illustration={
        <FlowChain
          size="xl"
          tone="mandarine"
          steps={[
            { id: 'gh', mark: 'Gh', name: 'GitHub' },
            { id: 'di', mark: 'Di', name: 'Discord' },
            { id: 'gm', mark: 'Gm', name: 'Gmail' },
          ]}
          summary="A release on GitHub sends a message on Discord and an email"
          activeIndex={2}
        />
      }
    >
      <div className="flex flex-col gap-4">
        <ProviderButton mark="Go" label="Continue with Google" onPress={() => {}} />
        <AuthSeparator label="or with your email" />
        <TextField label="Email" defaultValue="lea@example.com" />
        <TextField label="Password" type="password" />
        <PasswordStrength label="Password strength" score={3} message="Strong." />
        <Button isFullWidth label="Sign in" />
      </div>
    </AuthLayout>
  ),
};

export const Invitation: StoryObj = {
  parameters: { layout: 'fullscreen' },
  render: () => (
    <AuthLayout isCentered logo={<Logo />} cardLabel="Invitation">
      <Button isFullWidth label="Join Studio Léa" />
    </AuthLayout>
  ),
};
