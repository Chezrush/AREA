import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowRight, AtSign, Check, Clock, LogOut, User } from 'lucide-react';
import { useEffect, useState } from 'react';
import { RouterProvider } from 'react-aria-components';
import { AuthLayout } from '../components/AuthLayout';
import { Avatar, AvatarStack } from '../components/Avatar';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { Heading } from '../components/Heading';
import { Icon } from '../components/Icon';
import { Link } from '../components/Link';
import { Logo } from '../components/Logo';
import { PointList } from '../components/PointList';
import { ServiceDrop } from '../components/ServiceDrop';
import {
  atWidth,
  openScreen,
  useWebLang,
  useWebTheme,
  type WebLang,
  webHref,
  webMeta,
} from './frame';
import { initialsOf, members } from './team-data';

const invited = 'marc@studio-lea.example.com';
const other = 'marc.d@example.com';

const words = {
  fr: {
    card: 'Invitation dans une équipe',
    facts: '8 membres · 14 AREA',
    invites: 'Hugo Bernard t’invite à rejoindre',
    word: '« On automatise les annonces de live, viens voir ! »',
    role: 'Ton rôle : Membre',
    may: 'Créer et modifier les AREA de l’équipe',
    uses: 'Utiliser ses connexions GitHub, Discord, Twitch et Gmail',
    not: 'Pas de gestion des membres ni des connexions',
    yes: 'Permis :',
    no: 'Pas permis :',
    signedIn: (email: string) => `Connecté avec ${email} · `,
    notYou: 'pas toi ?',
    join: 'Rejoindre Studio Léa',
    refuse: 'Refuser',
    expiry: 'Expire le 27 décembre. Tes AREA personnels restent privés.',
    joinedTitle: 'Te voilà dans l’équipe',
    joinedBody: 'Studio Léa est maintenant dans le choix d’espace.',
    open: 'Ouvrir l’équipe',
    refusedTitle: 'Invitation refusée',
    refusedBody: 'Hugo Bernard est prévenu. L’ancien lien ne marche plus.',
    wrongTitle: 'Pas la bonne adresse',
    wrong: ['Cette invitation est pour ', ', et tu es connecté avec ', '.'],
    wrongEnd: 'Change de compte, ou demande une invitation pour cette adresse.',
    change: 'Changer de compte',
    stay: 'Rester sur ce compte',
    expiredTitle: 'Invitation expirée',
    expiredBody:
      'Elle valait 7 jours et date du 13 décembre. Demande à Léa Martin de t’en renvoyer une : l’ancien lien ne marche plus.',
    toAreas: 'Aller à mes AREA',
  },
  en: {
    card: 'Invitation to a team',
    facts: '8 members · 14 AREAs',
    invites: 'Hugo Bernard invites you to join',
    word: '“We are automating the stream announcements, come and see!”',
    role: 'Your role: Member',
    may: 'Create and edit the AREAs of the team',
    uses: 'Use its GitHub, Discord, Twitch and Gmail connections',
    not: 'No managing of members or connections',
    yes: 'Allowed:',
    no: 'Not allowed:',
    signedIn: (email: string) => `Signed in as ${email} · `,
    notYou: 'not you?',
    join: 'Join Studio Léa',
    refuse: 'Decline',
    expiry: 'Expires on December 27. Your personal AREAs stay private.',
    joinedTitle: 'You are in the team',
    joinedBody: 'Studio Léa is now among your spaces.',
    open: 'Open the team',
    refusedTitle: 'Invitation declined',
    refusedBody: 'Hugo Bernard is told. The old link no longer works.',
    wrongTitle: 'Not the right address',
    wrong: ['This invitation is for ', ', and you are signed in as ', '.'],
    wrongEnd: 'Change account, or ask for an invitation to this address.',
    change: 'Change account',
    stay: 'Stay on this account',
    expiredTitle: 'Invitation expired',
    expiredBody:
      'It lasted 7 days and dates from December 13. Ask Léa Martin to send another: the old link no longer works.',
    toAreas: 'Go to my AREAs',
  },
};

export interface TeamInvitationProps {
  lang?: WebLang;
  state?: 'open' | 'other-account' | 'expired';
  onNavigate?: (href: string) => void;
}

