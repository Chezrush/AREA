import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { AuthLayout, AuthSeparator } from './AuthLayout';

afterEach(cleanup);

describe('AuthLayout', () => {
  it('has a main region, a title and a named card', () => {
    render(
      <AuthLayout logo={null} title="Sign in" cardLabel="Sign in form">
        <AuthSeparator label="or" />
      </AuthLayout>,
    );
    expect(screen.getByRole('main')).toBeDefined();
    expect(screen.getByRole('heading', { level: 1 }).textContent).toContain('Sign in');
    expect(screen.getByRole('region', { name: 'Sign in form' }).textContent).toBe('or');
  });

  it('can show the card alone', () => {
    render(
      <AuthLayout isCentered logo={null} cardLabel="Invitation">
        Join
      </AuthLayout>,
    );
    expect(screen.queryByRole('heading')).toBeNull();
    expect(screen.getByRole('region', { name: 'Invitation' })).toBeDefined();
  });

  it('frames the signed-out pages of the back-office', () => {
    render(
      <AuthLayout
        isCentered
        logo={null}
        cardLabel="Verification"
        admin={{
          brandTag: 'Admin',
          environment: { env: 'staging', label: 'Staging' },
          title: 'Verification',
          back: { href: '/sign-in', label: 'camille@example.com' },
          footer: 'Team only',
        }}
      >
        code
      </AuthLayout>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Verification' })).toBeDefined();
    expect(screen.getByRole('link', { name: 'camille@example.com' })).toBeDefined();
    expect(screen.getByText('Staging')).toBeDefined();
    expect(screen.getByText('Team only')).toBeDefined();
  });
});
