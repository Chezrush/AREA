import { space } from '@area/ui-tokens';
import { Check, CircleCheck, CirclePause, type LucideIcon, Unplug } from 'lucide-react-native';
import { type ReactNode, useContext } from 'react';
import { Platform, Pressable, Text, View } from 'react-native';
import { type Tone, touchTarget } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { runStatus } from './run-status';
import { useWidgetLook, type WidgetColours, WidgetColoursContext } from './widget-look';
import { Big, grow, Line, RunList, Stale, type WidgetRun, WidgetState } from './widget-parts';

export type { WidgetColours } from './widget-look';
export type { WidgetRun } from './widget-parts';

/** The widgets inside take the colours the system gives them. */
export function WidgetAppearance({
  colours,
  children,
}: {
  colours?: WidgetColours | undefined;
  children: ReactNode;
}) {
  return <WidgetColoursContext.Provider value={colours}>{children}</WidgetColoursContext.Provider>;
}

/*
 * The look of the home screen widgets. A real widget is drawn by the system, from SwiftUI
 * (WidgetKit) on iOS and from Glance or RemoteViews on Android: these components cannot be put on a
 * home screen. They serve as the reference of that platform code and as previews inside the app.
 */

const boxes = {
  ios: { small: [158, 158], medium: [338, 158], large: [338, 354] },
  android: { small: [172, 184], medium: [356, 184], large: [356, 384] },
} as const;

/** The three formats of a widget. */
export type WidgetSize = keyof (typeof boxes)['ios'];

const fill = { flex: 1 } as const;

/** Everything a widget says, as one sentence. */
const sentence = (...parts: (string | number | false | undefined)[]) =>
  parts.filter((part) => part !== undefined && part !== false).join(', ');

const spoken = (runs: readonly WidgetRun[]) =>
  runs.map((run) => sentence(run.time, run.name, run.stateLabel));

/** Props shared by the widgets. */
export interface WidgetFrameProps {
  size: WidgetSize;
  /** Opens the screen that goes further. */
  onPress?: () => void;
}

function Frame({
  size,
  onPress,
  tone,
  label,
  children,
}: WidgetFrameProps & {
  tone?: Exclude<Tone, 'off'> | undefined;
  label: string;
  children: ReactNode;
}) {
  const look = useWidgetLook();
  const colours = useContext(WidgetColoursContext);
  const toned = tone ? look.syrup(tone) : undefined;
  const platform = Platform.OS === 'android' ? 'android' : 'ios';
  const [width, height] = boxes[platform][size];
  const style = {
    width,
    height,
    maxWidth: '100%',
    overflow: 'hidden',
    borderRadius: platform === 'android' ? 24 : 22,
    padding: space['4'],
    backgroundColor: toned?.ground ?? look.surface,
  } as const;
  return (
    <InkContext.Provider value={toned?.ink ?? (colours && look.ink)}>
      {onPress ? (
        // A touch anywhere opens. The outer view is not one element for screen readers, so that the
        // controls inside stay reachable: the button behind them is what they find.
        <Pressable accessible={false} onPress={onPress} style={style}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={label}
            onPress={onPress}
            style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 }}
          />
          {children}
        </Pressable>
      ) : (
        <View style={style}>{children}</View>
      )}
    </InkContext.Provider>
  );
}

/** Props of {@link MessageWidget}. */
export interface MessageWidgetProps extends WidgetFrameProps {
  /** Such as the day or the name of the app. */
  eyebrow?: string;
  /** Alone, it sits in a disc; with an eyebrow, before it. The large format draws it big. */
  icon?: LucideIcon;
  /** Large format: the disc comes first, and the eyebrow under it keeps the icon. */
  isSignedOut?: boolean;
  title: string;
  description: string;
  /** Good news, such as "All connected": the title is a pistache chip. */
  isResolved?: boolean;
  /** The title is a poster, such as "Nothing ran". */
  isPoster?: boolean;
}

