import type { Meta, StoryObj } from '@storybook/react-vite';
import { Logo } from '../components/Logo';
import { ProviderLogo, providerNames, providers } from '../components/ProviderLogo';

const meta: Meta = { title: 'Foundations' };

export default meta;

// Class names are written in full: Tailwind finds them by reading the source.
const colours = [
  ['bg-ground', 'ground'],
  ['bg-surface', 'surface'],
  ['bg-s2', 's2'],
  ['bg-ink', 'ink'],
  ['bg-ink-2', 'ink-2'],
  ['bg-line', 'line'],
  ['bg-edge', 'edge'],
  ['bg-off', 'off'],
  ['bg-accent', 'accent'],
  ['bg-accent-soft', 'accent-soft'],
  ['bg-danger', 'danger'],
  ['bg-danger-soft', 'danger-soft'],
  ['bg-success', 'success'],
  ['bg-success-soft', 'success-soft'],
  ['bg-warning', 'warning'],
  ['bg-warning-soft', 'warning-soft'],
  ['bg-mandarine', 'mandarine'],
  ['bg-curacao', 'curacao'],
  ['bg-litchi', 'litchi'],
  ['bg-pistache', 'pistache'],
  ['bg-grenadine', 'grenadine'],
  ['bg-orgeat', 'orgeat'],
  ['bg-cassis', 'cassis'],
] as const;

/** The colour roles of the current theme. */
export const Colours: StoryObj = {
  render: () => (
    <ul className="grid grid-cols-4 gap-4">
      {colours.map(([background, name]) => (
        <li key={name} className="rounded-card bg-surface p-3 type-caption">
          <div className={`h-7 rounded-chip border border-line ${background}`} />
          {name}
        </li>
      ))}
    </ul>
  ),
};

/** Text styles and poster titles. */
export const Typography: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <p className="poster-hero">Poster hero</p>
      <p className="poster-page">Poster page</p>
      <p className="poster-section">Poster section</p>
      <p className="poster-card">Poster card</p>
      <p className="type-title-2">Title 2</p>
      <p className="type-title-3">Title 3</p>
      <p className="type-body">Body text</p>
      <p className="type-body-strong">Strong body text</p>
      <p className="type-label">Label</p>
      <p className="type-caption text-ink-2">Caption</p>
    </div>
  ),
};

const radii = [
  'rounded-chip',
  'rounded-field',
  'rounded-card',
  'rounded-panel',
  'rounded-block',
  'rounded-full',
] as const;

/** Corner radii and the floating shadow. */
export const Shapes: StoryObj = {
  render: () => (
    <ul className="flex flex-wrap gap-5">
      {radii.map((radius) => (
        <li key={radius} className={`bg-surface p-6 shadow-float type-caption ${radius}`}>
          {radius}
        </li>
      ))}
    </ul>
  ),
};

/** The AREA logo and the official logos of the providers. */
export const Logos: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-6">
      <div className="flex items-end gap-6 rounded-card bg-surface p-5">
        <Logo size="lg" />
        <Logo variant="mark" size="lg" />
      </div>
      <ul className="grid grid-cols-4 gap-4">
        {providers.map((provider) => (
          <li
            key={provider}
            className="flex flex-col items-center gap-3 rounded-card bg-surface p-4 type-caption"
          >
            <ProviderLogo provider={provider} size="lg" />
            {providerNames[provider]}
          </li>
        ))}
      </ul>
    </div>
  ),
};
