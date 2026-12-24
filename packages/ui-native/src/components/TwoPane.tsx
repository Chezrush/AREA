import type { ReactNode } from 'react';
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
  const { width } = useWindowDimensions();
  if (width < wide) return <View style={{ flex: 1 }}>{isDetailShown ? detail : list}</View>;
  return (
    <View style={{ flex: 1, flexDirection: 'row' }}>
      <View style={{ width: listWidth, borderRightWidth: 1, borderRightColor: colors.line }}>
        {list}
      </View>
      <View style={{ flex: 1 }}>{detail}</View>
    </View>
  );
}
