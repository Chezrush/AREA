import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Skeleton } from './Skeleton';

describe('Skeleton', () => {
  it('is hidden from assistive technologies', async () => {
    await render(<Skeleton height="item" rows={2} />);
    expect(screen.queryByTestId('skeleton')).toBeNull();
    expect(screen.getByTestId('skeleton', { includeHiddenElements: true })).toBeTruthy();
  });
});
