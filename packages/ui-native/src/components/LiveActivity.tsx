import { palette, space } from '@area/ui-tokens';
import { Check, CircleAlert, CircleCheck, type LucideIcon, X } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';
import { poster, touchTarget, useTheme } from '../theme';
import { Icon } from './Icon';

/*
 * The look of a run followed outside the app: Live Activity and Dynamic Island on iOS, Live Update
 * on Android. The system draws the real ones, from SwiftUI (ActivityKit) and from an Android
 * notification with a progress style: these components are the reference of that platform code and
 * previews inside the app, nothing more. They never carry the content of a message.
 */

const grow = 1.2;

function Line({
  children,
  color,
  size = 13,
  weight = '600',
}: {
  children: ReactNode;
  color: string;
  size?: number;
  weight?: '400' | '600' | '700';
}) {
  return (
    <Text
      maxFontSizeMultiplier={grow}
      style={{ color, fontSize: size, lineHeight: Math.round(size * 1.3), fontWeight: weight }}
    >
      {children}
    </Text>
  );
}

/** The round badge of a step or a state: two letters or an icon. */
export interface ActivityBadge {
  letters?: string;
  icon?: LucideIcon;
}

/** How a run ended: pistache says it went well, grenadine that something must be done. */
export type ActivityOutcome = 'succeeded' | 'failed';

const outcomes = {
  succeeded: { color: palette.pistache, icon: CircleCheck },
  failed: { color: palette.grenadine, icon: CircleAlert },
} as const;

function Badge({
  letters,
  icon,
  size = 22,
  ground,
}: ActivityBadge & { size?: number; ground?: string | undefined }) {
  return (
    <View
      style={{
        width: size,
        height: size,
        borderRadius: size / 2,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: ground ?? (icon ? palette.orgeat : palette.pistache),
      }}
    >
      {icon ? (
        <Icon icon={icon} size="sm" color={palette.cassis} />
      ) : (
        <Text
          allowFontScaling={false}
          style={{ color: palette.cassis, fontSize: size * 0.39, fontWeight: '700' }}
        >
          {letters}
        </Text>
      )}
    </View>
  );
}

/** Where a run is. */
export interface ActivityProgress {
  /** The step running, from 1. */
  current: number;
  total: number;
  /** In words, such as "Step 3 of 4". */
  label: string;
}

/** Props of {@link ProgressSteps}. */
export interface ProgressStepsProps extends ActivityProgress {
  /** Colour of what is still to come. */
  rest: string;
  /** Once over: `current` is the last step reached, and the failed one is crossed. */
  outcome?: ActivityOutcome | undefined;
  /** On the card of an ended run, painted in the colour of its outcome. */
  isOnSyrup?: boolean;
}

/** The steps of a run as dots on a line: done, running, to come. */
export function ProgressSteps(props: ProgressStepsProps) {
  const { current, total, label, rest, outcome, isOnSyrup = false } = props;
  const { colors } = useTheme();
  const done = isOnSyrup ? palette.cassis : palette.pistache;
  const tick = isOnSyrup && outcome ? outcomes[outcome].color : palette.cassis;
  const failed = isOnSyrup
    ? { ground: palette.orgeat, ink: palette.cassis }
    : { ground: palette.grenadine, ink: palette.cassis };
  return (
    <View
      accessible
      accessibilityRole="progressbar"
      accessibilityLabel={label}
      accessibilityValue={{ min: 1, max: total, now: current }}
      style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}
    >
      {Array.from({ length: total }, (_, i) => i + 1).map((step) => {
        const isFailed = outcome === 'failed' && step === current;
        const isDone = !isFailed && (step < current || (step === current && outcome !== undefined));
        const reached = step <= current ? done : rest;
        return (
          <View
            key={step}
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              gap: 4,
              flexGrow: step === 1 ? 0 : 1,
            }}
          >
            {step > 1 && (
              <View style={{ flex: 1, height: 6, borderRadius: 3, backgroundColor: reached }} />
            )}
            <View
              style={{
                width: 22,
                height: 22,
                borderRadius: 11,
                alignItems: 'center',
                justifyContent: 'center',
                backgroundColor: isFailed ? failed.ground : reached,
              }}
            >
              {isDone && <Icon icon={Check} size="sm" color={tick} />}
              {isFailed && <Icon icon={X} size="sm" color={failed.ink} />}
              {!isDone && !isFailed && (
                <Text
                  allowFontScaling={false}
                  style={{
                    color: isOnSyrup || step <= current ? palette.cassis : colors.ink,
                    fontSize: 12,
                    fontWeight: '700',
                  }}
                >
                  {step}
                </Text>
              )}
            </View>
          </View>
        );
      })}
    </View>
  );
}

/** A button of an activity. */
export interface ActivityAction {
  label: string;
  icon?: LucideIcon;
  onPress?: () => void;
}

