import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { EmptyState } from './EmptyState';

describe('EmptyState', () => {
  it('says what is missing, what to do and offers it', async () => {
    await render(<EmptyState title="No AREA" body="Create one." action={<Text>Go</Text>} />);
    expect(screen.getByRole('header', { name: 'No AREA' })).toBeOnTheScreen();
    expect(screen.getByText('Create one.')).toBeOnTheScreen();
    expect(screen.getByText('Go')).toBeOnTheScreen();
  });
});
