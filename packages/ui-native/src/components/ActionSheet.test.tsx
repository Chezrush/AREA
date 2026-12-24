import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { AccessibilityInfo, Platform } from 'react-native';
import { ActionSheet } from './ActionSheet';

describe('ActionSheet', () => {
  for (const os of ['ios', 'android'] as const) {
    it(`closes then runs the answer on ${os}`, async () => {
      const platform = jest.replaceProperty(Platform, 'OS', os);
      const onPress = jest.fn();
      const onOpenChange = jest.fn();
      await render(
        <ActionSheet
          isOpen
          onOpenChange={onOpenChange}
          title="Sign out?"
          message="Your AREA keep running."
          actions={[{ id: 'out', label: 'Sign out', isDanger: true, onPress }]}
          cancelLabel="Cancel"
        />,
      );
      expect(screen.getByText('Your AREA keep running.')).toBeOnTheScreen();
      await fireEvent.press(screen.getByRole('button', { name: 'Sign out' }));
      expect(onOpenChange).toHaveBeenCalledWith(false);
      expect(onPress).toHaveBeenCalledTimes(1);
      await fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
      expect(onPress).toHaveBeenCalledTimes(1);
      platform.restore();
    });
  }

  it('announces its question on iOS, where it is not written', async () => {
    const announce = jest.spyOn(AccessibilityInfo, 'announceForAccessibility');
    await render(
      <ActionSheet
        isOpen
        onOpenChange={() => {}}
        title="Sign out?"
        message="Your AREA keep running."
        actions={[]}
        cancelLabel="Cancel"
      />,
    );
    expect(announce).toHaveBeenCalledWith('Sign out?');
    announce.mockRestore();
  });
});
