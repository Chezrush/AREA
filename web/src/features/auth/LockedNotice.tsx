import { Link, Text } from '@area/ui';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

const secondsUntil = (time: number) => Math.max(0, Math.ceil((time - Date.now()) / 1000));

interface LockedNoticeProps {
  /** When the limit lets an attempt through again, in milliseconds; undefined: no limit. */
  until: number | undefined;
  /** Called once that time has come. */
  onOver: () => void;
}

/**
 * The wait that the login limit asks for, with a link for who forgot the password. The region is
 * polite and its text changes once a minute, so that a screen reader is not told every second.
 */
export function LockedNotice({ until, onOver }: LockedNoticeProps) {
  const { t } = useTranslation();
  const [, setTick] = useState(0);
  const [isOver, setOver] = useState(false);
  const left = until === undefined ? 0 : secondsUntil(until);

  useEffect(() => {
    if (until === undefined) return;
    setOver(false);
    const timer = setInterval(() => {
      setTick((tick) => tick + 1);
      if (secondsUntil(until) > 0) return;
      clearInterval(timer);
      setOver(true);
      onOver();
    }, 1000);
    return () => clearInterval(timer);
  }, [until, onOver]);

  return (
    <div role="status" className="flex flex-col items-center gap-2 text-center empty:hidden">
      {left > 0 && (
        <>
          <Text>{t('login.locked.message', { minutes: Math.ceil(left / 60) })}</Text>
          <Link href="/forgot-password">{t('login.locked.reset')}</Link>
        </>
      )}
      {until === undefined && isOver && <Text>{t('login.locked.over')}</Text>}
    </div>
  );
}
