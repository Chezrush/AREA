import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Text } from './Text';

afterEach(cleanup);

describe('Text', () => {
  it('is a paragraph unless another element is asked', () => {
    render(
      <>
        <Text>One</Text>
        <Text as="span">Two</Text>
      </>,
    );
    expect(screen.getByText('One').tagName).toBe('P');
    expect(screen.getByText('Two').tagName).toBe('SPAN');
  });
});
