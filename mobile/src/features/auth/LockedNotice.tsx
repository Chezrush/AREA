import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo } from 'react-native';

import { Notice } from '@/components/Notice';

const secondsUntil = (time: number) => Math.max(0, Math.ceil((time - Date.now()) / 1000));

/** Props of {@link LockedNotice}. */
export interface LockedNoticeProps {
  /** When the limit lets an attempt through again, in milliseconds. */
  until: number;
  /** Called once that time has come. */
  onOver: () => void;
}

/**
 * The wait that the login limit asks for. Its text changes once a minute, so that a screen reader
 * is not told every second.
 */
export function LockedNotice({ until, onOver }: LockedNoticeProps) {
  const { t } = useTranslation();
  const [, setTick] = useState(0);
  const minutes = Math.max(1, Math.ceil(secondsUntil(until) / 60));
  const message = t('login.locked.message', { minutes });

  // Android reads the live region of the notice; iOS has none.
  useEffect(() => AccessibilityInfo.announceForAccessibility(message), [message]);

  useEffect(() => {
    const timer = setInterval(() => {
      setTick((tick) => tick + 1);
      if (secondsUntil(until) > 0) return;
      clearInterval(timer);
      AccessibilityInfo.announceForAccessibility(t('login.locked.over'));
      onOver();
    }, 1000);
    return () => clearInterval(timer);
  }, [until, onOver, t]);

  return <Notice>{message}</Notice>;
}