function Action({ label, icon, onPress, ground, ink }: ActivityAction & Look) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        alignSelf: 'flex-start',
        gap: 6,
        minHeight: touchTarget,
        paddingHorizontal: 14,
        borderRadius: 99,
        backgroundColor: ground,
        opacity: pressed ? 0.8 : 1,
      })}
    >
      {icon && <Icon icon={icon} size="sm" color={ink} />}
      <Line color={ink} size={14} weight="700">
        {label}
      </Line>
    </Pressable>
  );
}

interface Look {
  ground: string;
  ink: string;
}

const orange = { ground: palette.mandarine, ink: palette.cassis };

/** Props of {@link LiveActivity}. */
export interface LiveActivityProps {
  /** The name of the app. */
  appName: string;
  /** The logo at 20 px. */
  appMark?: ReactNode;
  /** Top right, such as "Step 3 of 4" or "Review". */
  state: string;
  title: string;
  detail?: string;
  badge?: ActivityBadge;
  progress?: ActivityProgress;
  /** Such as "Expires in 2 h 48". */
  deadline?: string;
  deadlineIcon?: LucideIcon;
  action?: ActivityAction;
  /** The run is over: the card takes its colour. Say it in `state` and `title` too. */
  outcome?: ActivityOutcome;
}

/** The card of a run on the lock screen of iOS. */
export function LiveActivity({
  appName,
  appMark,
  state,
  title,
  detail,
  badge,
  progress,
  deadline,
  deadlineIcon,
  action,
  outcome,
}: LiveActivityProps) {
  const theme = useTheme();
  const ended = outcome && outcomes[outcome];
  // On a syrup everything is written in cassis, in both themes.
  const colors = ended
    ? { ...theme.colors, s1: ended.color, ink: palette.cassis, ink2: palette.cassis }
    : theme.colors;
  return (
    <View
      style={{
        width: 361,
        maxWidth: '100%',
        borderRadius: 24,
        backgroundColor: colors.s1,
        paddingHorizontal: space['4'],
        paddingTop: 14,
        paddingBottom: space['4'],
        gap: space['2'],
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 7 }}>
        {appMark}
        <View style={{ flex: 1 }}>
          <Line color={colors.ink2}>{appName}</Line>
        </View>
        {ended && <Icon icon={ended.icon} size="sm" color={colors.ink} />}
        <Line color={colors.ink}>{state}</Line>
      </View>
      <Text
        accessibilityRole="header"
        maxFontSizeMultiplier={grow}
        style={[poster(26), { color: colors.ink }]}
      >
        {title}
      </Text>
      {detail !== undefined && (
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: space['2'] }}>
          {badge && <Badge {...badge} />}
          <View style={{ flex: 1 }}>
            <Line color={badge ? colors.ink : colors.ink2} size={badge ? 15 : 14}>
              {detail}
            </Line>
          </View>
        </View>
      )}
      {progress && (
        <ProgressSteps
          {...progress}
          rest={ended ? 'rgba(37, 6, 15, 0.18)' : colors.s2}
          outcome={outcome}
          isOnSyrup={outcome !== undefined}
        />
      )}
      {(deadline !== undefined || action) && (
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: space['2'],
          }}
        >
          {deadline !== undefined && (
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
              {deadlineIcon && <Icon icon={deadlineIcon} size="sm" color={colors.ink} />}
              <Line color={colors.ink} size={15}>
                {deadline}
              </Line>
            </View>
          )}
          {action && <Action {...action} {...orange} />}
        </View>
      )}
    </View>
  );
}

/** Props of {@link DynamicIsland}. */
export interface DynamicIslandProps {
  form: 'compact' | 'minimal' | 'expanded';
  /** What a screen reader says of the whole island. */
  label: string;
  badge: ActivityBadge;
  /** Such as "3/4" or "2 h 48". */
  short: string;
  /** Expanded only. */
  eyebrow?: string;
  title?: string;
  detail?: string;
  progress?: ActivityProgress;
  action?: ActivityAction;
  /** The run is over: the badge and the short words take its colour. */
  outcome?: ActivityOutcome;
}

const island = { black: '#000000', muted: '#98989F', rest: '#333336' };