export function TeamInvitation({
  lang: forced,
  state = 'open',
  onNavigate = (href) => void openScreen(href),
}: TeamInvitationProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  useWebTheme();
  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);
  const [step, setStep] = useState<'open' | 'other-account' | 'expired' | 'joined' | 'refused'>(
    state,
  );

  const message = (
    icon: typeof Clock,
    color: 'mandarine' | 'off',
    title: string,
    body: React.ReactNode,
    actions: React.ReactNode,
  ) => (
    <div className="flex flex-col items-start gap-[18px]">
      <span className="flex [&_svg]:size-[24px]">
        <ServiceDrop mark="" icon={icon} color={color} size="lg" />
      </span>
      <Heading level={1} size="message">
        {title}
      </Heading>
      <p className="type-body text-ink-2">{body}</p>
      <div className="flex flex-wrap gap-[10px]">{actions}</div>
    </div>
  );
  const toAreas = <Button size="sm" icon={ArrowRight} label={t.toAreas} href={webHref('areas')} />;

  return (
    <RouterProvider navigate={(href) => onNavigate(href)}>
      <AuthLayout isCentered logo={<Logo />} cardLabel={t.card}>
        {step === 'open' && (
          <div className="flex flex-col items-start gap-[18px]">
            <div className="flex flex-wrap items-center gap-3">
              <Avatar initials="SL" color="curacao" shape="team" size="xl" />
              <AvatarStack>
                {members.slice(0, 4).map((p) => (
                  <Avatar key={p.id} initials={initialsOf(p.name)} color={p.color} />
                ))}
              </AvatarStack>
              <span className="type-label text-ink-2">{t.facts}</span>
            </div>
            <div className="flex flex-col gap-3">
              <p className="type-label font-bold">{t.invites}</p>
              <Heading level={1} size="banner">
                Studio Léa
              </Heading>
            </div>
            <div className="self-stretch">
              <Card variant="soft">
                <p className="type-body">{t.word}</p>
              </Card>
            </div>
            <p className="flex items-center gap-2 type-body-strong">
              <Icon icon={User} size="sm" />
              {t.role}
            </p>
            <PointList
              points={[
                { id: 'may', text: t.may, marker: 'check', markerLabel: t.yes },
                { id: 'uses', text: t.uses, marker: 'check', markerLabel: t.yes },
                { id: 'not', text: t.not, marker: 'cross', markerLabel: t.no },
              ]}
            />
            <p className="type-label text-ink-2">
              {t.signedIn(invited)}
              <Link href={webHref('sign-in')}>{t.notYou}</Link>
            </p>
            <div className="flex flex-wrap gap-[10px]">
              <Button size="sm" icon={Check} label={t.join} onPress={() => setStep('joined')} />
              <Button
                variant="soft"
                size="sm"
                label={t.refuse}
                onPress={() => setStep('refused')}
              />
            </div>
            <p className="type-caption text-ink-2">{t.expiry}</p>
          </div>
        )}
        {step === 'joined' &&
          message(
            Check,
            'mandarine',
            t.joinedTitle,
            t.joinedBody,
            <Button size="sm" icon={ArrowRight} label={t.open} href={webHref('team')} />,
          )}
        {step === 'refused' && message(Clock, 'off', t.refusedTitle, t.refusedBody, toAreas)}
        {step === 'other-account' &&
          message(
            AtSign,
            'mandarine',
            t.wrongTitle,
            <>
              {t.wrong[0]}
              <strong className="text-ink">{invited}</strong>
              {t.wrong[1]}
              <strong className="text-ink">{other}</strong>
              {t.wrong[2]} {t.wrongEnd}
            </>,
            <>
              <Button size="sm" icon={LogOut} label={t.change} href={webHref('sign-in')} />
              <Button variant="soft" size="sm" label={t.stay} href={webHref('areas')} />
            </>,
          )}
        {step === 'expired' && message(Clock, 'off', t.expiredTitle, t.expiredBody, toAreas)}
      </AuthLayout>
    </RouterProvider>
  );
}

const meta: Meta<TeamInvitationProps> = {
  title: 'Web/Screens/TeamInvitation',
  ...webMeta,
  excludeStories: ['TeamInvitation'],
};
export default meta;

type Story = StoryObj<TeamInvitationProps>;

export const Default: Story = { render: (args) => <TeamInvitation {...args} /> };
export const OtherAccount: Story = { render: () => <TeamInvitation state="other-account" /> };
export const Expired: Story = { render: () => <TeamInvitation state="expired" /> };
export const English: Story = { render: () => <TeamInvitation lang="en" /> };
export const Phone: Story = { render: () => <TeamInvitation />, ...atWidth('phone390') };
export const Narrow: Story = { render: () => <TeamInvitation />, ...atWidth('phone320') };
