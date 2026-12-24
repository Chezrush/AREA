import {
  Activity,
  Bell,
  Blocks,
  BookOpen,
  Bug,
  ChartLine,
  FlaskConical,
  Gauge,
  GitBranch,
  History,
  Kanban,
  Layers,
  type LucideIcon,
  ScrollText,
  Send,
  Server,
  Settings,
  ShieldCheck,
  Siren,
  Stamp,
  Store,
  ToggleRight,
  User,
  Users,
  UsersRound,
  UserX,
} from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { Link, RouterProvider } from 'react-aria-components';
import { type AdminNavGroup, type AdminNavItem, AdminShell } from '../components/AdminShell';
import { type Command, type CommandGroup, CommandPalette } from '../components/CommandPalette';
import type { Environment } from '../components/EnvBadge';
import { Kbd } from '../components/Kbd';
import { Logo } from '../components/Logo';

/** Every place of the back-office. */
export type AdminPage =
  | 'overview'
  | 'incidents'
  | 'approvals'
  | 'users'
  | 'user'
  | 'areas'
  | 'area'
  | 'runs'
  | 'beta'
  | 'services'
  | 'flags'
  | 'notifications'
  | 'store'
  | 'gdpr'
  | 'audit'
  | 'infrastructure'
  | 'configuration'
  | 'team'
  | 'links'
  | 'sign-in';

/** Who reads the page: it decides what the navigation shows. */
export type AdminRole = 'admin' | 'support' | 'readonly' | 'ops' | 'privacy' | 'product';

/** Parameters every screen story needs: the whole window, and one theme so the frame is drawn once. */
export const screenMeta = {
  parameters: { layout: 'fullscreen' },
  globals: { theme: 'system' },
} as const;

// The first story title that exists wins.
const stories: Record<AdminPage, readonly string[]> = {
  overview: ['Overview', 'Vue'],
  incidents: ['Incidents'],
  approvals: ['Approvals', 'Approbations'],
  users: ['Users'],
  user: ['User'],
  areas: ['Areas'],
  area: ['Area', 'AreaDetail'],
  runs: ['Runs', 'Executions', 'Execs'],
  beta: ['Beta'],
  services: ['Services'],
  flags: ['Flags', 'FeatureFlags'],
  notifications: ['Notifications', 'Notifs'],
  store: ['Store'],
  gdpr: ['Gdpr', 'Privacy', 'Rgpd'],
  audit: ['Audit', 'AuditLog'],
  infrastructure: ['Infrastructure', 'Infra'],
  configuration: ['Configuration', 'Config'],
  team: ['Team', 'Equipe'],
  links: ['Links', 'Liens'],
  'sign-in': ['SignIn', 'Connexion'],
};

const pageOf = (href: string) => (href.startsWith('#/') ? href.slice(2).split('/')[0] : undefined);

/** The address of a page inside the screens. */
export const adminHref = (page: AdminPage) => `#/${page}`;

/** Opens the story of a screen. Outside Storybook, or without that story, nothing happens. */
export async function openScreen(href: string): Promise<void> {
  const page = pageOf(href) as AdminPage | undefined;
  if (!page || !window.location.pathname.endsWith('iframe.html')) return;
  const index: { entries: Record<string, { id: string; title: string; type: string }> } = await (
    await fetch('index.json')
  ).json();
  const all = Object.values(index.entries).filter((entry) => entry.type === 'story');
  for (const name of stories[page] ?? []) {
    const found = all.find((entry) => entry.title === `Back-office/Screens/${name}`);
    if (found) {
      window.location.assign(`iframe.html?id=${found.id}&viewMode=story`);
      return;
    }
  }
}

interface Page {
  id: AdminPage;
  label: string;
  icon: LucideIcon;
}