/** A widget with nothing to show: empty, or signed out. */
export function MessageWidget({
  eyebrow,
  icon,
  title,
  description,
  isResolved = false,
  isPoster = false,
  isSignedOut = false,
  ...frame
}: MessageWidgetProps) {
  const look = useWidgetLook();
  const isLarge = frame.size === 'large';
  const isSmall = frame.size === 'small';
  const disc = (diameter: number) =>
    icon && (
      <View
        style={{
          width: diameter,
          height: diameter,
          borderRadius: diameter,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: look.soft,
        }}
      >
        <Icon icon={icon} size={diameter > 40 ? 'lg' : 'sm'} />
      </View>
    );
  let heading = (
    <Line size={isSmall ? 16 : 17} weight="700">
      {title}
    </Line>
  );
  if (isPoster) heading = <Big size={isSmall ? 40 : 38}>{title}</Big>;
  if (isResolved) {
    heading = (
      <View style={{ alignSelf: 'flex-start', marginBottom: 6 }}>
        <WidgetState state="succeeded" label={title} />
      </View>
    );
  }
  return (
    <Frame {...frame} label={sentence(eyebrow, title, description)}>
      {isLarge && isSignedOut && disc(84)}
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: space['2'] }}>
        {!isLarge && eyebrow === undefined && disc(30)}
        {eyebrow !== undefined && icon && (!isLarge || isSignedOut) && <Icon icon={icon} />}
        {eyebrow !== undefined && (
          <Line weight="700" isMuted>
            {eyebrow}
          </Line>
        )}
      </View>
      {isLarge && !isSignedOut && <View style={{ marginTop: space['4'] }}>{disc(84)}</View>}
      <View style={fill} />
      {heading}
      <Line isMuted>{description}</Line>
    </Frame>
  );
}

/** Props of {@link SwitchWidget}. */
export interface SwitchWidgetProps extends WidgetFrameProps {
  name: string;
  /** The syrup of the AREA; it dries up when paused. */
  tone?: Tone;
  isOn: boolean;
  /** "Active" or "Paused". */
  stateLabel: string;
  /** Name of the switch, such as "Turn Issue triage on or off". */
  toggleLabel: string;
  onToggle?: () => void;
  /** Such as what starts it. Not shown on the small format. */
  detail?: string;
  lastRun?: string;
  staleLabel?: string;
  /** Its latest runs, on the large format: three at most. */
  runs?: readonly WidgetRun[];
}

/** One AREA and its switch. */
export function SwitchWidget({
  name,
  tone = 'mandarine',
  isOn,
  stateLabel,
  toggleLabel,
  onToggle,
  detail,
  lastRun,
  staleLabel,
  runs,
  ...frame
}: SwitchWidgetProps) {
  const look = useWidgetLook();
  const isSmall = frame.size === 'small';
  const state = (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: space['3'] }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
        <Icon
          icon={isOn ? CircleCheck : CirclePause}
          size="sm"
          color={isOn && tone !== 'off' ? look.syrup(tone).ink : look.ink}
        />
        <Line size={isSmall ? 13 : 14}>{stateLabel}</Line>
      </View>
      {!isSmall && detail !== undefined && <Line weight="500">{detail}</Line>}
    </View>
  );
  const height = isSmall ? 27 : 34;
  const toggle = (
    <Pressable
      accessibilityRole="switch"
      accessibilityLabel={toggleLabel}
      accessibilityState={{ checked: isOn }}
      onPress={onToggle}
      hitSlop={(touchTarget - height) / 2 + 2}
      style={{
        width: isSmall ? 45 : 56,
        height,
        justifyContent: 'center',
        alignItems: isOn ? 'flex-end' : 'flex-start',
        paddingHorizontal: 4,
        borderRadius: height / 2,
        backgroundColor: isOn ? look.on.track : look.soft,
      }}
    >
      <View
        style={{
          width: height - 8,
          height: height - 8,
          borderRadius: height,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: isOn ? look.on.knob : look.ink2,
        }}
      >
        {isOn && <Icon icon={Check} size="sm" color={look.on.mark} />}
      </View>
    </Pressable>
  );
  const footer = staleLabel !== undefined ? <Stale label={staleLabel} /> : null;
  return (
    <Frame
      {...frame}
      tone={isOn && tone !== 'off' ? tone : undefined}
      label={sentence(
        name,
        stateLabel,
        !isSmall && detail,
        ...(frame.size === 'large' ? spoken(runs?.slice(0, 3) ?? []) : []),
        staleLabel ?? lastRun,
      )}
    >
      <View
        style={{
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: isSmall ? 'center' : 'flex-start',
          gap: 6,
        }}
      >
        {isSmall ? (
          state
        ) : (
          <View style={fill}>
            <Big size={32}>{name}</Big>
          </View>
        )}
        {toggle}
      </View>
      {frame.size === 'large' && runs && (
        <View style={{ marginTop: space['3'] }}>
          <RunList runs={runs.slice(0, 3)} rowHeight={40} isBare />
        </View>
      )}
      <View style={fill} />
      {isSmall ? <Big size={30}>{name}</Big> : state}
      <View style={{ marginTop: space['2'] }}>
        {footer ??
          (lastRun !== undefined && (
            <Line size={12} weight="500">
              {lastRun}
            </Line>
          ))}
      </View>
    </Frame>
  );
}

