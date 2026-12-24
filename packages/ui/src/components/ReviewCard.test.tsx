import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ReviewCard } from './ReviewCard';

afterEach(cleanup);

describe('ReviewCard', () => {
  it('is named by its title and gives the time left to assistive technologies', () => {
    render(
      <ReviewCard
        title="Release"
        mark={null}
        subtitle="Send an email"
        expiry={{ label: 'Expires in', remaining: '2 h', percent: 50, hint: 'Then refused' }}
        contentLabel="What leaves"
        actions={<button type="button">Approve</button>}
      >
        Content
      </ReviewCard>,
    );
    expect(screen.getByRole('article', { name: 'Release' })).toBeDefined();
    expect(screen.getByRole('meter', { name: 'Expires in' }).getAttribute('aria-valuetext')).toBe(
      '2 h',
    );
    expect(screen.getByRole('button', { name: 'Approve' })).toBeDefined();
  });
});
