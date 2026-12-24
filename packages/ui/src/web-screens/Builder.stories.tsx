import type { Meta, StoryObj } from '@storybook/react-vite';
import { BuilderScreen, type BuilderScreenProps } from './builder';
import type { Locale } from './builder-data';
import { blank } from './builder-model';
import { samples } from './builder-samples';

const meta: Meta = {
  title: 'Web/Screens/Builder',
  parameters: {
    layout: 'fullscreen',
    viewport: {
      options: {
        phone: { name: 'Phone 390', styles: { width: '390px', height: '844px' } },
        tablet: { name: 'Tablet 820', styles: { width: '820px', height: '1180px' } },
      },
    },
  },
  globals: { theme: 'system' },
};

export default meta;

type Sample = keyof ReturnType<typeof samples>;

/** A story of the builder, opened on one of the AREAs of the boards. */
function story(
  graph: Sample,
  {
    locale = 'fr',
    saved = graph,
    change,
    ...props
  }: Partial<Omit<BuilderScreenProps, 'graph' | 'saved' | 'locale'>> & {
    locale?: Locale;
    saved?: Sample | null;
    change?: (data: ReturnType<typeof samples>) => BuilderScreenProps['graph'];
  } = {},
): StoryObj {
  return {
    render: () => {
      const data = samples(locale);
      return (
        <BuilderScreen
          {...props}
          locale={locale}
          graph={change ? change(data) : data[graph]}
          saved={saved === null ? null : data[saved]}
        />
      );
    },
  };
}

/** A save was refused: the mail has no recipient. */
export const ToFix = story('incomplete', {
  saved: 'release',
  isTried: true,
  selected: 'gmail',
});
export const ToFixEnglish = story('incomplete', {
  locale: 'en',
  saved: 'release',
  isTried: true,
  selected: 'gmail',
});
export const Condition = story('short', { selected: 'condition' });
export const ServicePicker = story('noCondition', {
  selected: 'new',
  change: ({ noCondition }) => ({ ...noCondition, yes: [...noCondition.yes, blank('new')] }),
});
export const ReactionPicker = story('noCondition', {
  selected: 'new',
  search: 'message',
  change: ({ noCondition }) => ({
    ...noCondition,
    yes: [...noCondition.yes, { ...blank('new'), service: 'discord' }],
  }),
});
export const NotConnected = story('short', {
  selected: 'discord',
  connections: { discord: 'off' },
});
export const ToReconnect = story('noCondition', {
  selected: 'new',
  connections: { twitch: 'reconnect' },
  change: ({ noCondition }) => ({ ...noCondition, trigger: blank('new') }),
});
export const Long = story('long');
export const Simple = story('music', { isActive: false });
export const Empty = story('empty', { saved: null, isActive: false });
export const EmptyEnglish = story('empty', { locale: 'en', saved: null, isActive: false });
export const UnsavedChanges = story('release', {
  dialog: 'leave',
  change: ({ release }) => ({
    ...release,
    yes: release.yes.map((step) =>
      step.id === 'gmail'
        ? { ...step, values: { ...step.values, to: 'team@example.com' } }
        : step.id === 'calendar'
          ? { ...step, values: { ...step.values, start: 'Dans 1 heure' } }
          : step,
    ),
  }),
});
export const Running = story('release', { frozenStep: 4 });
export const ReadOnly = story('release', { isReadOnly: true, selected: 'gmail' });
export const Offline = story('release', { isOffline: true });
export const Loading = story('release', { isLoading: true });
export const PhoneSheet: StoryObj = {
  ...story('short', { selected: 'condition' }),
  globals: { viewport: { value: 'phone' } },
};
export const TabletSheet: StoryObj = {
  ...story('short', { selected: 'discord', connections: { discord: 'off' } }),
  globals: { viewport: { value: 'tablet' } },
};
