import { afterEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import type { ComponentType } from 'react';
import * as detail from './AreaDetail.stories';
import { resetSession } from './area-sample';
import * as history from './History.stories';
import * as home from './Home.stories';
import * as profile from './Profile.stories';
import * as run from './Run.stories';
import * as template from './Template.stories';

jest.setTimeout(120_000);
afterEach(() => resetSession());

/** Renders a story as Storybook would, from the component and the arguments of its file. */
async function open<P extends object>(
  file: { default: { component: ComponentType<P> } },
  story: { args?: Partial<P> },
) {
  const Screen = file.default.component;
  await render(<Screen {...(story.args as P)} />);
}

const wait = (ms: number) => act(() => jest.advanceTimersByTimeAsync(ms));

describe('screens of the AREAs', () => {
  it('pauses an AREA from the home screen', async () => {
    await open(home, home.Ios);
    const control = screen.getByRole('switch', { name: 'Activer Tri des issues' });
    expect(control).toBeChecked();
    await fireEvent.press(control);
    expect(control).not.toBeChecked();
  });

  it('reconnects Twitch from the screen that asks for it', async () => {
    jest.useFakeTimers();
    await open(home, home.AttentionIos);
    await fireEvent.press(screen.getByRole('button', { name: 'Reconnecter Twitch' }));
    await wait(1600);
    expect(screen.getByText('Twitch est reconnecté.')).toBeOnTheScreen();
    jest.useRealTimers();
  });

  it('gets the connection back on a retry', async () => {
    jest.useFakeTimers();
    await open(home, home.OfflineIos);
    await fireEvent.press(screen.getByRole('button', { name: 'Réessayer' }));
    await wait(1300);
    expect(screen.queryByText('Pas de connexion')).toBeNull();
    jest.useRealTimers();
  });

  it('pauses an AREA from its detail screen', async () => {
    await open(detail, detail.Ios);
    await fireEvent.press(
      screen.getByRole('switch', { name: 'Activer Publication d’une\u00a0release' }),
    );
    expect(screen.getByText('En pause')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: /Suivre en direct/ })).toBeNull();
  });

  it('copies the link of a template', async () => {
    // The toast leaves a timer behind: faked, then dropped.
    jest.useFakeTimers();
    await open(template, template.EnglishIos);
    await fireEvent.press(screen.getByRole('button', { name: 'Copy the link' }));
    expect(screen.getByText('Link copied.')).toBeOnTheScreen();
    jest.clearAllTimers();
    jest.useRealTimers();
  });

  it('unfolds the technical detail of a failed run', async () => {
    await open(run, run.FailedIos);
    await fireEvent.press(screen.getByRole('button', { name: 'Détail technique' }));
    expect(screen.getByText('invalid_token')).toBeOnTheScreen();
  });

  it('filters the history', async () => {
    await open(history, history.Ios);
    await fireEvent.press(screen.getByRole('tab', { name: 'Échecs' }));
    expect(screen.getByText('20:15')).toBeOnTheScreen();
    expect(screen.queryByText('14:20')).toBeNull();
  });

  it('asks before signing out', async () => {
    await open(profile, profile.Ios);
    await fireEvent.press(screen.getByRole('button', { name: /^Se déconnecter/ }));
    expect(
      screen.getByText(/continuent de tourner sur le serveur/, { includeHiddenElements: true }),
    ).toBeOnTheScreen();
  });
});
