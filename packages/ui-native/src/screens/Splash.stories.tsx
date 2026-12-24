import { palette } from '@area/ui-tokens';
import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Splash } from '../components/Splash';
import { PhoneFrame, type PhonePlatform, screenParameters, useGo } from './frame';

/** The opening of the application, then where it leads. */
export function SplashScreen({
  platform,
  isShort = false,
}: {
  platform: PhonePlatform;
  isShort?: boolean;
}) {
  return (
    <PhoneFrame platform={platform} barColor={palette.cassis}>
      <Opening isShort={isShort} />
    </PhoneFrame>
  );
}

function Opening({ isShort }: { isShort: boolean }) {
  const go = useGo();
  // The first launch asks for the server, the next ones open the AREAs.
  return <Splash label="AREA" isShort={isShort} onDone={() => go(isShort ? 'home' : 'server')} />;
}

const meta = {
  title: 'Mobile/Screens/Splash',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <SplashScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <SplashScreen platform="android" /> };
export const ShortIos: StoryObj = { render: () => <SplashScreen platform="ios" isShort /> };
export const ShortAndroid: StoryObj = {
  render: () => <SplashScreen platform="android" isShort />,
};
