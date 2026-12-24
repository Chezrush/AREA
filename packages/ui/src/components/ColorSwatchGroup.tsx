import { Check } from 'lucide-react';
import { Label, Radio, RadioGroup } from 'react-aria-components';
import { Icon } from './Icon';
import { type Tone, tones } from './tones';

/** One colour of a {@link ColorSwatchGroup}. */
export interface Swatch {
  id: Tone;
  /** The name of the colour, such as "Mandarin". */
  label: string;
}

/** Props of {@link ColorSwatchGroup}. */
export interface ColorSwatchGroupProps {
  label: string;
  swatches: readonly Swatch[];
  value: Tone;
  onChange: (value: Tone) => void;
}

/** A choice of syrup, such as the colour of a team. */
export function ColorSwatchGroup({ label, swatches, value, onChange }: ColorSwatchGroupProps) {
  return (
    <RadioGroup
      value={value}
      onChange={(next) => onChange(next as Tone)}
      orientation="horizontal"
      className="flex flex-col gap-2 text-ink"
    >
      <Label className="type-label">{label}</Label>
      <div className="flex flex-wrap gap-2">
        {swatches.map((swatch) => (
          <Radio
            key={swatch.id}
            value={swatch.id}
            aria-label={swatch.label}
            className={`${tones[swatch.id]} inline-flex size-target cursor-pointer items-center justify-center rounded-full bg-(--tone) text-(--tone-ink) data-selected:shadow-[0_0_0_3px_var(--area-s1),0_0_0_5px_var(--area-ink)] data-focus-visible:outline-3 data-focus-visible:outline-offset-[7px] data-focus-visible:outline-ink motion-safe:pressed:scale-95`}
          >
            {({ isSelected }) => (isSelected ? <Icon icon={Check} /> : null)}
          </Radio>
        ))}
      </div>
    </RadioGroup>
  );
}
