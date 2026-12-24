import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { AccessibilityInfo, Text } from 'react-native';
import { Sheet } from './Sheet';

describe('Sheet', () => {
  it('closes with its named handle', async () => {
    const onOpenChange = jest.fn();
    await render(
      <Sheet isOpen onOpenChange={onOpenChange} title="Spaces" closeLabel="Close">
        <Text>Content</Text>
      </Sheet>,
    );
    expect(screen.getByRole('header', { name: 'Spaces' })).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Close' }));
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it('shows a header in place of the title', async () => {
    await render(
      <Sheet
        isOpen
        onOpenChange={() => {}}
        title="Discord"
        closeLabel="Close"
        header={<Text>Custom</Text>}
      >
        <Text>Content</Text>
      </Sheet>,
    );
    expect(screen.getByText('Custom')).toBeOnTheScreen();
    expect(screen.queryByText('Discord')).toBeNull();
  });

  it('announces its name on iOS', async () => {
    const announce = jest.spyOn(AccessibilityInfo, 'announceForAccessibility');
    await render(
      <Sheet isOpen onOpenChange={() => {}} title="Discord" closeLabel="Close" header={null}>
        <Text>Content</Text>
      </Sheet>,
    );
    expect(announce).toHaveBeenCalledWith('Discord');
    announce.mockRestore();
  });
});