const groups: readonly { label: string; pages: readonly Page[] }[] = [
  {
    label: 'Pilot',
    pages: [
      { id: 'overview', label: 'Overview', icon: Gauge },
      { id: 'incidents', label: 'Incidents and maintenance', icon: Siren },
      { id: 'approvals', label: 'Pending approvals', icon: Stamp },
    ],
  },
  {
    label: 'Clients',
    pages: [
      { id: 'users', label: 'Users', icon: Users },
      { id: 'areas', label: 'AREAs', icon: Layers },
      { id: 'runs', label: 'Runs', icon: History },
      { id: 'beta', label: 'Beta', icon: FlaskConical },
    ],
  },
  {
    label: 'Product',
    pages: [
      { id: 'services', label: 'Services', icon: Blocks },
      { id: 'flags', label: 'Feature flags', icon: ToggleRight },
      { id: 'notifications', label: 'Notifications', icon: Bell },
      { id: 'store', label: 'Store', icon: Store },
    ],
  },
  {
    label: 'Compliance',
    pages: [
      { id: 'gdpr', label: 'GDPR', icon: ShieldCheck },
      { id: 'audit', label: 'Audit log', icon: ScrollText },
    ],
  },
  {
    label: 'Platform',
    pages: [
      { id: 'infrastructure', label: 'Infrastructure', icon: Server },
      { id: 'configuration', label: 'Configuration', icon: Settings },
      { id: 'team', label: 'Team and roles', icon: UsersRound },
    ],
  },
];

const everyPage = groups.flatMap((group) => group.pages.map((page) => page.id));

const roles: Record<
  AdminRole,
  { name: string; detail: string; initials: string; pages: readonly AdminPage[] }
> = {
  admin: { name: 'Camille Roux', detail: 'Administrator', initials: 'CR', pages: everyPage },
  support: {
    name: 'Nadia Benali',
    detail: 'Support',
    initials: 'NB',
    pages: ['overview', 'incidents', 'approvals', 'users', 'areas', 'runs'],
  },
  readonly: {
    name: 'Antoine Faure',
    detail: 'Read only',
    initials: 'AF',
    pages: everyPage.filter((page) => !['approvals', 'gdpr', 'team'].includes(page)),
  },
  ops: {
    name: 'Hugo Petit',
    detail: 'Ops',
    initials: 'HP',
    pages: [
      'overview',
      'incidents',
      'approvals',
      'runs',
      'services',
      'audit',
      'infrastructure',
      'configuration',
    ],
  },
  privacy: {
    name: 'Sofia Alves',
    detail: 'Privacy',
    initials: 'SA',
    pages: ['overview', 'approvals', 'users', 'gdpr', 'audit'],
  },
  product: {
    name: 'Yanis Kaci',
    detail: 'Product',
    initials: 'YK',
    pages: [
      'overview',
      'incidents',
      'approvals',
      'beta',
      'services',
      'flags',
      'notifications',
      'store',
    ],
  },
};

const outside = (id: string, label: string, icon: LucideIcon): AdminNavItem => ({
  id,
  label,
  icon,
  href: `https://${id}.example.com`,
  newTabLabel: '(new tab)',
});

const sections = [
  {
    label: 'Monitoring',
    items: [
      outside('grafana', 'Grafana', ChartLine),
      outside('glitchtip', 'GlitchTip', Bug),
      outside('status', 'Status page', Activity),
    ],
  },
  {
    label: 'Team',
    items: [
      outside('api', 'API documentation', BookOpen),
      outside('github', 'GitHub', GitBranch),
      outside('kanban', 'Kanban board', Kanban),
    ],
  },
];

function navigation(role: AdminRole, approvals: number): AdminNavGroup[] {
  const allowed = roles[role].pages;
  const shown: AdminNavGroup[] = groups
    .map((group) => ({
      label: group.label,
      items: group.pages
        .filter((page) => allowed.includes(page.id))
        .map((page) => ({
          ...page,
          href: adminHref(page.id),
          ...(page.id === 'approvals' && approvals > 0 && { count: approvals }),
        })),
    }))
    .filter((group) => group.items.length > 0);
  shown.push({
    label: 'Links',
    items: [],
    sections,
    ...(role === 'admin' && { action: { label: 'Manage', href: adminHref('links') } }),
  });
  return shown;
}

