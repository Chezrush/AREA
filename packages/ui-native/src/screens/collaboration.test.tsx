import { describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import type { ReactElement } from 'react';
import * as live from './LiveFollow.stories';
import reviewDetail from './ReviewDetail.stories';
import reviews from './Reviews.stories';
import team from './Team.stories';
import * as widgets from './Widgets.stories';

jest.setTimeout(120_000);

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));

const story = (one: unknown) => (one as { render: () => ReactElement }).render();

const Reviews = reviews.component;
const ReviewDetail = reviewDetail.component;
const Team = team.component;

describe('the reviews, the team and what runs outside the application', () => {
  it('sends a review to the web', async () => {
    // The toast leaves a timer behind: faked, then dropped.
    jest.useFakeTimers();
    await render(<Reviews platform="ios" />);
    expect(screen.getByRole('header', { name: 'En attente · 2' })).toBeOnTheScreen();
    await fireEvent.press(
      screen.getAllByRole('button', { name: 'Répondre sur le web' })[0] as never,
    );
    expect(screen.getByText(/area\.example\.com\/reviews/)).toBeOnTheScreen();
    jest.clearAllTimers();
    jest.useRealTimers();
  });

  it('copies the link of a review', async () => {
    // The toast leaves a timer behind: faked, then dropped.
    jest.useFakeTimers();
    await render(<ReviewDetail platform="android" lang="en" />);
    await press('Copy the link');
    expect(screen.getByText('Link copied.')).toBeOnTheScreen();
    jest.clearAllTimers();
    jest.useRealTimers();
  });

  it('pauses an AREA of the team and changes space', async () => {
    await render(<Team platform="ios" />);
    const name = 'Activer Tri des issues';
    await fireEvent(screen.getByRole('switch', { name }), 'press');
    expect(screen.getByRole('switch', { name })).not.toBeChecked();
    await press('Studio Léa');
    await fireEvent.press(screen.getByRole('radio', { name: /Asso Ciné-club/ }));
    expect(screen.queryByRole('switch')).toBeNull();
    expect(screen.getByText(/Tu es Lecteur/)).toBeOnTheScreen();
  });

  it('joins the team from an invitation', async () => {
    await render(<Team platform="android" state="invitation" />);
    await press('Rejoindre Studio Léa');
    expect(screen.getByText(/Tu es Membre/)).toBeOnTheScreen();
  });

  it('pauses the AREA from its widget and reconnects a service', async () => {
    await render(story(widgets.SwitchIos));
    const toggles = () => screen.getAllByRole('switch', { name: 'Activer Tri des issues' });
    await fireEvent.press(toggles()[0] as never);
    expect(toggles()[1]).not.toBeChecked();
    await screen.unmount();
    await render(story(widgets.ReconnectAndroid));
    await fireEvent.press(screen.getAllByRole('button', { name: 'Reconnecter' })[0] as never);
    expect(screen.queryByRole('button', { name: 'Reconnecter' })).toBeNull();
  });

  it('follows a run to its end', async () => {
    await render(story(live.RunningIos));
    await press('Étape suivante');
    await press('Étape suivante');
    expect(screen.getByRole('button', { name: 'Recommencer' })).toBeOnTheScreen();
  });

  it('counts down to the next try', async () => {
    jest.useFakeTimers();
    await render(story(live.RetryAndroid));
    await act(() => jest.advanceTimersByTime(2000));
    expect(screen.getAllByText('Nouvel essai dans 0:40 · essai 2 sur 5').length).toBe(2);
    await fireEvent.press(screen.getAllByRole('button', { name: 'Ne plus suivre' })[0] as never);
    expect(screen.getByRole('button', { name: 'Suivre de nouveau' })).toBeOnTheScreen();
    jest.useRealTimers();
  });

  it('renders every board of the gallery', async () => {
    for (const [name, one] of Object.entries({ ...widgets, ...live })) {
      if (name === 'default') continue;
      await render(story(one));
      await screen.unmount();
    }
  });
});
