import { palette, space } from '@area/ui-tokens';
import { useContext } from 'react';
import { View } from 'react-native';
import Svg, { Path, Rect } from 'react-native-svg';
import { useTheme } from '../theme';
import { InkContext } from './ink';

const heights = { sm: 20, md: space['5'], lg: 40 } as const;
const appSides = { sm: 20, md: 38, lg: 52 } as const;

// The outlines of the handover (logo.svg and logo-a.svg).
const word =
  'M4 42L20 12.5M30.5 4V42M46.5 42V4H59.0A10.75 10.75 0 0 1 59.0 25.5H46.5M58.5 25.5L69.5 42M105.5 4H85.5V42H105.5M85.5 23H102.5M120.0 42L136.0 12.5M146.5 4V42';
const lean = 'M17 46.5L33.5 22.5';
const stem = 'M47 17.5V46.5';

/** Props of {@link Logo}. */
export interface LogoProps {
  /** The whole word, the "A" alone, or the icon of the application on its mandarine tile. */
  variant?: 'word' | 'mark' | 'app';
  size?: keyof typeof heights;
  /** The name of the product. */
  label?: string;
}

/** The AREA logo. It takes the colour of the text, except the leaning stroke of the mark. */
export function Logo({ variant = 'word', size = 'md', label = 'AREA' }: LogoProps) {
  const { colors } = useTheme();
  const ink = useContext(InkContext) ?? colors.ink;
  const height = variant === 'app' ? appSides[size] : heights[size];
  const isWord = variant === 'word';
  const stroke = {
    fill: 'none',
    strokeLinecap: 'round',
    strokeLinejoin: 'round',
    strokeWidth: isWord ? 8 : 11,
  } as const;
  return (
    <View
      accessible
      accessibilityRole="image"
      accessibilityLabel={label}
      style={{ alignSelf: 'flex-start' }}
    >
      <Svg
        height={height}
        width={isWord ? (height * 150.5) / 46 : height}
        viewBox={isWord ? '0 0 150.5 46' : '0 0 64 64'}
      >
        {variant === 'app' && <Rect width={64} height={64} rx={14.5} fill={palette.mandarine} />}
        {isWord ? (
          <Path {...stroke} stroke={ink} d={word} />
        ) : (
          <>
            {/* On its tile the icon keeps its colours in both themes. */}
            <Path
              {...stroke}
              stroke={variant === 'app' ? palette.orgeat : palette.mandarine}
              d={lean}
            />
            <Path {...stroke} stroke={variant === 'app' ? palette.cassis : ink} d={stem} />
          </>
        )}
      </Svg>
    </View>
  );
}
