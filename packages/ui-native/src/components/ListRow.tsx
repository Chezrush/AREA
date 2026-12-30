import { ChevronRight } from 'lucide-react-native';
import { Children, createContext, type ReactNode, useContext } from 'react';
import { Platform, Pressable, Text, View } from 'react-native';
import { text, useTheme } from '../theme';
import { Count } from './Count';
import { Icon } from './Icon';
import { BareContext } from './ink';

const isAndroid = Platform.OS === 'android';

/** True for the rows of a bare list, which have no side padding. */
const BareRow = createContext(false);

/** Props of {@link List}. */
export interface ListProps {
  children: ReactNode;
  /** Names the list for assistive technologies. */
  label?: string;
  /** Written above the list, as the heading of a section. */
  title?: string;
  /** No surface of its own and calm states written bare: the list of a Sheet or a Card. */
  isBare?: boolean;
}

/** A group of {@link ListRow} on one surface, a line between two rows. */
export function List({ children, label, title, isBare = false }: ListProps) {
  const { colors } = useTheme();
  const rows = Children.toArray(children);
  return (
    <View style={{ gap: 8 }}>
      {title !== undefined && (
        <Text
          accessibilityRole="header"
          style={{
            marginHorizontal: isAndroid ? 20 : 18,
            fontSize: 14,
            fontWeight: isAndroid ? '700' : '600',
            color: isAndroid ? colors.ink : colors.ink2,
          }}
        >
          {title}
        </Text>
      )}
      <View
        role="list"
        {...(label !== undefined && { accessibilityLabel: label })}
        style={
          !isBare && {
            borderRadius: isAndroid ? 24 : 28,
            overflow: 'hidden',
            backgroundColor: colors.s1,
          }
        }
      >
        {rows.map((row, index) => (
          <View
            // Children.toArray gave each row a stable key.
            key={(row as { key: string }).key}
            role="listitem"
            style={{ borderTopWidth: index === 0 ? 0 : 1, borderTopColor: colors.line }}
          >
            <BareRow.Provider value={isBare}>{row}</BareRow.Provider>
          </View>
        ))}
      </View>
    </View>
  );
}

/** Props of {@link ListRow}. */
export interface ListRowProps {
  title: string;
  subtitle?: string;
  /** Before the text, such as an Avatar or a ServiceDrop. */
  leading?: ReactNode;
  /** The current value of a setting, written at the end. */
  value?: string;
  /** A number to act on, such as the reviews that wait. */
  count?: number;
  /** After the text, such as a Switch or a badge. A control here keeps its own press. */
  trailing?: ReactNode;
  /** Makes the row a control. */
  onPress?: () => void;
  /** iOS ends a pressable row with a chevron. Off when what ends the row already says it. */
  hasChevron?: boolean;
}

/** One line of a List. */
export function ListRow(props: ListRowProps) {
  const { title, subtitle, leading, value, count, trailing, onPress, hasChevron = true } = props;
  const { colors } = useTheme();
  const isBare = useContext(BareRow);
  const side = isBare ? 0 : 16;
  const content = (
    <>
      {leading}
      <View style={{ flex: 1, minWidth: 0 }}>
        <Text
          style={{
            color: colors.ink,
            fontSize: isAndroid ? 16 : 17,
            lineHeight: isAndroid ? 20 : 21,
            fontWeight: isAndroid ? '500' : '600',
          }}
        >
          {title}
        </Text>
        {subtitle !== undefined && (
          <Text style={[text.label, { fontSize: 14, lineHeight: 18, color: colors.ink2 }]}>
            {subtitle}
          </Text>
        )}
      </View>
      {value !== undefined && (
        <Text
          style={[
            text.body,
            { flexShrink: 1, lineHeight: 20, color: colors.ink2, textAlign: 'right' },
          ]}
        >
          {value}
        </Text>
      )}
      {count !== undefined && <Count value={count} />}
    </>
  );
  const row = {
    flexDirection: 'row',
    alignItems: 'center',
    gap: isAndroid ? 18 : 14,
    minHeight: isAndroid ? 64 : 60,
    paddingVertical: 10,
    paddingLeft: isBare ? 0 : isAndroid ? 20 : 16,
    paddingRight: trailing === undefined ? side : 0,
  } as const;
  const main =
    onPress === undefined ? (
      <View accessible style={[row, { flex: 1 }]}>
        {content}
      </View>
    ) : (
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={[title, subtitle, value, count]
          .filter((part) => part !== undefined)
          .join(', ')}
        onPress={onPress}
        style={({ pressed }) => [row, { flex: 1 }, pressed && { backgroundColor: colors.s2 }]}
      >
        {content}
        {/* Android rows have no chevron. */}
        {!isAndroid && hasChevron && <Icon icon={ChevronRight} color={colors.ink2} />}
      </Pressable>
    );
  if (trailing === undefined) return main;
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center' }}>
      {main}
      <View style={{ paddingLeft: 12, paddingRight: side }}>
        <BareContext.Provider value={isBare ? 'calm' : 'none'}>{trailing}</BareContext.Provider>
      </View>
    </View>
  );
}
