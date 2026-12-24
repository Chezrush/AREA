import { palette } from '@area/ui-tokens';
import { Clock } from 'lucide-react-native';
import { type ReactNode, useContext } from 'react';
import { Text, View } from 'react-native';
import { poster, useTheme } from '../theme';
import { Icon } from './Icon';
import { InkContext } from './ink';
import { type RunState, runStatus } from './run-status';

/* The pieces the home screen widgets are made of. Not part of the public API. */

/** Widgets are boxes of a fixed size: text follows the system only a little. */
export const grow = 1.2;

export function Line({
  children,
  size = 13,
  weight = '600',
  isMuted = false,
  lines,
}: {
  children: ReactNode;
  size?: number;
  weight?: '500' | '600' | '700';
  isMuted?: boolean;
  lines?: number;
}) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  return (
    <Text
      maxFontSizeMultiplier={grow}
      {...(lines !== undefined && { numberOfLines: lines })}
      style={{
        color: surfaceInk ?? (isMuted ? colors.ink2 : colors.ink),
        fontSize: size,
        lineHeight: Math.round(size * 1.25),
        fontWeight: weight,
      }}
    >
      {children}
    </Text>
  );
}

export function Big({ children, size }: { children: ReactNode; size: number }) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  return (
    <Text maxFontSizeMultiplier={grow} style={[poster(size), { color: surfaceInk ?? colors.ink }]}>
      {children}
    </Text>
  );
}

/** Says that what is shown is old, such as "2 h ago". */
export function Stale({ label }: { label: string }) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
      <Icon icon={Clock} size="sm" color={surfaceInk ?? colors.ink2} />
      <Line size={12} isMuted>
        {label}
      </Line>
    </View>
  );
}

/** One run listed in a widget. */
export interface WidgetRun {
  id: string;
  time: string;
  name: string;
  state: RunState;
  stateLabel: string;
}

/** The colours of a state on a widget: full syrups, so that they stay legible on any wallpaper. */
export function WidgetState({
  state,
  label,
  isBare = false,
}: {
  state: RunState;
  label: string;
  isBare?: boolean;
}) {
  const { colors } = useTheme();
  const surfaceInk = useContext(InkContext);
  const { kind, icon } = runStatus[state];
  const looks = {
    ok: [palette.pistache, palette.cassis],
    live: [palette.pistache, palette.cassis],
    warn: [palette.orgeat, palette.cassis],
    bad: [palette.grenadine, palette.cassis],
    neutral: [colors.s2, colors.ink],
    ink: [palette.cassis, palette.orgeat],
  } as const;
  // On a widget a planned retry is as loud as a waiting run, unlike in the lists of the app.
  const look = state === 'retrying' ? looks.warn : looks[kind];
  const [ground, ink] = isBare ? (['transparent', surfaceInk ?? colors.ink] as const) : look;
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: 4,
        borderRadius: 99,
        paddingVertical: 2,
        paddingLeft: isBare ? 0 : 6,
        paddingRight: isBare ? 0 : 8,
        backgroundColor: ground,
      }}
    >
      <Icon icon={icon} size="sm" color={ink} />
      <Text
        maxFontSizeMultiplier={grow}
        style={{ color: ink, fontSize: 12, fontWeight: '600', lineHeight: 15 }}
      >
        {label}
      </Text>
    </View>
  );
}

/** Runs one under the other. `isBare` writes their states without a chip, as on a syrup. */
export function RunList({
  runs,
  rowHeight,
  isBare = false,
}: {
  runs: readonly WidgetRun[];
  rowHeight: number;
  isBare?: boolean;
}) {
  const { colors } = useTheme();
  return (
    <View style={{ marginTop: 6 }}>
      {runs.map((run, i) => (
        <View
          key={run.id}
          accessible
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            gap: 10,
            minHeight: rowHeight,
            // Under the title of a widget on a syrup, the first run has its line too.
            borderTopWidth: i === 0 && !isBare ? 0 : 1,
            // Over a syrup, a faint ink rather than the line of the theme.
            borderTopColor: isBare ? 'rgba(37, 6, 15, 0.18)' : colors.line,
          }}
        >
          <View style={{ width: 40 }}>
            <Line size={14} weight="700">
              {run.time}
            </Line>
          </View>
          <View style={{ flex: 1 }}>
            <Line lines={1}>{run.name}</Line>
          </View>
          <WidgetState state={run.state} label={run.stateLabel} isBare={isBare} />
        </View>
      ))}
    </View>
  );
}
