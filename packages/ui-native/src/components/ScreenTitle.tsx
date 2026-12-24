import { useContext, useState } from 'react';
import { useWindowDimensions, View } from 'react-native';
import { poster, useTheme } from '../theme';
import { InkContext } from './ink';
import { Jelly } from './Jelly';
import { posterFit } from './poster-fit';

/** Sizes of the boards, for a screen of 390 dp. */
const sizes = { xs: 56, sm: 76, md: 88, lg: 118, xl: 152 } as const;

/** Props of {@link ScreenTitle}. */
export interface ScreenTitleProps {
  children: string;
  /** `xl` is the answer of the home screen, `sm` a long name, `xs` the title of a detail screen. */
  size?: keyof typeof sizes;
  /** The ink of the surface when not set. */
  color?: string;
}

// Already huge: the system setting enlarges it less than the text.
const maxScale = 1.3;

/** The very large title of a screen. It is its first heading. */
export function ScreenTitle({ children, size = 'md', color }: ScreenTitleProps) {
  const { colors } = useTheme();
  const { width, fontScale } = useWindowDimensions();
  const surfaceInk = useContext(InkContext);
  // The room it really has, such as one pane of a tablet; the window until that is measured.
  const [room, setRoom] = useState<number>();
  // Narrow phones get a smaller poster, wide screens do not get a larger one, and a long word
  // makes it smaller instead of being cut in two.
  const pixels = posterFit(
    children,
    sizes[size] * Math.min(1, width / 390),
    room ?? width - 40,
    Math.min(fontScale, maxScale),
  );
  return (
    <View
      testID="screen-title"
      style={{ width: '100%' }}
      onLayout={({ nativeEvent }) => setRoom(nativeEvent.layout.width)}
    >
      <Jelly
        words={children}
        size={pixels}
        maxScale={maxScale}
        style={[poster(pixels), { color: color ?? surfaceInk ?? colors.ink }]}
        textProps={{ accessibilityRole: 'header', 'aria-level': 1 }}
      />
    </View>
  );
}
