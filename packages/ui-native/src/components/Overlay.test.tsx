import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { ContainedOverlays } from './Overlay';
import { Sheet } from './Sheet';

const sheet = (isOpen: boolean, onOpenChange: (isOpen: boolean) => void) => (
  <ContainedOverlays>
    <Sheet isOpen={isOpen} onOpenChange={onOpenChange} title="Spaces" closeLabel="Close">
      <Text>Content</Text>
    </Sheet>
  </ContainedOverlays>
);

describe('ContainedOverlays', () => {
  it('shows an open panel in place and nothing when closed', async () => {
    const onOpenChange = jest.fn();
    const view = await render(sheet(false, onOpenChange));
    expect(screen.queryByText('Content')).toBeNull();
    await view.rerender(sheet(true, onOpenChange));
    expect(screen.getByText('Content')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Close' }));
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });
});
