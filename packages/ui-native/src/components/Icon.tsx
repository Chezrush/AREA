import type { LucideIcon } from 'lucide-react-native';
import { useContext } from 'react';
import { View } from 'react-native';
import { useTheme } from '../theme';
import { InkContext } from './ink';

const sizes = { sm: 16, md: 20, lg: 24 } as const;

/** Props of {@link Icon}. */
export interface IconProps {
  /** A Lucide icon, the only icon family of the product. */
  icon: LucideIcon;
  size?: keyof typeof sizes;
  /** The ink of the surface or of the theme when not set. */
  color?: string;
  /** Read by assistive technologies. Without it the icon is decorative and hidden from them. */
  label?: string;
}

/** An icon. Without a label, the control or the text next to it carries the meaning. */
export function Icon({ icon: Glyph, size = 'md', color, label }: IconProps) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const glyph = (
    <Glyph
      size={sizes[size]}
      color={color ?? surfaceInk ?? colors.ink}
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
    />
  );
  if (label === undefined) return glyph;
  return (
    <View accessible accessibilityRole="image" accessibilityLabel={label}>
      {glyph}
    </View>
  );
}
