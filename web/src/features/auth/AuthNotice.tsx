import { ServiceDrop } from '@area/ui';
import type { LucideIcon } from 'lucide-react';
import { type ReactNode, useEffect } from 'react';
import { focusTitle } from '@/components/focusTitle';

interface AuthNoticeProps {
  icon: LucideIcon;
  color: 'curacao' | 'pistache';
  children: ReactNode;
}

/** What replaces a form once it is sent. The new title of the page gets focus. */
export function AuthNotice({ icon, color, children }: AuthNoticeProps) {
  useEffect(focusTitle, []);

  return (
    <>
      <ServiceDrop mark="" icon={icon} color={color} size="hero" />
      {children}
    </>
  );
}
