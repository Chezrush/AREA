import { LoaderCircle } from 'lucide-react-native';
import { Animated, View } from 'react-native';
import { Icon, type IconProps } from './Icon';
import { useSpin } from './spin';

/** Props of {@link Spinner}. */
export interface SpinnerProps {
  /** What is being waited for, announced to assistive technologies. */
  label: string;
  size?: IconProps['size'];
  /** The ink of the theme when not set. */
  color?: string;
}

/** A wait of unknown length. It stops turning when motion is reduced. */
export function Spinner({ label, size = 'md', color }: SpinnerProps) {
  const spin = useSpin(true);
  return (
    <View accessible accessibilityRole="progressbar" accessibilityLabel={label}>
      {/* Shrunk to the icon, so that it turns around its own centre. */}
      <Animated.View style={[spin, { alignSelf: 'center' }]}>
        <Icon icon={LoaderCircle} size={size} {...(color !== undefined && { color })} />
      </Animated.View>
    </View>
  );
}
