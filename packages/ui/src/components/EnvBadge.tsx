import { FlaskConical, Server } from 'lucide-react';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const badge = tv({
  base: 'inline-flex min-h-[30px] items-center gap-[6px] rounded-full py-[3px] pr-3 pl-[9px] font-web text-[0.8125rem] leading-none font-bold text-cassis',
  variants: { env: { production: 'bg-grenadine', staging: 'bg-curacao' } },
});

/** The server a back-office page acts on. */
export type Environment = 'production' | 'staging';

/** Props of {@link EnvBadge}. */
export interface EnvBadgeProps {
  env: Environment;
  /** The name of the environment: it is never told by the colour alone. */
  label: string;
}

/** Says which environment is being changed. */
export function EnvBadge({ env, label }: EnvBadgeProps) {
  return (
    <span className={badge({ env })}>
      <Icon icon={env === 'production' ? Server : FlaskConical} size="sm" />
      {label}
    </span>
  );
}
