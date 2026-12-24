import { radius, space } from '@area/ui-tokens';
import { ChevronDown, ChevronRight, type LucideIcon, RotateCw, Timer } from 'lucide-react-native';
import { type ReactNode, useState } from 'react';
import { Animated, Pressable, Text, View } from 'react-native';
import { text, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';
import { BareContext } from './ink';
import { softSpring, useEntrance } from './motion';
import { type RunState, runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';
import { StepConnector } from './StepConnector';

/** A group of values of a step, such as what it received. */
export interface TimelinePanel {
  title: string;
  rows: readonly { label: string; value: ReactNode }[];
}

/** One step of a {@link RunTimeline}. */
export interface TimelineStep {
  id: string;
  title: string;
  state: RunState;
  /** The word for the state. */
  stateLabel: string;
  /** A ServiceDrop of size "md". */
  mark?: ReactNode;
  /** Such as the service and where it acts. */
  subtitle?: string;
  /** When it ran or how long it took. */
  time?: string;
  /** Such as "3 attempts". */
  attempts?: string;
  /** Such as the values received and produced, one under the other. */
  panels?: readonly TimelinePanel[];
  /** Folds the panels under a button of this name, such as "Received and produced". */
  panelsLabel?: string;
  /** The folded panels start open. */
  isPanelsOpen?: boolean;
  /** Replaces the icon of the state, such as for a step that never started. */
  stateIcon?: LucideIcon;
  /** The step never ran: it is written fainter. Say it in words too, with `stateLabel`. */
  isAhead?: boolean;
  /** A second folded group after `detail`, such as the technical detail of an error. */
  more?: { label: string; panels: readonly TimelinePanel[] };
  /** Such as the error message and what to do about it. */
  detail?: ReactNode;
  /** A line under the card, such as the branch that was not taken. */
  note?: string;
}

/** Props of {@link RunTimeline}. */
export interface RunTimelineProps {
  /** Names the list. */
  label: string;
  steps: readonly TimelineStep[];
}

function Panels({
  panels,
  label,
  isInitiallyOpen = false,
}: {
  panels: readonly TimelinePanel[];
  label?: string;
  isInitiallyOpen?: boolean;
}) {
  const { colors } = useTheme();
  const [isOpen, setOpen] = useState(isInitiallyOpen);
  const isShown = label === undefined || isOpen;
  return (
    <View style={{ borderRadius: radius.card, backgroundColor: colors.s2, paddingHorizontal: 14 }}>
      {label !== undefined && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={label}
          accessibilityState={{ expanded: isOpen }}
          onPress={() => setOpen(!isOpen)}
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            gap: space['2'],
            minHeight: Math.max(48, touchTarget),
          }}
        >
          <Icon icon={isOpen ? ChevronDown : ChevronRight} size="sm" />
          <Text style={[text.bodyStrong, { flex: 1, color: colors.ink }]}>{label}</Text>
        </Pressable>
      )}
      {isShown &&
        panels.map((panel, index) => (
          <View
            key={panel.title}
            style={{
              gap: 10,
              paddingTop: label === undefined && index === 0 ? 14 : 4,
              paddingBottom: 14,
              borderTopWidth: index === 0 ? 0 : 1,
              borderTopColor: colors.line,
            }}
          >
            <Text style={[text.caption, { fontWeight: '700', color: colors.ink2 }]}>
              {panel.title}
            </Text>
            {panel.rows.map((row) => (
              <View key={row.label} accessible style={{ gap: 2 }}>
                <Text style={[text.caption, { color: colors.ink2 }]}>{row.label}</Text>
                {typeof row.value === 'string' || typeof row.value === 'number' ? (
                  <Text style={[text.bodyStrong, { color: colors.ink }]}>{row.value}</Text>
                ) : (
                  row.value
                )}
              </View>
            ))}
          </View>
        ))}
    </View>
  );
}

function Fact({ icon, label }: { icon: LucideIcon; label: string }) {
  const { colors } = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
      <Icon icon={icon} size="sm" color={colors.ink2} />
      <Text style={[text.label, { color: colors.ink2 }]}>{label}</Text>
    </View>
  );
}

function Step({ step, index, isLast }: { step: TimelineStep; index: number; isLast: boolean }) {
  const { colors } = useTheme();
  const entrance = useEntrance(460, Math.min(index, 6) * 45, softSpring);
  const translateY = entrance.interpolate({ inputRange: [0, 1], outputRange: [18, 0] });
  return (
    <Animated.View style={{ opacity: entrance, transform: [{ translateY }] }}>
      <View
        testID="step"
        style={{
          gap: 14,
          borderRadius: 30,
          borderWidth: 3,
          borderColor: step.state === 'failed' ? colors.danger : 'transparent',
          backgroundColor: colors.s1,
          paddingHorizontal: 13,
          paddingTop: 13,
          paddingBottom: 15,
          zIndex: 1,
        }}
      >
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
          {step.mark}
          <View style={{ flex: 1 }}>
            <Text
              style={[
                text.title3,
                { fontSize: 17, color: step.isAhead ? colors.ink2 : colors.ink },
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
        </View>
        <BareContext.Provider value="calm">
          <StatusBadge
            {...runStatus[step.state]}
            {...(step.stateIcon && { icon: step.stateIcon })}
            label={step.stateLabel}
          />
        </BareContext.Provider>
        {(step.time !== undefined || step.attempts !== undefined) && (
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', columnGap: 16, rowGap: 4 }}>
            {step.time !== undefined && <Fact icon={Timer} label={step.time} />}
            {step.attempts !== undefined && <Fact icon={RotateCw} label={step.attempts} />}
          </View>
        )}
        {step.panels !== undefined && (
          <Panels
            panels={step.panels}
            {...(step.panelsLabel !== undefined && { label: step.panelsLabel })}
            {...(step.isPanelsOpen && { isInitiallyOpen: true })}
          />
        )}
        {step.detail}
        {step.more !== undefined && <Panels panels={step.more.panels} label={step.more.label} />}
      </View>
      {step.note !== undefined && (
        <Text style={[text.label, { paddingTop: 12, textAlign: 'center', color: colors.ink2 }]}>
          {step.note}
        </Text>
      )}
      {!isLast && <StepConnector isDone={step.state === 'succeeded'} />}
    </Animated.View>
  );
}

/** What happened during one run, step by step. */
export function RunTimeline({ label, steps }: RunTimelineProps) {
  return (
    <View accessibilityRole="list" accessibilityLabel={label}>
      {steps.map((step, index) => (
        <Step key={step.id} step={step} index={index} isLast={index === steps.length - 1} />
      ))}
    </View>
  );
}
