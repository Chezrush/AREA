import { Button, Link } from 'react-aria-components';
import { type Provider, ProviderLogo } from './ProviderLogo';
import { press } from './press';

/** Props of {@link ProviderButton}. */
export type ProviderButtonProps = {
  /** Two letters of the provider. */
  mark: string;
  /** Draws the official logo instead of the letters. */
  provider?: Provider;
  /** Such as "Continue with Google". */
  label: string;
} & ({ href: string; onPress?: never } | { href?: never; onPress: () => void });

/** Signs in with an identity provider. */
export function ProviderButton({ mark, provider, label, href, onPress }: ProviderButtonProps) {
  const className = `flex min-h-cta w-full cursor-pointer items-center justify-center gap-[10px] rounded-full bg-s2 px-[20px] py-2 text-center font-web text-[1rem] leading-[1.2] font-bold text-ink no-underline hover:bg-line ${press}`;
  const content = (
    <>
      {provider ? (
        <ProviderLogo provider={provider} size="sm" />
      ) : (
        <span
          aria-hidden="true"
          className="inline-flex size-[24px] shrink-0 items-center justify-center rounded-chip bg-surface text-[0.6875rem]"
        >
          {mark}
        </span>
      )}
      {label}
    </>
  );
  return href === undefined ? (
    <Button onPress={onPress} className={className}>
      {content}
    </Button>
  ) : (
    <Link href={href} className={className}>
      {content}
    </Link>
  );
}
