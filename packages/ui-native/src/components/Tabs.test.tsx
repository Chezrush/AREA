import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { Tabs } from './Tabs';

describe('Tabs', () => {
  const items = [
    { id: 'all', label: 'All', content: <Text>Everything</Text> },
    { id: 'reviews', label: 'Reviews', count: 2, content: <Text>Waiting</Text> },
  ];

  it('shows one view at a time and reports the change', async () => {
    const onChange = jest.fn();
    await render(<Tabs label="Filter" items={items} onChange={onChange} />);
    expect(screen.getByRole('tab', { name: 'All' })).toBeSelected();
    expect(screen.getByText('Everything')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('tab', { name: 'Reviews, 2' }));
    expect(onChange).toHaveBeenCalledWith('reviews');
    expect(screen.getByText('Waiting')).toBeOnTheScreen();
    expect(screen.queryByText('Everything')).toBeNull();
  });
});
