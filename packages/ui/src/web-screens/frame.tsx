import { Blocks, ClipboardCheck, History, Layers, Settings, Store } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import { Link, RouterProvider } from 'react-aria-components';
import { Logo } from '../components/Logo';
import { type NavItem, SideNav } from '../components/SideNav';
import { type Space, SpaceSwitcher } from '../components/SpaceSwitcher';
import type { ThemeChoice } from '../theme/ThemeProvider';

/** Every place of the web application. */
export type WebPage =
  | 'areas'
  | 'history'
  | 'run'
  | 'reviews'
  | 'store'
  | 'services'
  | 'settings'
  | 'profile'
  | 'builder'
  | 'team'
  | 'share'
  | 'sign-in'
  | 'sign-up';

export type WebLang = 'fr' | 'en';

// The first story title that exists wins.
const stories: Record<WebPage, readonly string[]> = {
  areas: ['AreaList', 'Areas', 'Liste'],
  history: ['History', 'Historique'],
  run: ['Run', 'Execution'],
  reviews: ['Reviews', 'Revues'],
  store: ['Store'],
  services: ['Services'],
  settings: ['Settings', 'Reglages'],
  profile: ['Profile', 'Profil'],
  builder: ['Builder'],
  team: ['Team', 'Equipe'],
  share: ['Share', 'Partage'],
  'sign-in': ['SignIn', 'Connexion'],
  'sign-up': ['SignUp', 'Inscription'],
};

/** The address of a page inside the screens. */
export const webHref = (page: WebPage) => `#/${page}`;

// The story "Services Tab" answers to "services".
const plain = (name: string) => name.toLowerCase().replace(/ tab$/, '').replaceAll(/[ -]/g, '');

/** Opens the story of a screen. Outside Storybook, or without that story, nothing happens. */
export async function openScreen(href: string): Promise<void> {
  // "#/run/failed" opens the story "Failed" of the run screen.
  const [first, variant] = href.startsWith('#/') ? href.slice(2).split('/') : [];
  const page = first as WebPage | undefined;
  if (!page || !window.location.pathname.endsWith('iframe.html')) return;
  const index: {
    entries: Record<string, { id: string; title: string; name: string; type: string }>;
  } = await (await fetch('index.json')).json();
  const all = Object.values(index.entries).filter((entry) => entry.type === 'story');
  for (const name of stories[page] ?? []) {
    const screens = all.filter((entry) => entry.title === `Web/Screens/${name}`);
    const found = screens.find((entry) => plain(entry.name) === plain(variant ?? '')) ?? screens[0];
    if (found) {
      window.location.assign(`iframe.html?id=${found.id}&viewMode=story`);
      return;
    }
  }
}

/** Parameters every screen story needs: the whole window, and one theme so the frame is drawn once. */
export const webMeta = {
  parameters: { layout: 'fullscreen' },
  globals: { theme: 'system' },
} as const;

const viewports = {
  tablet820: { name: 'Tablet 820', styles: { width: '820px', height: '900px' } },
  phone390: { name: 'Phone 390', styles: { width: '390px', height: '844px' } },
  phone320: { name: 'Phone 320', styles: { width: '320px', height: '720px' } },
};

/** Story parameters that show a screen at a width of the boards. */
export const atWidth = (width: keyof typeof viewports) => ({
  parameters: { layout: 'fullscreen', viewport: { options: viewports } },
  globals: { theme: 'system', viewport: { value: width, isRotated: false } },
});

