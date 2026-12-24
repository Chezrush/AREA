import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { ArrowLeft } from 'lucide-react-native';
import { useMemo, useState } from 'react';
import { PanResponder, View } from 'react-native';
import { Icon } from '../components/Icon';
import { useTheme } from '../theme';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  phones,
  screenParameters,
  useCopy,
  useGo,
} from './frame';
import { Detail, HomeList } from './sample';

const copy = {
  fr: { edge: 'Glisser depuis le bord pour revenir' },
  en: { edge: 'Swipe from the edge to go back' },
};

/** How far the thumb goes before letting go returns. */
const enough = 80;

/** The predictive back gesture of Android: the screen shrinks and shows where it leads. */
export function ReturnScreen({
  platform,
  lang,
  startPull = 0,
}: {
  platform: PhonePlatform;
  lang?: Lang;
  /** 0 at rest, 1 with the gesture complete. */
  startPull?: number;
}) {
  return (
    <PhoneFrame platform={platform} {...(lang && { lang })}>
      <Gesture platform={platform} startPull={startPull} />
    </PhoneFrame>
  );
}

function Gesture({ platform, startPull }: { platform: PhonePlatform; startPull: number }) {
  const words = useCopy(copy);
  const go = useGo();
  const { colors } = useTheme();
  const [isDetail, setDetail] = useState(true);
  const [pull, setPull] = useState(startPull);
  const responder = useMemo(
    () =>
      PanResponder.create({
        onStartShouldSetPanResponder: () => true,
        onPanResponderMove: (_, { dx }) => setPull(Math.max(0, Math.min(dx / enough, 1))),
        onPanResponderRelease: (_, { dx }) => {
          setPull(0);
          if (dx >= enough) setDetail(false);
        },
        onPanResponderTerminationRequest: () => false,
        onPanResponderTerminate: () => setPull(0),
      }),
    [],
  );
  const home = (
    <PhoneScroll hasTabs={false}>
      <HomeList onOpen={() => setDetail(true)} />
    </PhoneScroll>
  );
  if (!isDetail) return home;
  const layer = { position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 } as const;
  return (
    <View
      style={[
        { flex: 1, backgroundColor: pull > 0 ? '#000000' : colors.ground },
        // A selection started by a drag would end the gesture in a browser.
        { userSelect: 'none' } as object,
      ]}
    >
      {pull > 0 && (
        <View
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
          style={[
            layer,
            {
              borderRadius: 30,
              overflow: 'hidden',
              opacity: 0.6,
              backgroundColor: colors.ground,
              transform: [{ scale: 0.94 }],
            },
          ]}
        >
          {home}
        </View>
      )}
      <View
        style={[
          layer,
          pull > 0 && {
            borderRadius: 32,
            overflow: 'hidden',
            transform: [{ translateX: 34 * pull }, { scale: 1 - 0.1 * pull }],
          },
        ]}
      >
        <Detail
          topInset={phones[platform].top}
          onBack={() => setDetail(false)}
          onFollow={() => go('live')}
        />
      </View>
      {/* The edge the gesture of the system starts from. */}
      <View
        {...responder.panHandlers}
        accessibilityLabel={words.edge}
        style={{ position: 'absolute', top: 120, bottom: 120, left: 0, width: 28, zIndex: 5 }}
      />
      {pull > 0 && (
        <View
          pointerEvents="none"
          style={{
            position: 'absolute',
            left: 10,
            top: '47%',
            width: 46,
            height: 46,
            borderRadius: 23,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: colors.s1,
            opacity: pull,
          }}
        >
          <Icon icon={ArrowLeft} />
        </View>
      )}
    </View>
  );
}

const meta = {
  title: 'Mobile/Screens/Return',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Android: StoryObj = { render: () => <ReturnScreen platform="android" /> };
export const GestureAndroid: StoryObj = {
  render: () => <ReturnScreen platform="android" startPull={1} />,
};
export const EnglishAndroid: StoryObj = {
  render: () => <ReturnScreen platform="android" lang="en" />,
};
