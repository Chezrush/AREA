import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Heading } from './Heading';

const todayText = 'Today';

describe('Heading', () => {
  it('is a header', async () => {
    await render(<Heading level={2}>{todayText}</Heading>);
    expect(screen.getByRole('header', { name: 'Today' })).toBeOnTheScreen();
  });
});
