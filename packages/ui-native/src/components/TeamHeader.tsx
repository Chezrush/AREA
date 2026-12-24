import { Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Avatar, type AvatarProps, AvatarStack } from './Avatar';

type Color = NonNullable<AvatarProps['color']>;

/** Props of {@link TeamHeader}. */
export interface TeamHeaderProps {
  /** Two letters. */
  initials: string;
  color: Color;
  /** The first members. */
  members: readonly { initials: string; color: Color }[];
  /** How many people are in the team, in words. */
  countLabel?: string;
}

/** The face of a team above its name: its mark and some of its members. */
export function TeamHeader({ initials, color, members, countLabel }: TeamHeaderProps) {
  const { colors } = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 14 }}>
      <Avatar initials={initials} color={color} size="lg" shape="team" />
      {/* The stack keeps its own width at the start of a column; here it is centred. */}
      <View>
        <AvatarStack>
          {members.map((member, index) => (
            // Two people can have the same initials, and the list is never reordered.
            // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
            <Avatar key={index} initials={member.initials} color={member.color} size="sm" />
          ))}
        </AvatarStack>
      </View>
      {countLabel !== undefined && (
        <Text style={[text.label, { color: colors.ink2 }]}>{countLabel}</Text>
      )}
    </View>
  );
}
