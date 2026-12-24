import { type LucideIcon, Monitor, Moon, Sun } from 'lucide-react';
import { Radio, RadioGroup } from 'react-aria-components';
import type { ThemeChoice } from '../theme/ThemeProvider';
import { FieldNotes } from './field';
import { Icon } from './Icon';
import { press } from './press';
import { ServiceDrop } from './ServiceDrop';

const choices: readonly { id: ThemeChoice; icon: LucideIcon }[] = [
  { id: 'system', icon: Monitor },
  { id: 'light', icon: Sun },
  { id: 'dark', icon: Moon },
];

/** A half of the preview, drawn with the tokens of its own theme. */
function Preview({ theme, hasDrop = false }: { theme: 'light' | 'dark'; hasDrop?: boolean }) {
  return (
    <span data-theme={theme} className="grid flex-1 place-items-center bg-ground">
      {hasDrop && <ServiceDrop mark="" color="mandarine" />}
    </span>
  );
}

/** Props of {@link ThemePicker}. */
export interface ThemePickerProps {
  /** Names the group, such as "Theme". */
  label: string;
  /** Name of each choice. */
  labels: Record<ThemeChoice, string>;
  /** Help under the cards, such as what "System" follows. */
  hint?: string;
  value: ThemeChoice;
  onChange: (theme: ThemeChoice) => void;
}

/** The choice of the theme, each with a preview. Feed it from `useTheme`. */
export function ThemePicker({ label, labels, hint, value, onChange }: ThemePickerProps) {
  return (
    <RadioGroup
      aria-label={label}
      value={value}
      onChange={(next) => onChange(next as ThemeChoice)}
      className="flex min-w-0 flex-col gap-[14px]"
    >
      <div className="flex flex-wrap gap-[14px]">
        {choices.map((choice) => (
          <Radio
            key={choice.id}
            value={choice.id}
            className={`group flex min-w-0 flex-[1_1_180px] cursor-pointer flex-col gap-3 rounded-[30px] p-[14px] text-ink type-body-strong outline-2 -outline-offset-2 outline-line outline-solid selected:outline-3 selected:-outline-offset-3 selected:outline-ink focus-visible:shadow-[0_0_0_3px_var(--area-ground),0_0_0_6px_var(--area-ink)] ${press}`}
          >
            <span aria-hidden="true" className="flex h-[96px] overflow-hidden rounded-[20px]">
              {choice.id !== 'dark' && <Preview theme="light" hasDrop={choice.id === 'light'} />}
              {choice.id !== 'light' && <Preview theme="dark" hasDrop={choice.id === 'dark'} />}
            </span>
            <span className="flex min-h-[28px] items-center gap-[10px]">
              <span className="flex size-[22px] shrink-0 items-center justify-center rounded-full border-2 border-edge group-selected:border-ink">
                <span className="hidden rounded-full border-[6px] border-accent group-selected:block motion-safe:animate-coche" />
              </span>
              <Icon icon={choice.icon} />
              {labels[choice.id]}
            </span>
          </Radio>
        ))}
      </div>
      <FieldNotes hint={hint} />
    </RadioGroup>
  );
}
