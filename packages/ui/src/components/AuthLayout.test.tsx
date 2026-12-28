import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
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

  it('pauses the illustration from a named button beside the tagline', () => {
    const onToggle = vi.fn();
    render(
      <AuthLayout
        logo={null}
        title="Sign in"
        cardLabel="Sign in form"
        tagline="A mail leaves"
        motion={{ isPaused: false, pauseLabel: 'Pause', playLabel: 'Play', onToggle }}
      >
        Form
      </AuthLayout>,
    );
    fireEvent.click(screen.getByRole('button', { name: 'Pause' }));
    expect(onToggle).toHaveBeenCalledOnce();
  });

  it('gives its main part the id a skip link leads to', () => {
    render(
      <AuthLayout logo={null} title="Sign in" cardLabel="Form" mainId="main">
        Fields
      </AuthLayout>,
    );
    expect(screen.getByRole('main').id).toBe('main');
    expect(screen.getByRole('main').tabIndex).toBe(-1);
  });
});