/** Props of {@link RunsWidget}. */
export interface RunsWidgetProps extends WidgetFrameProps {
  title: string;
  /** Latest first. The small format shows one, the medium three, the large seven. */
  runs: readonly WidgetRun[];
  /** The ServiceDrop of the latest run, on the small format. */
  mark?: ReactNode;
  staleLabel?: string;
}

const shown = { small: 1, medium: 3, large: 7 } as const;

/** The latest runs. */
export function RunsWidget({ title, runs, mark, staleLabel, ...frame }: RunsWidgetProps) {
  const visible = runs.slice(0, shown[frame.size]);
  const [latest] = visible;
  const label = sentence(title, ...spoken(visible), staleLabel);
  if (frame.size === 'small' && latest) {
    return (
      <Frame {...frame} label={label}>
        <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
          <Big size={36}>{latest.time}</Big>
          {mark}
        </View>
        <View style={fill} />
        <Line size={14} weight="700" lines={2}>
          {latest.name}
        </Line>
        <View style={{ alignSelf: 'flex-start', marginTop: 6 }}>
          <WidgetState state={latest.state} label={latest.stateLabel} />
        </View>
        {staleLabel !== undefined && <Stale label={staleLabel} />}
      </Frame>
    );
  }
  return (
    <Frame {...frame} label={label}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
        <Line weight="700" isMuted>
          {title}
        </Line>
        {staleLabel !== undefined && <Stale label={staleLabel} />}
      </View>
      <RunList runs={visible} rowHeight={frame.size === 'large' ? 38 : 33} />
    </Frame>
  );
}

/** A number of the day with its name. */
export interface WidgetCount {
  value: number;
  label: string;
}

/** Props of {@link SummaryWidget}. */
export interface SummaryWidgetProps extends WidgetFrameProps {
  title: string;
  /** Failures turn the widget into an alert. */
  failures: WidgetCount;
  successes: WidgetCount;
  active: WidgetCount & { icon: LucideIcon };
  /** The small format in one word and one line, such as "1 failure" and "9 passed, 2 active". */
  headline: string;
  caption: string;
  staleLabel?: string;
  /** The large format lists runs under the numbers, failures first: four at most. */
  runs?: readonly WidgetRun[];
  /** Heads that list, such as "The failure, then the latest". */
  runsLabel?: string;
}

function Tile({
  icon,
  count,
  isAlert,
}: {
  icon: LucideIcon;
  count: WidgetCount;
  isAlert: boolean;
}) {
  const look = useWidgetLook();
  const ink = isAlert ? look.alert.ink : look.ink;
  return (
    <InkContext.Provider value={ink}>
      <View
        accessible
        style={{
          flex: 1,
          justifyContent: 'space-between',
          borderRadius: 16,
          paddingLeft: space['3'],
          paddingRight: space['2'],
          paddingVertical: 10,
          backgroundColor: isAlert ? look.alert.ground : look.soft,
        }}
      >
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
          <Icon icon={icon} size="sm" color={ink} />
          <View style={{ flexShrink: 1 }}>
            <Line size={12}>{count.label}</Line>
          </View>
        </View>
        <Big size={isAlert ? 48 : 40}>{count.value}</Big>
      </View>
    </InkContext.Provider>
  );
}

