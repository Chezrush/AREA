import { ChevronRight } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Platform, Pressable, Text, View } from 'react-native';
import { poster, text, useTheme } from '../theme';
import { Icon } from './Icon';

/** One step of a {@link StepList}. */
export interface ListStep {
  id: string;
  title: string;
  /** Such as the service. */
  subtitle?: string;
  /** A ServiceDrop of size "sm". */
  mark?: ReactNode;
  /** A StatusBadge. */
  status?: ReactNode;
  /** The step has not started: it is written quieter. Say it in words too, with `status`. */
  isAhead?: boolean;
  /** A line under the step, such as what happens otherwise. */
  note?: string;
  onPress?: () => void;
}

/** Props of {@link StepList}. */
export interface StepListProps {
  /** Names the list. */
  label: string;
  steps: readonly ListStep[];
}

/** The numbered steps of a chain, to read: under an AREA, or while a run goes. */
export function StepList({ label, steps }: StepListProps) {
  const { colors } = useTheme();
  const isAndroid = Platform.OS === 'android';
  return (
    <View accessibilityRole="list" accessibilityLabel={label}>
      {steps.map((step, index) => {
        const ink = step.isAhead ? colors.ink2 : colors.ink;
        const row = (
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 14, minHeight: 62 }}>
            <Text style={[poster(31), { width: 22, color: ink }]}>{index + 1}</Text>
            {step.mark}
            <View style={{ flex: 1, paddingVertical: 8 }}>
              <Text
                style={[
                  text.bodyStrong,
                  { fontSize: isAndroid ? 16 : 17, fontWeight: isAndroid ? '500' : '600' },
                  { color: ink },
                ]}
              >
                {step.title}
              </Text>
              {step.subtitle !== undefined && (
                <Text style={[text.label, { fontSize: 14, color: colors.ink2 }]}>
                  {step.subtitle}
                </Text>
              )}
            </View>
            {step.status !== undefined && <View>{step.status}</View>}
            {step.onPress && <Icon icon={ChevronRight} color={colors.ink2} />}
          </View>
        );
        return (
          <View
            key={step.id}
            style={{ borderTopWidth: index === 0 ? 0 : 1, borderTopColor: colors.line }}
          >
            {step.onPress ? (
              <Pressable
                accessibilityRole="button"
                onPress={step.onPress}
                style={({ pressed }) => ({ backgroundColor: pressed ? colors.s2 : undefined })}
              >
                {row}
              </Pressable>
            ) : (
              <View accessible>{row}</View>
            )}
            {step.note !== undefined && (
              <Text
                style={[text.label, { paddingLeft: 36, paddingBottom: 10, color: colors.ink2 }]}
              >
                {step.note}
              </Text>
            )}
          </View>
        );
      })}
    </View>
  );
}
