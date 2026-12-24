import { CircleAlert, CircleCheck } from 'lucide-react';
import { Meter } from 'react-aria-components';
import { Icon } from './Icon';

const segments = [1, 2, 3, 4];

/** Props of {@link PasswordStrength}. */
export interface PasswordStrengthProps {
  /** Names the gauge, such as "Password strength". */
  label: string;
  /** From 0 to 4, computed by the client as advice. The server decides. */
  score: 0 | 1 | 2 | 3 | 4;
  /** What the score means and what is missing. */
  message: string;
}

/** How strong a new password is, in four segments and in words. */
export function PasswordStrength({ label, score, message }: PasswordStrengthProps) {
  const isStrong = score >= 3;
  return (
    <div className="flex flex-col gap-[7px]">
      <Meter
        aria-label={label}
        value={score}
        maxValue={4}
        valueLabel={message}
        className="grid grid-cols-4 gap-1"
      >
        {segments.map((segment) => (
          <span
            key={segment}
            className={`h-[5px] rounded-full ${segment <= score ? (isStrong ? 'bg-success' : 'bg-warning') : 'bg-s2'}`}
          />
        ))}
      </Meter>
      <p
        className={`flex items-start gap-[7px] type-caption ${isStrong ? 'text-success' : 'text-warning'}`}
      >
        <Icon icon={isStrong ? CircleCheck : CircleAlert} size="sm" />
        <span>{message}</span>
      </p>
    </div>
  );
}