/** Successes, failures and active AREAs of the day. */
export function SummaryWidget({
  title,
  failures,
  successes,
  active,
  headline,
  caption,
  staleLabel,
  runs,
  runsLabel,
  ...frame
}: SummaryWidgetProps) {
  const look = useWidgetLook();
  const isFailing = failures.value > 0;
  const stale = staleLabel !== undefined && <Stale label={staleLabel} />;
  if (frame.size === 'small') {
    return (
      <Frame
        {...frame}
        {...(isFailing && { tone: 'grenadine' as const })}
        label={sentence(title, headline, caption, staleLabel)}
      >
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
          <Icon
            icon={isFailing ? runStatus.failed.icon : runStatus.succeeded.icon}
            size="sm"
            color={isFailing ? look.syrup('grenadine').ink : look.ink}
          />
          <Line weight="700">{title}</Line>
        </View>
        <View style={fill} />
        <Big size={40}>{headline}</Big>
        <View style={{ marginTop: 6 }}>
          <Line size={12}>{caption}</Line>
        </View>
        {stale}
      </Frame>
    );
  }
  const label = sentence(
    title,
    ...[failures, successes, active].map((count) => `${count.value} ${count.label}`),
    ...(frame.size === 'large' ? [runsLabel, ...spoken(runs?.slice(0, 4) ?? [])] : []),
    staleLabel,
  );
  return (
    <Frame {...frame} label={label}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
        <Line weight="700" isMuted>
          {title}
        </Line>
        {stale}
      </View>
      <View
        style={{
          flexDirection: 'row',
          gap: space['2'],
          marginTop: 10,
          ...(frame.size === 'large' && runs ? { height: 112 } : fill),
        }}
      >
        <Tile icon={runStatus.failed.icon} count={failures} isAlert={isFailing} />
        <Tile icon={runStatus.succeeded.icon} count={successes} isAlert={false} />
        <Tile icon={active.icon} count={active} isAlert={false} />
      </View>
      {frame.size === 'large' && runs && (
        <View style={{ marginTop: space['4'] }}>
          {runsLabel !== undefined && (
            <Line weight="700" isMuted>
              {runsLabel}
            </Line>
          )}
          <RunList runs={runs.slice(0, 4)} rowHeight={38} />
        </View>
      )}
    </Frame>
  );
}

/** Props of {@link ReconnectWidget}. */
export interface ReconnectWidgetProps extends WidgetFrameProps {
  /** "To reconnect". */
  stateLabel: string;
  service: string;
  /** A ServiceDrop. */
  mark: ReactNode;
  /** Such as which AREA is paused. */
  detail: string;
  /** The button, on the wider formats. */
  actionLabel: string;
  /** What it stops and what comes back, on the large format. */
  points?: readonly { icon: LucideIcon; text: string }[];
  staleLabel?: string;
  onReconnect?: () => void;
}

/** A service that lost its access. */
export function ReconnectWidget({
  stateLabel,
  service,
  mark,
  detail,
  actionLabel,
  onReconnect,
  points,
  staleLabel,
  ...frame
}: ReconnectWidgetProps) {
  const look = useWidgetLook();
  const { ink } = look.syrup('grenadine');
  const isSmall = frame.size === 'small';
  return (
    <Frame
      {...frame}
      tone="grenadine"
      label={sentence(
        service,
        stateLabel,
        ...(frame.size === 'large' ? (points?.map((point) => point.text) ?? []) : []),
        detail,
        staleLabel,
      )}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
        <Icon icon={Unplug} size="sm" color={ink} />
        <Line size={12}>{stateLabel}</Line>
      </View>
      {isSmall && <View style={fill} />}
      <View style={{ flexDirection: isSmall ? 'column' : 'row', gap: space['3'], marginTop: 4 }}>
        <View style={{ alignSelf: 'flex-start' }}>{mark}</View>
        <Big size={isSmall ? 34 : 38}>{service}</Big>
      </View>
      {frame.size === 'large' && points && (
        <View accessibilityRole="list" style={{ marginTop: space['5'] }}>
          {points.map((point) => (
            <View
              key={point.text}
              accessible
              style={{
                flexDirection: 'row',
                gap: 10,
                paddingVertical: 10,
                borderTopWidth: 1,
                borderTopColor: 'rgba(37, 6, 15, 0.18)',
              }}
            >
              <Icon icon={point.icon} size="sm" color={ink} />
              <View style={fill}>
                <Line>{point.text}</Line>
              </View>
            </View>
          ))}
        </View>
      )}
      {!isSmall && <View style={fill} />}
      <View style={{ flexDirection: 'row', alignItems: 'flex-end', gap: space['3'] }}>
        <View style={fill}>
          <Line size={isSmall ? 12 : 13}>{detail}</Line>
          {staleLabel !== undefined && <Stale label={staleLabel} />}
        </View>
        {!isSmall && (
          <Pressable
            accessibilityRole="button"
            onPress={onReconnect}
            style={{
              minHeight: touchTarget,
              justifyContent: 'center',
              borderRadius: 99,
              paddingHorizontal: space['4'],
              backgroundColor: look.button.ground,
            }}
          >
            <Text
              maxFontSizeMultiplier={grow}
              style={{ color: look.button.ink, fontSize: 14, fontWeight: '700' }}
            >
              {actionLabel}
            </Text>
          </Pressable>
        )}
      </View>
    </Frame>
  );
}
