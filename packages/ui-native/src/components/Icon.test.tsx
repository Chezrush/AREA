import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Bell } from 'lucide-react-native';
import { Icon } from './Icon';

describe('Icon', () => {
  it('is named when it carries the meaning alone', async () => {
    await render(<Icon icon={Bell} label="Notifications" />);
    expect(screen.getByRole('image', { name: 'Notifications' })).toBeOnTheScreen();
  });

  it('is hidden from assistive technologies without a label', async () => {
    await render(<Icon icon={Bell} />);
    expect(screen.queryByRole('image')).toBeNull();
  });
});
