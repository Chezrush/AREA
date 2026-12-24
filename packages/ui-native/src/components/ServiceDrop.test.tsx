import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { ServiceDrop } from './ServiceDrop';

describe('ServiceDrop', () => {
  it('is hidden from assistive technologies', async () => {
    await render(<ServiceDrop mark="Gh" color="curacao" />);
    expect(screen.queryByText('Gh')).toBeNull();
    expect(screen.getByText('Gh', { includeHiddenElements: true })).toBeOnTheScreen();
  });
});