interface Found extends Command {
  /** Searched besides the title and the detail. */
  words?: string;
}

const records: readonly { label: string; found: readonly Found[] }[] = [
  {
    label: 'Users',
    found: [
      ['lea', 'Léa Martin', 'lea@example.com · usr_4Kq9mL2 · active'],
      ['leandre', 'Léandre Roy', 'leandre.roy@example.com · disabled'],
      ['sarah', 'Sarah Cohen', 'sarah.cohen@example.com · usr_8Tn2pQ5 · active'],
      ['mehdi', 'Mehdi Diallo', 'mehdi.diallo@example.com · usr_1Wc6rB8 · waiting for deletion'],
    ].map(([id = '', title = '', detail = '']) => ({
      id: `user-${id}`,
      title,
      detail,
      icon: User,
      href: adminHref('user'),
    })),
  },
  {
    label: 'AREAs',
    found: [
      ['release', 'Release published', 'Léa Martin · active'],
      ['twitch', 'Twitch live', 'Léa Martin · paused'],
      ['mail', 'One mail, one task', 'Léa Martin · active'],
      ['deploy', 'Deployment alert', 'Sarah Cohen · paused by the team'],
    ].map(([id = '', title = '', detail = '']) => ({
      id: `area-${id}`,
      title,
      detail: `By ${detail}`,
      icon: Layers,
      href: adminHref('area'),
    })),
  },
  {
    label: 'Runs',
    found: [
      ['ex_7Hq2kV9', 'One mail, one task', 'Failed for good · today 09:40', 'Léa Martin'],
      ['ex_3Lm8sD1', 'Release published', 'Succeeded · today 09:12', 'Léa Martin'],
    ].map(([id = '', name = '', detail = '', words = '']) => ({
      id: `run-${id}`,
      title: `${id} · ${name}`,
      detail,
      words,
      icon: History,
      href: adminHref('runs'),
    })),
  },
];

const actions: readonly Found[] = [
  {
    id: 'action-disable',
    title: 'Disable the account of Léa Martin',
    detail: 'A confirmation and a reason are asked',
    icon: UserX,
  },
  { id: 'action-notify', title: 'Send a notification to Léa Martin', icon: Send },
  { id: 'action-sessions', title: 'Close every session of Léa Martin', icon: UserX },
];

/** Without case nor accents, so that "lea" finds "Léa". */
const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

// "G" then a letter goes to a screen.
const jumps: Record<string, AdminPage> = { o: 'overview', u: 'users', a: 'areas', e: 'runs' };

function search(query: string, role: AdminRole): CommandGroup[] {
  const onlyActions = query.startsWith('>');
  const words = plain(onlyActions ? query.slice(1) : query).trim();
  const matches = (found: Found) =>
    plain(`${found.title} ${found.detail ?? ''} ${found.words ?? ''}`).includes(words);
  const allowed = roles[role].pages;
  const screens: Found[] = groups.flatMap((group) =>
    group.pages
      .filter((page) => allowed.includes(page.id))
      .map((page) => {
        const letter = Object.keys(jumps).find((key) => jumps[key] === page.id);
        return {
          id: `screen-${page.id}`,
          title: page.label,
          detail: group.label,
          icon: page.icon,
          href: adminHref(page.id),
          ...(letter !== undefined && { keys: ['G', letter.toUpperCase()] }),
        };
      }),
  );
  const writes = role === 'admin' || role === 'support';
  const all = [
    // Without a query, the palette offers the screens only.
    ...(words === '' || onlyActions
      ? []
      : records.filter((group) => allowed.includes(group.label.toLowerCase() as AdminPage))),
    ...(onlyActions ? [] : [{ label: 'Screens', found: screens }]),
    ...(writes && (words !== '' || onlyActions) ? [{ label: 'Actions', found: actions }] : []),
  ];
  return all
    .map((group) => ({ label: group.label, commands: group.found.filter(matches) }))
    .filter((group) => group.commands.length > 0);
}

