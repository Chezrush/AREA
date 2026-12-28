import { ArrowLeft, Pause, Play } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { BrandTag } from './BrandTag';
import { EnvBadge, type Environment } from './EnvBadge';
import { Icon } from './Icon';
import { Link } from './Link';
import { PosterTitle } from './PosterTitle';
import { press } from './press';

const card =
  'w-full min-w-0 self-center bg-surface text-ink motion-safe:animate-monte max-sm:px-[18px] max-sm:py-[20px]';
const appCard = `${card} rounded-[44px] p-[30px]`;

/** Props of {@link AuthLayout}. */
export type AuthLayoutProps = {
  /** The Logo. */
  logo: ReactNode;
  /** Names the card, such as "Sign in". */
  cardLabel: string;
  /** The content of the card: the form or the message. */
  children: ReactNode;
  /** Id of the main part, where a "skip to content" link leads. */
  mainId?: string;
} & (
  | {
      /** The logo and the card alone, such as for an invitation. */
      isCentered: true;
      /** The signed-out pages of the back-office: a wider card, and where the reader is. */
      admin?: {
        /** Written beside the logo, such as "Admin". */
        brandTag: string;
        /** The title of the card, its heading. */
        title: string;
        /** Under the title. */
        intro?: string;
        /** The way to the previous step, above the title. */
        back?: { href: string; label: string };
        environment: { env: Environment; label: string };
        /** Under the card, such as who the site is for and a Link to the product. */
        footer?: ReactNode;
      };
      title?: never;
      isTitleLarge?: never;
      tagline?: never;
      illustration?: never;
      toolbar?: never;
      motion?: never;
    }
  | {
      isCentered?: false;
      admin?: never;
      /** The poster title of the page. */
      title: string;
      /** A one-word title, drawn bigger, as on the sign-in page. */
      isTitleLarge?: boolean;
      tagline?: string;
      /** Under the title, such as a FlowChain of size "xl". */
      illustration?: ReactNode;
      /** Across from the logo, such as the choice of language. */
      toolbar?: ReactNode;
      /** A moving illustration: a round button before the tagline pauses and resumes it. */
      motion?: { isPaused: boolean; pauseLabel: string; playLabel: string; onToggle: () => void };
    }
);

/** A line with words on it, such as "or with your email" between two ways to sign in. */
export function AuthSeparator({ label }: { label: string }) {
  return (
    <p className="flex items-center gap-[14px] type-label text-ink-2 before:flex-1 before:border-t before:border-line after:flex-1 after:border-t after:border-line">
      {label}
    </p>
  );
}

/** The pages of a person who is not signed in. */
export function AuthLayout(props: AuthLayoutProps) {
  const { logo, cardLabel, children, mainId } = props;
  const target = mainId !== undefined && { id: mainId, tabIndex: -1 };
  if (props.isCentered && props.admin) {
    const { brandTag, environment, footer, title, intro, back } = props.admin;
    return (
      <main
        {...target}
        className="outline-none relative flex min-h-dvh flex-col items-center justify-center bg-ground px-4 py-[56px] text-ink"
      >
        <span
          aria-hidden="true"
          className={`absolute inset-x-0 top-0 h-[6px] ${environment.env === 'production' ? 'bg-grenadine' : 'bg-curacao'}`}
        />
        <div className="flex w-full max-w-[460px] flex-col gap-[22px]">
          <div className="flex flex-col items-start gap-2">
            <div className="flex items-center gap-[10px]">
              <span className="flex *:self-center">{logo}</span>
              <BrandTag label={brandTag} />
            </div>
            <EnvBadge env={environment.env} label={environment.label} />
          </div>
          <section
            aria-label={cardLabel}
            className={`${card} flex flex-col gap-[18px] rounded-[28px] px-[30px] pt-[30px] pb-6`}
          >
            {back && (
              <div>
                <Link href={back.href} icon={ArrowLeft}>
                  {back.label}
                </Link>
              </div>
            )}
            <h1 className="poster-admin [font-size:clamp(2.6rem,14vw,4rem)]! [overflow-wrap:anywhere]">
              {title}
            </h1>
            {intro !== undefined && <p className="-mt-[6px] font-medium text-ink-2">{intro}</p>}
            {children}
          </section>
          {footer !== undefined && (
            <div className="text-center type-label text-ink-2">{footer}</div>
          )}
        </div>
      </main>
    );
  }
  if (props.isCentered) {
    return (
      <main
        {...target}
        className="outline-none flex min-h-dvh flex-col items-center justify-center bg-ground px-4 py-[56px] text-ink"
      >
        <div className="flex w-full max-w-[560px] flex-col gap-5">
          <div>{logo}</div>
          <section
            aria-label={cardLabel}
            className={`${card} rounded-[44px] p-[clamp(24px,5vw,40px)]`}
          >
            {children}
          </section>
        </div>
      </main>
    );
  }
  const { title, tagline, illustration, toolbar, motion } = props;
  return (
    <div className="flex min-h-dvh flex-col overflow-hidden bg-ground text-ink">
      <header className="flex flex-wrap items-center justify-between gap-5 px-[clamp(20px,4vw,56px)] py-[28px]">
        {logo}
        {toolbar}
      </header>
      <main
        {...target}
        className="outline-none mx-auto flex w-full max-w-[1400px] flex-1 flex-wrap justify-between gap-x-[56px] gap-y-[40px] px-[clamp(20px,4vw,56px)] pt-[30px] pb-8"
      >
        <div className="flex min-w-0 flex-[1_1_560px] flex-col justify-between gap-[40px]">
          <div className="[container-type:inline-size]">
            <PosterTitle size={props.isTitleLarge ? 'signIn' : 'auth'}>{title}</PosterTitle>
            {(tagline !== undefined || motion) && (
              <div className="mt-[26px] flex items-center gap-3">
                {motion && (
                  <Button
                    aria-label={motion.isPaused ? motion.playLabel : motion.pauseLabel}
                    onPress={motion.onToggle}
                    className={`inline-flex size-[48px] shrink-0 cursor-pointer items-center justify-center rounded-full bg-s2 text-ink hover:bg-line ${press}`}
                  >
                    <Icon icon={motion.isPaused ? Play : Pause} />
                  </Button>
                )}
                {tagline !== undefined && (
                  <p className="min-w-0 font-poster text-[2.1rem] leading-[0.9] font-black text-ink-2 [font-stretch:64%]">
                    {tagline}
                  </p>
                )}
              </div>
            )}
          </div>
          {illustration}
        </div>
        <section aria-label={cardLabel} className={`${appCard} flex-[0_1_440px]`}>
          {children}
        </section>
      </main>
    </div>
  );
}
