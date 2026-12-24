import type { LucideIcon } from 'lucide-react-native';
import { Text as NativeText, Platform, Pressable, View } from 'react-native';
import { useTheme } from '../theme';
import { Dialog } from './Dialog';
import { DialogButton } from './DialogButton';
import { Overlay } from './Overlay';
import { Text } from './Text';

/** One answer of an {@link ActionSheet}. */
export interface SheetAction {
  id: string;
  label: string;
  onPress: () => void;
  isDanger?: boolean;
}

/** Props of {@link ActionSheet}. */
export interface ActionSheetProps {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  /** The question. iOS does not write it: it is announced there. */
  title: string;
  /** What will happen. */
  message: string;
  /** Above the question, on Android. */
  icon?: LucideIcon;
  actions: readonly SheetAction[];
  cancelLabel: string;
}

/** A confirmation: an action sheet at the bottom on iOS, an alert dialog on Android. */
export function ActionSheet({
  isOpen,
  onOpenChange,
  title,
  message,
  icon,
  actions,
  cancelLabel,
}: ActionSheetProps) {
  const { colors } = useTheme();
  const close = () => onOpenChange(false);
  const answer = (action: SheetAction) => () => {
    close();
    action.onPress();
  };
  if (Platform.OS === 'android') {
    return (
      <Dialog
        isOpen={isOpen}
        onOpenChange={onOpenChange}
        title={title}
        {...(icon && { icon })}
        actions={
          <>
            <DialogButton label={cancelLabel} onPress={close} />
            {actions.map((action) => (
              <DialogButton
                key={action.id}
                label={action.label}
                onPress={answer(action)}
                isStrong
              />
            ))}
          </>
        }
      >
        <Text variant="label" tone="muted">
          {message}
        </Text>
      </Dialog>
    );
  }
  const group = {
    borderRadius: 28,
    overflow: 'hidden',
    backgroundColor: colors.glassOpaque,
    borderWidth: 1,
    borderColor: colors.glassEdge,
  } as const;
  const button = (label: string, color: string, isBold: boolean, onPress: () => void) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={({ pressed }) => ({
        minHeight: 54,
        alignItems: 'center',
        justifyContent: 'center',
        paddingHorizontal: 16,
        backgroundColor: pressed ? colors.s2 : 'transparent',
      })}
    >
      <NativeText style={{ color, fontSize: 19, fontWeight: isBold ? '700' : '600' }}>
        {label}
      </NativeText>
    </Pressable>
  );
  return (
    <Overlay isOpen={isOpen} onDismiss={close} placement="bottom" announcement={title}>
      <View
        role="dialog"
        accessibilityLabel={title}
        style={{ paddingHorizontal: 10, paddingBottom: 30, gap: 8 }}
      >
        <View style={group}>
          <NativeText
            style={{
              padding: 16,
              textAlign: 'center',
              fontSize: 14,
              lineHeight: 19,
              color: colors.ink2,
            }}
          >
            {message}
          </NativeText>
          {actions.map((action) => (
            <View key={action.id} style={{ borderTopWidth: 1, borderTopColor: colors.line }}>
              {button(
                action.label,
                action.isDanger ? colors.danger : colors.ink,
                false,
                answer(action),
              )}
            </View>
          ))}
        </View>
        <View style={group}>{button(cancelLabel, colors.ink, true, close)}</View>
      </View>
    </Overlay>
  );
}