/** Props of {@link AdminFrame}. */
export interface AdminFrameProps {
  /** The page shown in the navigation. A record page lights its list, such as "users". */
  current?: AdminPage;
  /** The role of the reader. */
  viewer?: AdminRole;
  environment?: Environment;
  /** Pending approvals, counted in the navigation. */
  approvals?: number;
  /** Told where the reader goes, instead of opening the story of that screen. */
  onNavigate?: (href: string) => void;
  /** An action of the palette, such as "action-disable". Return true when the screen does it. */
  onCommand?: (id: string) => boolean;
  /** Opens the search with these words, such as for the stories of the search itself. */
  initialSearch?: string;
  /** Opens the menu of a phone at the start. */
  isMenuDefaultOpen?: boolean;
  /** The page. */
  children: ReactNode;
}

/** The frame of the back-office screens: navigation, search and environment, all working. */
export function AdminFrame({
  current,
  viewer = 'admin',
  environment = 'production',
  approvals = 3,
  onNavigate = (href) => void openScreen(href),
  onCommand,
  initialSearch,
  isMenuDefaultOpen = false,
  children,
}: AdminFrameProps) {
  const [isSearching, setSearching] = useState(initialSearch !== undefined);
  const [query, setQuery] = useState(initialSearch ?? '');
  const openSearch = () => {
    setQuery('');
    setSearching(true);
  };
  const { pages: _pages, ...person } = roles[viewer];

  const go = useRef(onNavigate);
  go.current = onNavigate;
  useEffect(() => {
    let armed = 0;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.metaKey || event.ctrlKey || event.altKey || event.defaultPrevented) return;
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest('input, textarea, select, [contenteditable], [role="dialog"]')) return;
      const key = event.key.toLowerCase();
      const page = jumps[key];
      if (page && event.timeStamp - armed < 1500) go.current(adminHref(page));
      armed = key === 'g' ? event.timeStamp : 0;
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, []);

  return (
    <RouterProvider navigate={(href) => onNavigate(href)}>
      <AdminShell
        environment={{
          env: environment,
          label: environment === 'production' ? 'Production' : 'Staging',
        }}
        brand={
          <Link href={adminHref('overview')}>
            <Logo />
          </Link>
        }
        brandTag="Admin"
        navLabel="Back-office"
        {...(current !== undefined && { current })}
        groups={navigation(viewer, approvals)}
        search={{ label: 'Search', shortcut: '⌘ K', onPress: openSearch }}
        externalLink={{ label: 'Open the AREA app', href: '/', newTabLabel: '(new tab)' }}
        account={{
          ...person,
          signOutLabel: 'Sign out',
          onSignOut: () => onNavigate(adminHref('sign-in')),
        }}
        menuLabel="Menu"
        isMenuDefaultOpen={isMenuDefaultOpen}
        closeMenuLabel="Close the menu"
      >
        {children}
      </AdminShell>
      <CommandPalette
        isOpen={isSearching}
        onOpenChange={setSearching}
        label="Search"
        query={query}
        onQueryChange={setQuery}
        groups={search(query, viewer)}
        onSelect={(id) => {
          setSearching(false);
          // A result with an address has already led there.
          if (id.startsWith('action-') && !onCommand?.(id)) onNavigate(adminHref('user'));
        }}
        emptyLabel={`Nothing matches "${query}"`}
        emptyDetail="The search covers users (name, email, identifier), AREAs, runs (ex_… identifiers), screens and actions."
        closeKey="Esc"
        closeLabel="Close"
        footer={
          <>
            <span className="inline-flex items-center gap-[6px]">
              <Kbd>↑</Kbd>
              <Kbd>↓</Kbd> move
            </span>
            <span className="inline-flex items-center gap-[6px]">
              <Kbd>Enter</Kbd> open
            </span>
            <span className="inline-flex items-center gap-[6px]">
              <Kbd>⌘</Kbd>
              <Kbd>Enter</Kbd> open in a tab
            </span>
            <span className="w-full">
              Type <b>&gt;</b> for actions only
            </span>
          </>
        }
      />
    </RouterProvider>
  );
}
