import { palette, radius, space } from '@area/ui-tokens';
import { Children, isValidElement, type ReactNode } from 'react';
import { Image, Text, View } from 'react-native';
import { useTheme } from '../theme';

const sizes = {
  sm: { box: 26, font: 10, team: radius.chip },
  md: { box: 36, font: 13, team: radius.chip },
  lg: { box: 52, font: 21, team: radius.field },
  xl: { box: 84, font: 30, team: radius.card },
} as const;

/** Props of {@link Avatar}. */
export interface AvatarProps {
  /** Shown when there is no image. */
  initials: string;
  src?: string;
  /** Names the avatar. Leave it out when the name is written next to it. */
  label?: string;
  color?: 'mandarine' | 'curacao' | 'litchi' | 'pistache' | 'grenadine' | 'orgeat' | 'cassis';
  size?: keyof typeof sizes;
  shape?: 'person' | 'team';
}

/** A person or a team, as a picture or initials. */
export function Avatar({
  initials,
  src,
  label,
  color = 'mandarine',
  size = 'md',
  shape = 'person',
}: AvatarProps) {
  const { box, font, team } = sizes[size];
  return (
    <View
      {...(label === undefined
        ? {
            accessibilityElementsHidden: true,
            importantForAccessibility: 'no-hide-descendants' as const,
          }
        : { accessible: true, accessibilityRole: 'image' as const, accessibilityLabel: label })}
      style={{
        width: box,
        height: box,
        borderRadius: shape === 'person' ? radius.full : team,
        backgroundColor: palette[color],
        alignItems: 'center',
        justifyContent: 'center',
        overflow: 'hidden',
      }}
    >
      {src === undefined ? (
        <Text
          allowFontScaling={false}
          style={{
            color: color === 'cassis' ? palette.orgeat : palette.cassis,
            fontSize: font,
            fontWeight: '700',
          }}
        >
          {initials}
        </Text>
      ) : (
        <Image source={{ uri: src }} style={{ width: box, height: box }} />
      )}
    </View>
  );
}

/** Several avatars that overlap, for the members of a team. */
export function AvatarStack({ children }: { children: ReactNode }) {
  const { colors } = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignSelf: 'flex-start' }}>
      {Children.toArray(children)
        .filter(isValidElement)
        .map((child, index) => (
          // The ring of the ground separates an avatar from the one under it.
          <View
            key={child.key}
            style={{
              marginLeft: index === 0 ? 0 : -space['3'],
              borderWidth: 3,
              borderColor: colors.ground,
              borderRadius: radius.full,
            }}
          >
            {child}
          </View>
        ))}
    </View>
  );
}
