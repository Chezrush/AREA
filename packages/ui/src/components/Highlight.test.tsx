import { cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { Highlight } from './Highlight';

afterEach(cleanup);

const marks = (text: string, query: string) => {
  const { container } = render(<Highlight text={text} query={query} />);
  expect(container.textContent).toBe(text);
  return [...container.querySelectorAll('mark')].map((mark) => mark.textContent);
};

describe('Highlight', () => {
  it('marks every occurrence, whatever its case', () => {
    expect(marks('Message a message', 'message')).toEqual(['Message', 'message']);
  });

  it('marks nothing for an empty search, and takes signs as text', () => {
    expect(marks('a.b', ' ')).toEqual([]);
    cleanup();
    expect(marks('a.b axb', 'a.b')).toEqual(['a.b']);
  });
});
