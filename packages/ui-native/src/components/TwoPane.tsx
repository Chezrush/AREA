import { type ReactNode, useState } from 'react';
import { useWindowDimensions, View } from 'react-native';
import { useTheme } from '../theme';

/** Width from which a tablet shows the list and the detail side by side. */
const wide = 700;
const listWidth = 360;

/** Props of {@link TwoPane}. */
export interface TwoPaneProps {
  list: ReactNode;
  detail: ReactNode;
  /** Which one a phone or a folded screen shows. */
  isDetailShown: boolean;
}

/** A list and the detail of one of its items: one at a time, both on a wide screen. */
export function TwoPane({ list, detail, isDetailShown }: TwoPaneProps) {
  const { colors } = useTheme();
  const { width: windowWidth } = useWindowDimensions();
  // The room it really has, such as a split screen; the window until that is measured.
  const [room, setRoom] = useState<number>();
  const isWide = (room ?? windowWidth) >= wide;
  return (
    <View
      testID="two-pane"
      style={{ flex: 1, flexDirection: 'row' }}
      onLayout={({ nativeEvent }) => setRoom(nativeEvent.layout.width)}
    >
      {isWide && (
        <View style={{ width: listWidth, borderRightWidth: 1, borderRightColor: colors.line }}>
          {list}
        </View>
      )}
      <View style={{ flex: 1 }}>{isWide || isDetailShown ? detail : list}</View>
    </View>
  );
}
