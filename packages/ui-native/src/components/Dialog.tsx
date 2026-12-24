import type { LucideIcon } from 'lucide-react-native';
import type { ReactNode } from 'react';
import { Platform, ScrollView, Text, View } from 'react-native';
import { poster, useTheme } from '../theme';
import { Icon } from './Icon';
import { Overlay } from './Overlay';
import { ServiceDrop } from './ServiceDrop';

const isAndroid = Platform.OS === 'android';

/** Props of {@link Dialog}. */
export interface DialogProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  title: string;
  icon?: LucideIcon;
  children?: ReactNode;
  /** The buttons, DialogButton or Button. One of them must close the dialog. */
  actions: ReactNode;
  size?: 'sm' | 'md';
  /** A choice that cannot be undone: not closed by a press outside. */
  isDanger?: boolean;
}

/** A question or a short form over the screen, in the shape each platform expects. */
export function Dialog({
  isOpen,
  onOpenChange,
  title,
  icon,
  children,
  actions,
  size = 'sm',
  isDanger = false,
}: DialogProps) {
  const { colors } = useTheme();
  const isCentred = isAndroid && icon !== undefined;
  return (
    <Overlay
      isOpen={isOpen}
      onDismiss={() => onOpenChange(false)}
      isDismissable={!isDanger}
      placement="center"
    >
      <ScrollView
        role={isDanger ? 'alertdialog' : 'dialog'}
        accessibilityLabel={title}
        style={{
          width: '100%',
          maxWidth: size === 'sm' ? 560 : 680,
          alignSelf: 'center',
          flexGrow: 0,
          borderRadius: isAndroid ? 28 : 34,
          backgroundColor: colors.s1,
        }}
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ padding: 24, gap: 14 }}
      >
        {icon && (
          <View style={{ alignItems: isAndroid ? 'center' : 'flex-start' }}>
            {isAndroid ? (
              <Icon icon={icon} size="lg" />
            ) : (
              <ServiceDrop
                mark=""
                icon={icon}
                color={isDanger ? 'grenadine' : 'mandarine'}
                size="lg"
              />
            )}
          </View>
        )}
        <Text
          accessibilityRole="header"
          style={[
            isAndroid ? { fontSize: 24, lineHeight: 31, fontWeight: '400' } : poster(38),
            { color: colors.ink, textAlign: isCentred ? 'center' : 'left' },
          ]}
        >
          {title}
        </Text>
        {children}
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            justifyContent: 'flex-end',
            gap: 8,
            marginTop: 10,
          }}
        >
          {actions}
        </View>
      </ScrollView>
    </Overlay>
  );
}
