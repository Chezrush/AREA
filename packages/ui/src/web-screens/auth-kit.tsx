import { Globe } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import { Link, RouterProvider } from 'react-aria-components';
import { AuthLayout } from '../components/AuthLayout';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Logo } from '../components/Logo';
import { Select } from '../components/Select';
import { openScreen, useWebTheme, type WebLang, webHref } from './frame';

/** The signed-out screens that are no place of the frame: their story titles. */
const authStories: Record<string, string> = {
  '#/auth/confirm': 'ConfirmEmail',
  '#/auth/forgot': 'ForgotPassword',
  '#/auth/locked': 'TooManyAttempts',
};

async function openStory(href: string): Promise<void> {
  const name = authStories[href];
  if (!name) return openScreen(href);
  if (!window.location.pathname.endsWith('iframe.html')) return;
  const index: { entries: Record<string, { id: string; title: string; type: string }> } = await (
    await fetch('index.json')
  ).json();
  const found = Object.values(index.entries).find(
    (entry) => entry.type === 'story' && entry.title === `Web/Screens/${name}`,
  );
  if (found) window.location.assign(`iframe.html?id=${found.id}&viewMode=story`);
}

/** Props every signed-out screen takes from its story. */
export interface AuthScreenProps {
  forcedLang?: WebLang;
  /** Told where the reader goes, instead of opening the story of that screen. */
  onNavigate?: (href: string) => void;
}

export const goTo = (onNavigate: AuthScreenProps['onNavigate'], href: string) =>
  onNavigate ? onNavigate(href) : void openStory(href);

/** The address the person typed, followed from the sign-up to the confirmation. */
export function rememberedEmail(): string {
  try {
    return window.sessionStorage.getItem('area.screens.email') || 'lea@example.com';
  } catch {
    return 'lea@example.com';
  }
}

export function rememberEmail(email: string): void {
  try {
    window.sessionStorage.setItem('area.screens.email', email);
  } catch {
    // The confirmation then shows the sample address.
  }
}

export const isEmail = (value: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());

/** Seconds left, one less every second until zero. */
export function useCountdown(from: number): [number, (seconds: number) => void] {
  const [left, setLeft] = useState(from);
  useEffect(() => {
    if (left <= 0) return;
    const timer = setTimeout(() => setLeft(left - 1), 1000);
    return () => clearTimeout(timer);
  }, [left]);
  return [left, setLeft];
}

export const clock = (seconds: number) =>
  `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;

const services: FlowStep[] = [
  { id: 'gh', mark: 'Gh', name: 'GitHub', provider: 'github' },
  { id: 'di', mark: 'Di', name: 'Discord', provider: 'discord' },
  { id: 'gm', mark: 'Gm', name: 'Gmail', provider: 'gmail' },
  { id: 'gc', mark: 'Gc', name: 'Google Calendar', provider: 'google' },
];

const words = {
  fr: {
    language: 'Langue',
    example:
      'Exemple d’AREA : quand une release est publiée sur GitHub, un message part sur Discord, un mail part avec Gmail et un événement se crée dans Google Calendar.',
  },
  en: {
    language: 'Language',
    example:
      'Sample AREA: when a release is published on GitHub, a message goes to Discord, a mail leaves with Gmail and an event is created in Google Calendar.',
  },
};

/** The poster side and the card of a signed-out page, with the choice of language. */
export function AuthPage({
  lang,
  onLangChange,
  onNavigate,
  title,
  isTitleLarge = false,
  tagline,
  cardLabel,
  motion,
  reached = 0,
  activeIndex,
  isOff = false,
  children,
}: {
  lang: WebLang;
  onLangChange: (lang: WebLang) => void;
  onNavigate?: AuthScreenProps['onNavigate'];
  title: string;
  isTitleLarge?: boolean;
  tagline?: string;
  cardLabel: string;
  motion?: { isPaused: boolean; pauseLabel: string; playLabel: string; onToggle: () => void };
  /** How far the liquid goes in the sample chain. */
  reached?: number;
  activeIndex?: number;
  isOff?: boolean;
  children: ReactNode;
}) {
  const t = words[lang];
  useWebTheme();
  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);
  return (
    <RouterProvider navigate={(href) => goTo(onNavigate, href)}>
      <AuthLayout
        logo={
          <Link href={webHref('sign-in')} aria-label="AREA" className="flex">
            <Logo />
          </Link>
        }
        title={title}
        isTitleLarge={isTitleLarge}
        {...(tagline !== undefined && { tagline })}
        {...(motion && { motion })}
        cardLabel={cardLabel}
        toolbar={
          <Select
            label={t.language}
            isLabelInline
            placeholder={t.language}
            icon={Globe}
            options={[
              { id: 'fr', label: 'Français' },
              { id: 'en', label: 'English' },
            ]}
            value={lang}
            onChange={(next) => onLangChange(next as WebLang)}
          />
        }
        illustration={
          <FlowChain
            size="xl"
            tone="mandarine"
            steps={services}
            summary={t.example}
            reached={reached}
            isOff={isOff}
            {...(activeIndex !== undefined && { activeIndex })}
          />
        }
      >
        {children}
      </AuthLayout>
    </RouterProvider>
  );
}
