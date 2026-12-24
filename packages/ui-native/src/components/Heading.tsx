import { posterSize } from '@area/ui-tokens';
import { type ReactNode, useContext } from 'react';
import { Text, useWindowDimensions } from 'react-native';
import { poster, text, useTheme } from '../theme';
import { InkContext } from './ink';

type Size = 'hero' | 'page' | 'banner' | 'section' | 'card' | 'title' | 'subtitle';
type Level = 1 | 2 | 3 | 4 | 5 | 6;

const sizeByLevel: Record<Level, Size> = {
  1: 'page',
  2: 'section',
  3: 'title',
  4: 'subtitle',
  5: 'subtitle',
  6: 'subtitle',
};

/** Below this width the posters follow the width of the window. */
const narrow = 640;

const clamp = (min: number, value: number, max: number) => Math.min(max, Math.max(min, value));

function posterPixels(size: 'hero' | 'page' | 'banner' | 'section' | 'card', width: number) {
  if (size === 'card') return posterSize.card.size;
  if (size === 'hero' || size === 'page') {
    return width < narrow ? clamp(40, width * 0.13, 70.4) : posterSize[size].size;
  }
  if (width < narrow) return clamp(28, width * 0.086, 40);
  return size === 'banner' ? clamp(48, width * 0.06, 80) : posterSize.section.size;
}

/** Props of {@link Heading}. */
export interface HeadingProps {
  children: ReactNode;
  /** Place in the outline of the screen. */
  level: Level;
  /** Look, when it must differ from the one of the level. */
  size?: Size;
}

/** A title. The level gives the structure, the size only the look. */
export function Heading({ children, level, size = sizeByLevel[level] }: HeadingProps) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const { width } = useWindowDimensions();
  const look =
    size === 'title'
      ? text.title2
      : size === 'subtitle'
        ? text.title3
        : poster(posterPixels(size, width));
  return (
    <Text
      accessibilityRole="header"
      aria-level={level}
      style={[look, { color: surfaceInk ?? colors.ink }]}
    >
      {children}
    </Text>
  );
}
