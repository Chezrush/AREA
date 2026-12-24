import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import type { ThemeChoice } from '../theme/ThemeProvider';
import { ThemePicker } from './ThemePicker';

const meta: Meta = { title: 'Forms/ThemePicker' };

export default meta;

function Demo() {
  const [theme, setTheme] = useState<ThemeChoice>('system');
  return (
    <ThemePicker
      label="Theme"
      labels={{ system: 'System', light: 'Light', dark: 'Dark' }}
      hint="“System” follows the setting of your computer or phone."
      value={theme}
      onChange={setTheme}
    />
  );
}

export const Default: StoryObj = { render: () => <Demo /> };
