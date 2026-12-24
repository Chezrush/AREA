import { Check, X } from 'lucide-react-native';
import { Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Icon } from './Icon';

/** Props of {@link CheckList}. */
export interface CheckListProps {
  items: readonly { label: string; isAllowed?: boolean }[];
  /** Said before an allowed line, which only shows a tick. */
  allowedLabel: string;
  /** Said before a refused line, which only shows a cross. */
  deniedLabel: string;
}

/** What someone or something may do, line by line. */
export function CheckList({ items, allowedLabel, deniedLabel }: CheckListProps) {
  const { colors } = useTheme();
  return (
    <View role="list" style={{ gap: 8 }}>
      {items.map(({ label, isAllowed = true }) => (
        <View
          key={label}
          role="listitem"
          accessible
          accessibilityLabel={`${isAllowed ? allowedLabel : deniedLabel}: ${label}`}
          style={{ flexDirection: 'row', alignItems: 'flex-start', gap: 10 }}
        >
          <View style={{ paddingTop: 3 }}>
            <Icon icon={isAllowed ? Check : X} size="sm" />
          </View>
          <Text style={[text.body, { flex: 1, fontWeight: '500', color: colors.ink }]}>
            {label}
          </Text>
        </View>
      ))}
    </View>
  );
}