// What is chosen in the settings follows the reader from a screen to the next, for the session.
function stored<Value extends string>(key: string, values: readonly Value[]): Value | undefined {
  try {
    const value = window.sessionStorage.getItem(key) as Value | null;
    return value !== null && values.includes(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

function store(key: string, value: string): void {
  try {
    window.sessionStorage.setItem(key, value);
  } catch {
    // The choice then lasts as long as the screen.
  }
}

/**
 * The language of a screen: the one of the story if it names one, else the one chosen in the
 * settings, else French like the boards. The preview has no locale toolbar.
 */
export function useWebLang(forced?: WebLang): [WebLang, (lang: WebLang) => void] {
  const [lang, setLang] = useState<WebLang>(
    () => forced ?? stored('area.screens.lang', ['fr', 'en']) ?? 'fr',
  );
  return [
    lang,
    (next) => {
      store('area.screens.lang', next);
      setLang(next);
    },
  ];
}

function paint(theme: ThemeChoice) {
  const root = document.documentElement;
  if (theme === 'system') delete root.dataset.theme;
  else root.dataset.theme = theme;
}

/** The theme chosen on a screen, applied to the document. */
export function useWebTheme(): [ThemeChoice, (theme: ThemeChoice) => void] {
  const [theme, setTheme] = useState<ThemeChoice>(
    () => stored('area.screens.theme', ['system', 'light', 'dark']) ?? 'system',
  );
  // Without a choice, the theme of the Storybook toolbar stays.
  useEffect(() => {
    const chosen = stored('area.screens.theme', ['system', 'light', 'dark']);
    if (chosen !== undefined) paint(chosen);
  }, []);
  return [
    theme,
    (next) => {
      store('area.screens.theme', next);
      setTheme(next);
      paint(next);
    },
  ];
}

const words = {
  fr: {
    nav: 'Navigation principale',
    home: 'AREA, accueil',
    areas: 'Mes AREA',
    history: 'Historique',
    reviews: 'Revues',
    store: 'Store',
    services: 'Services',
    settings: 'Réglages',
    space: 'Changer d’espace',
    personal: 'Personnel',
    teams: 'Équipes',
    create: 'Créer une équipe',
    mine: 'Mon espace',
    team: 'Équipe · 8 membres',
    owner: 'Propriétaire · 14 AREA',
    reader: 'Lecteur · 3 AREA',
  },
  en: {
    nav: 'Main navigation',
    home: 'AREA, home',
    areas: 'My AREAs',
    history: 'History',
    reviews: 'Reviews',
    store: 'Store',
    services: 'Services',
    settings: 'Settings',
    space: 'Change space',
    personal: 'Personal',
    teams: 'Teams',
    create: 'Create a team',
    mine: 'My space',
    team: 'Team · 8 members',
    owner: 'Owner · 14 AREAs',
    reader: 'Reader · 3 AREAs',
  },
};

/** The spaces of the person of the sample data. */
export function spacesOf(lang: WebLang): Space[] {
  const t = words[lang];
  return [
    { id: 'me', name: t.mine, detail: '4 AREA', initials: 'LM' },
    {
      id: 'studio',
      name: 'Studio Léa',
      detail: t.owner,
      summary: t.team,
      initials: 'SL',
      color: 'curacao',
      isTeam: true,
    },
    {
      id: 'cine',
      name: 'Asso Ciné-club',
      detail: t.reader,
      initials: 'AC',
      color: 'pistache',
      isTeam: true,
    },
  ];
}

/** Props of {@link WebFrame}. */
export interface WebFrameProps {
  /** The page shown in the navigation. A record page lights its list, such as "history". */
  current?: WebPage;
  lang?: WebLang;
  /** Reviews waiting, counted in the navigation. */
  reviews?: number;
  /** Shows the space switcher on this space: "me", "studio" or "cine". */
  space?: string;
  /** Without it, picking a space opens the team screen, or the list for the personal one. */
  onSpaceChange?: (space: string) => void;
  /** Told where the reader goes, instead of opening the story of that screen. */
  onNavigate?: (href: string) => void;
  /** The page. */
  children: ReactNode;
}

/** The frame of the web application: navigation, space and the page, all working. */
export function WebFrame({
  current,
  lang = 'fr',
  reviews = 2,
  space,
  onSpaceChange,
  onNavigate = (href) => void openScreen(href),
  children,
}: WebFrameProps) {
  const t = words[lang];
  useWebTheme();
  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);

  const item = (id: WebPage, label: string, icon: NavItem['icon'], count?: number): NavItem => ({
    id,
    label,
    icon,
    href: webHref(id),
    ...(count !== undefined && count > 0 && { count }),
  });

  return (
    <RouterProvider navigate={(href) => onNavigate(href)}>
      <div className="flex min-h-dvh flex-col bg-ground text-ink md:flex-row">
        <SideNav
          label={t.nav}
          {...(current !== undefined && { current })}
          header={
            <Link href={webHref('areas')} aria-label={t.home} className="flex">
              <Logo />
            </Link>
          }
          {...(space !== undefined && {
            switcher: (
              <SpaceSwitcher
                label={t.space}
                spaces={spacesOf(lang)}
                current={space}
                onSelect={(id) =>
                  onSpaceChange
                    ? onSpaceChange(id)
                    : onNavigate(webHref(id === 'me' ? 'areas' : 'team'))
                }
                personalLabel={t.personal}
                teamsLabel={t.teams}
                createLabel={t.create}
                onCreate={() => onNavigate(`${webHref('team')}/create`)}
                isAdaptive
              />
            ),
          })}
          items={[
            item('areas', t.areas, Layers),
            item('history', t.history, History),
            item('reviews', t.reviews, ClipboardCheck, reviews),
            item('store', t.store, Store),
            item('services', t.services, Blocks),
          ]}
          secondaryItems={[item('settings', t.settings, Settings)]}
          account={{
            name: 'Léa Martin',
            detail: 'lea@example.com',
            initials: 'LM',
            href: webHref('profile'),
            isCurrent: current === 'profile',
          }}
        />
        <main className="flex min-w-0 flex-1 flex-col gap-[36px] pt-[44px] pr-[clamp(20px,4vw,64px)] pb-[72px] pl-[clamp(20px,3vw,40px)] max-md:gap-6 max-md:px-4 max-md:pt-2 max-md:pb-[120px]">
          {children}
        </main>
      </div>
    </RouterProvider>
  );
}
