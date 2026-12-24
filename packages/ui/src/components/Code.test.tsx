import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Code } from './Code';

afterEach(cleanup);

describe('Code', () => {
  it('writes the identifier as code', () => {
    render(<Code>adm-a20c4</Code>);
    expect(screen.getByText('adm-a20c4').tagName).toBe('CODE');
  });
});
