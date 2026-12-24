import { Clock, type LucideIcon } from 'lucide-react-native';
import { Text, View } from 'react-native';
import { Icon } from './Icon';

/*
 * The look of the iOS lock screen widgets. The system draws the real ones, in one translucent white
 * over the wallpaper: these are the reference of that platform code. They only ever carry names of
 * AREAs and services and numbers, never the content of a message.
 */

const white = '#FFFFFF';
const muted = 'rgba(255, 255, 255, 0.72)';

/** Props of {@link LockWidget}. */
export type LockWidgetProps = {
  /** Read by screen readers, the whole widget in one sentence. */
  label: string;
} & (
  | {
      /** A 72 point disc. */
      shape: 'circular';
      /** Left out when the number says it all, such as no run today. */
      icon?: LucideIcon;
      /** A number or the two letters of a service. */
      value?: string;
      /** One short word, such as "expired". */
      caption: string;
      title?: never;
      detail?: never;
      staleLabel?: never;
    }
  | {
      /** 160 by 72 points. */
      shape: 'rectangular';
      /** Left out when there is nothing to report. */
      icon?: LucideIcon;
      title: string;
      detail: string;
      staleLabel?: string;
      value?: never;
      caption?: never;
    }
  | {
      /** One line above the time. */
      shape: 'inline';
      icon: LucideIcon;
      title: string;
      value?: never;
      caption?: never;
      detail?: never;
      staleLabel?: never;
    }
);

function Line({
  children,
  size,
  weight = '600',
  color = white,
}: {
  children: string;
  size: number;
  weight?: '500' | '600' | '700';
  color?: string;
}) {
  return (
    <Text
      // The system gives these a fixed room.
      maxFontSizeMultiplier={1.2}
      style={{ color, fontSize: size, lineHeight: Math.round(size * 1.2), fontWeight: weight }}
    >
      {children}
    </Text>
  );
}

/** A widget of the lock screen: circular, rectangular or in line. */
export function LockWidget(props: LockWidgetProps) {
  const { shape, label, value, caption, title = '', detail = '' } = props;
  if (props.shape === 'circular') {
    const { icon } = props;
    return (
      <View
        accessible
        accessibilityRole="image"
        accessibilityLabel={label}
        style={{
          width: 72,
          height: 72,
          borderRadius: 36,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: 'rgba(255, 255, 255, 0.18)',
        }}
      >
        {icon !== undefined && (
          <Icon icon={icon} size={value === undefined ? 'md' : 'sm'} color={white} />
        )}
        {value !== undefined && (
          <Line size={20} weight="700">
            {value}
          </Line>
        )}
        <Line size={10}>{caption ?? ''}</Line>
      </View>
    );
  }
  const isInline = shape === 'inline';
  return (
    <View
      accessible
      accessibilityLabel={label}
      style={
        isInline
          ? { flexDirection: 'row', alignItems: 'center', gap: 6 }
          : { width: 160, minHeight: 72, justifyContent: 'center' }
      }
    >
      {isInline ? (
        <>
          <Icon icon={props.icon} size="sm" color={white} />
          <Line size={15}>{title}</Line>
        </>
      ) : (
        <>
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
            {props.icon !== undefined && <Icon icon={props.icon} size="sm" color={white} />}
            <View style={{ flexShrink: 1 }}>
              <Line size={15} weight="700">
                {title}
              </Line>
            </View>
          </View>
          <Line size={14} weight="500" color={muted}>
            {detail}
          </Line>
          {props.staleLabel !== undefined && (
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
              <Icon icon={Clock} size="sm" color={muted} />
              <Line size={12} weight="500" color={muted}>
                {props.staleLabel}
              </Line>
            </View>
          )}
        </>
      )}
    </View>
  );
}
