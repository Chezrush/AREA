import { space } from '@area/ui-tokens';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';
import { poster, text, useTheme } from '../theme';
import { BareContext } from './ink';

/** Props of {@link RunList}. */
export interface RunListProps {
  /** Such as the day of the runs. Without it the list is named by `label`. */
  title?: string;
  /** Names a list without a title. */
  label?: string;
  /** RunRow elements. */
  children: ReactNode;
}

/** The runs of one day, one line each. */
export function RunList({ title, label, children }: RunListProps) {
  const { colors } = useTheme();
  return (
    <View style={{ gap: space['1'] }}>
      {title !== undefined && (
        <Text
          accessibilityRole="header"
          aria-level={2}
          style={[poster(29), { paddingHorizontal: space['1'], color: colors.ink2 }]}
        >
          {title}
        </Text>
      )}
      <View accessibilityRole="list" accessibilityLabel={label ?? title}>
        {children}
      </View>
    </View>
  );
}

/** Props of {@link RunRow}. */
export interface RunRowProps {
  title: string;
  /** Such as what started the run. */
  subtitle?: string;
  /** Such as the hour of a run, written as a poster. */
  time?: string;
  /** A StatusBadge. A success is written bare. */
  status?: ReactNode;
  /** Under the status, such as the duration. */
  detail?: string;
  /** At the end: the ServiceDrop of the step it is at. */
  mark?: ReactNode;
  /** Opens the run. */
  onPress?: () => void;
}

/** One line of a {@link RunList}. */
export function RunRow({ title, subtitle, time, status, detail, mark, onPress }: RunRowProps) {
  const { colors } = useTheme();
  const content = (
    <>
      {time !== undefined && (
        <Text
          maxFontSizeMultiplier={1.3}
          style={[poster(32), { minWidth: 72, fontVariant: ['tabular-nums'], color: colors.ink }]}
        >
          {time}
        </Text>
      )}
      <View style={{ flex: 1, minWidth: 0, gap: 3 }}>
        <Text style={[text.bodyStrong, { color: colors.ink }]}>{title}</Text>
        {subtitle !== undefined && (
          <Text style={[text.label, { fontSize: 14, color: colors.ink2 }]}>{subtitle}</Text>
        )}
        {status !== undefined && (
          <BareContext.Provider value="ok">
            <View style={{ marginTop: 2 }}>{status}</View>
          </BareContext.Provider>
        )}
        {detail !== undefined && (
          <Text style={[text.caption, { color: colors.ink2 }]}>{detail}</Text>
        )}
      </View>
      {mark}
    </>
  );
  const row = {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
    minHeight: 76,
    paddingVertical: space['3'],
    paddingHorizontal: space['1'],
  } as const;
  return (
    <View style={{ borderBottomWidth: 1, borderBottomColor: colors.line }}>
      {onPress ? (
        // No name of its own: screen readers read everything written in the row, state included.
        <Pressable
          accessibilityRole="button"
          onPress={onPress}
          style={({ pressed }) => [row, pressed && { backgroundColor: colors.s2 }]}
        >
          {content}
        </Pressable>
      ) : (
        <View accessible style={row}>
          {content}
        </View>
      )}
    </View>
  );
}