/** The Dynamic Island of iOS. It is black in both themes, as the hardware is. */
export function DynamicIsland({
  form,
  label,
  badge,
  short,
  eyebrow,
  title,
  detail,
  progress,
  action,
  outcome,
}: DynamicIslandProps) {
  const ended = outcome && outcomes[outcome].color;
  if (form === 'minimal') {
    return (
      <View
        accessible
        accessibilityLabel={label}
        style={{
          width: 37,
          height: 37,
          borderRadius: 19,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: island.black,
        }}
      >
        <Badge {...badge} ground={ended} />
      </View>
    );
  }
  const isCompact = form === 'compact';
  const ends = (
    <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
      <Badge {...badge} size={isCompact ? 23 : 26} ground={ended} />
      <Line color={ended ?? '#FFFFFF'} size={isCompact ? 15 : 17}>
        {short}
      </Line>
    </View>
  );
  if (isCompact) {
    return (
      <View
        accessible
        accessibilityLabel={label}
        style={{
          width: 233,
          height: 37,
          borderRadius: 19,
          justifyContent: 'center',
          paddingLeft: 7,
          paddingRight: 12,
          backgroundColor: island.black,
        }}
      >
        {ends}
      </View>
    );
  }
  return (
    <View
      accessibilityLabel={label}
      style={{
        width: 371,
        maxWidth: '100%',
        borderRadius: 44,
        padding: 22,
        paddingTop: 16,
        gap: space['2'],
        backgroundColor: island.black,
      }}
    >
      {ends}
      <View>
        {eyebrow !== undefined && <Line color={island.muted}>{eyebrow}</Line>}
        {title !== undefined && (
          <Line color="#FFFFFF" size={15} weight="700">
            {title}
          </Line>
        )}
        {detail !== undefined && (
          <Line color={island.muted} weight="400">
            {detail}
          </Line>
        )}
      </View>
      {progress && <ProgressSteps {...progress} rest={island.rest} outcome={outcome} />}
      {action && <Action {...action} {...orange} />}
    </View>
  );
}

/** Props of {@link LiveUpdate}. */
export interface LiveUpdateProps {
  appName: string;
  appMark?: ReactNode;
  title: string;
  text: string;
  progress: ActivityProgress;
  /** Two at most. */
  actions?: readonly [ActivityAction] | readonly [ActivityAction, ActivityAction];
}

/** The neutral colours Android gives its own notifications, in each theme. */
const system = {
  light: { ground: '#F3EDF7', ink: '#1D1B20', muted: '#49454F', rest: '#CAC4D0', chip: '#E8DEF8' },
  dark: { ground: '#2B2930', ink: '#E6E0E9', muted: '#CAC4D0', rest: '#4A4754', chip: '#3A3741' },
} as const;

/**
 * The Live Update of Android 16: the model of the system, not a layout of ours. Its progress is a
 * segment per step, with a point between two.
 */
export function LiveUpdate({ appName, appMark, title, text, progress, actions }: LiveUpdateProps) {
  const { scheme } = useTheme();
  const look = system[scheme];
  const { current, total, label } = progress;
  return (
    <View style={{ borderRadius: 28, padding: space['4'], gap: 6, backgroundColor: look.ground }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: space['2'] }}>
        {appMark}
        <Line color={look.muted} size={12} weight="400">
          {appName}
        </Line>
      </View>
      <Line color={look.ink} size={16}>
        {title}
      </Line>
      <Line color={look.muted} size={14} weight="400">
        {text}
      </Line>
      <View
        accessible
        accessibilityRole="progressbar"
        accessibilityLabel={label}
        accessibilityValue={{ min: 1, max: total, now: current }}
        style={{ flexDirection: 'row', alignItems: 'center', gap: 4, marginTop: space['2'] }}
      >
        {Array.from({ length: total }, (_, i) => i + 1).map((step) => (
          <View key={step} style={{ flex: 1, flexDirection: 'row', alignItems: 'center', gap: 4 }}>
            {step > 1 && (
              <View
                style={{
                  width: 12,
                  height: 12,
                  borderRadius: 6,
                  backgroundColor: step <= current ? palette.mandarine : look.rest,
                }}
              />
            )}
            <View
              style={{
                flex: 1,
                height: 8,
                borderRadius: 4,
                overflow: 'hidden',
                backgroundColor: look.rest,
              }}
            >
              {/* The running step is half done. */}
              <View
                style={{
                  width: step < current ? '100%' : step === current ? '45%' : '0%',
                  height: 8,
                  backgroundColor: palette.mandarine,
                }}
              />
            </View>
          </View>
        ))}
      </View>
      {actions && (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: space['2'], marginTop: 10 }}>
          {actions.map((action) => (
            <Action key={action.label} {...action} ground={look.chip} ink={look.ink} />
          ))}
        </View>
      )}
    </View>
  );
}

/** Props of {@link StatusBarChip}. */
export interface StatusBarChipProps {
  /** The mark of the app. */
  mark: ReactNode;
  /** Seven characters at most, such as "3/4" or "0:42". */
  short: string;
  /** In words, such as "AREA, step 3 of 4". */
  label: string;
}

/** The chip Android 16 shows in the status bar while a run is followed. */
export function StatusBarChip({ mark, short, label }: StatusBarChipProps) {
  return (
    <View
      accessible
      accessibilityLabel={label}
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        alignSelf: 'flex-start',
        gap: 5,
        height: 26,
        paddingLeft: 4,
        paddingRight: 10,
        borderRadius: 13,
        backgroundColor: palette.mandarine,
      }}
    >
      <View
        style={{
          width: 18,
          height: 18,
          borderRadius: 9,
          overflow: 'hidden',
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: palette.cassis,
        }}
      >
        {mark}
      </View>
      <Line color={palette.cassis}>{short}</Line>
    </View>
  );
}
