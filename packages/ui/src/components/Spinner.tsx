import { LoaderCircle } from 'lucide-react';
import { ProgressBar } from 'react-aria-components';
import { Icon, type IconProps } from './Icon';

/** Props of {@link Spinner}. */
export interface SpinnerProps {
  /** What is being waited for, announced to assistive technologies. */
  label: string;
  size?: IconProps['size'];
}

/** A wait of unknown length. It stops turning when motion is reduced. */
export function Spinner({ label, size = 'md' }: SpinnerProps) {
  return (
    <ProgressBar aria-label={label} isIndeterminate className="inline-flex">
      <span className="inline-flex motion-safe:animate-spin motion-safe:[animation-duration:900ms]!">
        <Icon icon={LoaderCircle} size={size} />
      </span>
    </ProgressBar>
  );
}
