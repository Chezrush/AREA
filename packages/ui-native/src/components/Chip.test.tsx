import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Chip } from './Chip';

describe('Chip', () => {
  it('removes itself with its named button', async () => {
    const onRemove = jest.fn();
    await render(<Chip label="release" onRemove={onRemove} removeLabel="Remove release" />);
    await fireEvent.press(screen.getByRole('button', { name: 'Remove release' }));
    expect(onRemove).toHaveBeenCalled();
  });

  it('has no button otherwise', async () => {
    await render(<Chip label="release" tone="curacao" />);
    expect(screen.getByText('release')).toBeOnTheScreen();
    expect(screen.queryByRole('button')).toBeNull();
  });
});
