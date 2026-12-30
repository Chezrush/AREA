import { createContext, type ReactNode, useContext, useEffect, useState } from 'react';
import {
  AccessibilityInfo,
  Animated,
  KeyboardAvoidingView,
  Modal,
  Platform,
  Pressable,
  View,
  type ViewStyle,
} from 'react-native';
import { useTheme } from '../theme';
import { nativeDriver } from './motion';

/** Props of {@link Overlay}. */
export interface OverlayProps {
  isOpen: boolean;
  /** The back button of Android, the escape gesture of iOS, or a press on the scrim. */
  onDismiss: () => void;
  /** False for a choice that must be answered: a press on the scrim does nothing. */
  isDismissable?: boolean;
  /** Where the panel sits. */
  placement: 'center' | 'bottom';
  /** Said on iOS when it opens: a panel whose name is not written is not read there. */
  announcement?: string;
  children: ReactNode;
}

const places: Record<OverlayProps['placement'], ViewStyle> = {
  center: { justifyContent: 'center', padding: 26 },
  bottom: { justifyContent: 'flex-end' },
};

const ContainedContext = createContext(false);

/** Props of {@link ContainedOverlays}. */
export interface ContainedOverlaysProps {
  children: ReactNode;
}

/**
 * Keeps the Dialog, Sheet and ActionSheet of its children inside the view around them instead of
 * over the whole window, such as in the preview of a phone. Put it in a view that clips. It gives
 * no focus trap: an application does not use it.
 */
export function ContainedOverlays({ children }: ContainedOverlaysProps) {
  return <ContainedContext.Provider value={true}>{children}</ContainedContext.Provider>;
}

/** The scrim of a dialog or a sheet, and the way its panel arrives. Not part of the public API. */
export function Overlay({
  isOpen,
  onDismiss,
  isDismissable = true,
  placement,
  announcement,
  children,
}: OverlayProps) {
  const { colors, isMotionReduced } = useTheme();
  const [progress] = useState(() => new Animated.Value(0));
  const isContained = useContext(ContainedContext);
  useEffect(() => {
    if (!isOpen) {
      progress.setValue(0);
      return;
    }
    if (isMotionReduced) {
      progress.setValue(1);
      return;
    }
    const enter = Animated.spring(progress, {
      toValue: 1,
      speed: 14,
      bounciness: 6,
      useNativeDriver: nativeDriver,
    });
    enter.start();
    return () => enter.stop();
  }, [isOpen, isMotionReduced, progress]);
  useEffect(() => {
    if (isOpen && announcement !== undefined && Platform.OS === 'ios') {
      AccessibilityInfo.announceForAccessibility(announcement);
    }
  }, [isOpen, announcement]);
  const from = placement === 'bottom' ? 120 : 24;
  const layer = (
    <View style={{ flex: 1 }}>
      <Pressable
        testID="scrim"
        accessible={false}
        importantForAccessibility="no"
        {...(isDismissable && { onPress: onDismiss })}
        style={{
          position: 'absolute',
          top: 0,
          right: 0,
          bottom: 0,
          left: 0,
          backgroundColor: colors.scrim,
        }}
      />
      {/* The panel stays above the keyboard. */}
      <KeyboardAvoidingView behavior="padding" pointerEvents="box-none" style={{ flex: 1 }}>
        <View pointerEvents="box-none" style={[{ flex: 1 }, places[placement]]}>
          <Animated.View
            accessibilityViewIsModal
            onAccessibilityEscape={onDismiss}
            style={{
              flexShrink: 1,
              opacity: progress.interpolate({ inputRange: [0, 1], outputRange: [0, 1] }),
              transform: [
                {
                  translateY: progress.interpolate({
                    inputRange: [0, 1],
                    outputRange: [from, 0],
                  }),
                },
              ],
            }}
          >
            {children}
          </Animated.View>
        </View>
      </KeyboardAvoidingView>
    </View>
  );
  if (isContained) {
    if (!isOpen) return null;
    // Above the bars of the screen.
    return (
      <View style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0, zIndex: 40 }}>
        {layer}
      </View>
    );
  }
  return (
    // The scrim also covers the system bars of Android.
    <Modal
      visible={isOpen}
      transparent
      statusBarTranslucent
      navigationBarTranslucent
      animationType="none"
      onRequestClose={onDismiss}
    >
      {layer}
    </Modal>
  );
}
