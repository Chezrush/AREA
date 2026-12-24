import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Dimensions, Text } from 'react-native';
import { TwoPane } from './TwoPane';

describe('TwoPane', () => {
  const at = (width: number) =>
    Dimensions.set({ window: { width, height: 800, scale: 1, fontScale: 1 } });

  it('shows one pane at a time on a phone', async () => {
    at(390);
    await render(<TwoPane isDetailShown list={<Text>List</Text>} detail={<Text>Detail</Text>} />);
    expect(screen.getByText('Detail')).toBeOnTheScreen();
    expect(screen.queryByText('List')).toBeNull();
  });

  it('shows both on a tablet', async () => {
    at(1024);
    await render(<TwoPane isDetailShown list={<Text>List</Text>} detail={<Text>Detail</Text>} />);
    expect(screen.getByText('List')).toBeOnTheScreen();
    expect(screen.getByText('Detail')).toBeOnTheScreen();
  });
});
