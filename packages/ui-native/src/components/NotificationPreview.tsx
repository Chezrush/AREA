import type { ReactNode } from 'react';
import { Text, View } from 'react-native';
import { useTheme } from '../theme';

/** Props of {@link NotificationPreview}. */
export interface NotificationPreviewProps {
  /** The icon of the application, decorative. */
  icon: ReactNode;
  app: string;
  /** When it arrives, such as "now". */
  time: string;
  title: string;
  body: string;
}

/** An example of a notification, shown before asking the permission to send them. */
export function NotificationPreview({ icon, app, time, title, body }: NotificationPreviewProps) {
  const { colors } = useTheme();
  const small = { fontSize: 13, fontWeight: '600', color: colors.ink2 } as const;
  const line = { fontSize: 15, lineHeight: 20, color: colors.ink } as const;
  return (
    <View
      accessible
      accessibilityLabel={[app, time, title, body].join(', ')}
      style={{
        flexDirection: 'row',
        alignItems: 'flex-start',
        gap: 12,
        padding: 14,
        borderRadius: 26,
        backgroundColor: colors.s1,
        borderWidth: 1,
        borderColor: colors.line,
        boxShadow: colors.shadowFloat,
      }}
    >
      {icon}
      <View style={{ flex: 1 }}>
        <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
          <Text style={small}>{app}</Text>
          <Text style={small}>{time}</Text>
        </View>
        <Text style={[line, { fontWeight: '700', marginTop: 2 }]}>{title}</Text>
        <Text style={[line, { fontWeight: '500' }]}>{body}</Text>
      </View>
    </View>
  );
}
