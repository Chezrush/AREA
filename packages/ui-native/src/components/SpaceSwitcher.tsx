import { radius } from '@area/ui-tokens';
import { Check, ChevronsUpDown, Monitor } from 'lucide-react-native';
import { useState } from 'react';
import {
  Animated,
  Platform,
  Pressable,
  type StyleProp,
  Text,
  View,
  type ViewStyle,
} from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Avatar, type AvatarProps } from './Avatar';
import { Icon } from './Icon';
import { usePress } from './press';
import { Sheet } from './Sheet';

/** A space: the personal one or a team. */
export interface Space {
  id: string;
  name: string;
  /** Such as the role and the number of AREA. */
  detail: string;
  initials: string;
  color: NonNullable<AvatarProps['color']>;
  kind: 'person' | 'team';
}

/** Props of {@link SpaceSwitcher}. */
export interface SpaceSwitcherProps {
  /** Title of the sheet, also the hint of the button. */
  title: string;
  closeLabel: string;
  /** The spaces, by section. */
  sections: readonly { title: string; spaces: readonly Space[] }[];
  selected: string;
  onChange: (id: string) => void;
  /** Under the list, such as where teams are created. */
  note?: string;
  /** Starts with the sheet open, such as when another screen sends here to change space. */
  defaultOpen?: boolean;
  /** Places the button; the sheet still covers the parent of the switcher. */
  style?: StyleProp<ViewStyle>;
}

/** The space in use, and the way to another one. */
export function SpaceSwitcher({
  title,
  closeLabel,
  sections,
  selected,
  onChange,
  note,
  defaultOpen = false,
  style,
}: SpaceSwitcherProps) {
  const { colors } = useTheme();
  const press = usePress();
  const [isOpen, setOpen] = useState(defaultOpen);
  const current = sections
    .flatMap((section) => section.spaces)
    .find((space) => space.id === selected);
  return (
    <>
      <Animated.View style={[press.style, { alignSelf: 'flex-start' }, style]}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={current?.name ?? title}
          accessibilityHint={title}
          accessibilityState={{ expanded: isOpen }}
          onPress={() => setOpen(true)}
          onPressIn={press.onPressIn}
          onPressOut={press.onPressOut}
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            gap: 8,
            minHeight: touchTarget,
            paddingLeft: 8,
            paddingRight: 12,
            borderRadius: Platform.OS === 'android' ? 12 : radius.full,
            backgroundColor: colors.s1,
          }}
        >
          {current && (
            <Avatar
              initials={current.initials}
              color={current.color}
              shape={current.kind}
              size="sm"
            />
          )}
          <Text style={{ fontSize: 15, fontWeight: '700', color: colors.ink }}>
            {current?.name ?? title}
          </Text>
          <Icon icon={ChevronsUpDown} size="sm" />
        </Pressable>
      </Animated.View>
      <Sheet isOpen={isOpen} onOpenChange={setOpen} title={title} closeLabel={closeLabel}>
        {sections.map((section) => (
          <View key={section.title} style={{ gap: 10, paddingTop: 10 }}>
            <Text
              accessibilityRole="header"
              style={{ marginHorizontal: 6, fontSize: 14, fontWeight: '600', color: colors.ink2 }}
            >
              {section.title}
            </Text>
            {section.spaces.map((space) => {
              const isSelected = space.id === selected;
              return (
                <Pressable
                  key={space.id}
                  accessibilityRole="radio"
                  accessibilityLabel={`${space.name}, ${space.detail}`}
                  accessibilityState={{ checked: isSelected }}
                  onPress={() => {
                    setOpen(false);
                    onChange(space.id);
                  }}
                  style={({ pressed }) => ({
                    flexDirection: 'row',
                    alignItems: 'center',
                    gap: 12,
                    minHeight: 60,
                    paddingHorizontal: 12,
                    paddingVertical: 8,
                    borderRadius: 20,
                    backgroundColor: isSelected || pressed ? colors.s2 : 'transparent',
                  })}
                >
                  <Avatar initials={space.initials} color={space.color} shape={space.kind} />
                  <View style={{ flex: 1 }}>
                    <Text style={{ fontSize: 17, fontWeight: '600', color: colors.ink }}>
                      {space.name}
                    </Text>
                    <Text style={[text.label, { fontSize: 14, color: colors.ink2 }]}>
                      {space.detail}
                    </Text>
                  </View>
                  {isSelected && <Icon icon={Check} />}
                </Pressable>
              );
            })}
          </View>
        ))}
        {note !== undefined && (
          <View style={{ flexDirection: 'row', gap: 10, marginHorizontal: 6 }}>
            <Icon icon={Monitor} size="sm" color={colors.ink2} />
            <Text style={[text.label, { flex: 1, color: colors.ink2 }]}>{note}</Text>
          </View>
        )}
      </Sheet>
    </>
  );
}
