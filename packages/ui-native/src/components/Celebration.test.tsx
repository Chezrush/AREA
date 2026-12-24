import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { Celebration } from './Celebration';

describe('Celebration', () => {
  it('announces the end of the run', async () => {
    await render(
      <Celebration title="Done." description="All steps passed." actions={<Text>Open</Text>} />,
    );
    expect(screen.getByRole('header', { name: 'Done.' })).toBeOnTheScreen();
    expect(screen.getByText('All steps passed.')).toBeOnTheScreen();
    expect(screen.getByText('Open')).toBeOnTheScreen();
  });
});
