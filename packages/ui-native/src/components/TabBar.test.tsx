import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Layers } from 'lucide-react-native';
import { Platform } from 'react-native';
import { TabBar } from './TabBar';

describe('TabBar', () => {
  const items = [
    { id: 'areas', label: 'My AREA', icon: Layers },
    { id: 'history', label: 'History', icon: Layers, count: 2 },
  ];

  for (const os of ['ios', 'android'] as const) {
    it(`marks the destination and reports the others on ${os}`, async () => {
      const platform = jest.replaceProperty(Platform, 'OS', os);
      const onChange = jest.fn();
      await render(<TabBar label="Main" items={items} selected="areas" onChange={onChange} />);
      expect(screen.getByRole('tab', { name: 'My AREA' })).toBeSelected();
      await fireEvent.press(screen.getByRole('tab', { name: 'History, 2' }));
      expect(onChange).toHaveBeenCalledWith('history');
      platform.restore();
    });
  }
});
