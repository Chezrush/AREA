/**
 * The syrups of the design. A tone sets three CSS variables: the colour itself, the darker side
 * that gives it depth, and the text written on it. On a syrup the text is always cassis.
 */
export const tones = {
  mandarine:
    '[--tone:var(--area-mandarine)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-mandarine-cote)] [--tone-ink:var(--area-cassis)]',
  curacao:
    '[--tone:var(--area-curacao)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-curacao-cote)] [--tone-ink:var(--area-cassis)]',
  litchi:
    '[--tone:var(--area-litchi)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-litchi-cote)] [--tone-ink:var(--area-cassis)]',
  pistache:
    '[--tone:var(--area-pistache)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-pistache-cote)] [--tone-ink:var(--area-cassis)]',
  grenadine:
    '[--tone:var(--area-grenadine)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-grenadine-cote)] [--tone-ink:var(--area-cassis)]',
  orgeat:
    '[--tone:var(--area-orgeat)] [--tone-contrast:var(--area-orgeat)] [--tone-side:var(--area-orgeat-cote)] [--tone-ink:var(--area-cassis)]',
  cassis:
    '[--tone:var(--area-cassis)] [--tone-contrast:var(--area-cassis)] [--tone-side:var(--area-cassis-cote)] [--tone-ink:var(--area-orgeat)]',
  /** Waiting, paused or unknown. */
  off: '[--tone:var(--area-off)] [--tone-contrast:var(--area-off)] [--tone-side:var(--area-off-cote)] [--tone-ink:var(--area-off-ink)]',
} as const;

/**
 * A block of syrup. Inside it the tokens are turned over, so that buttons, links and the focus ring
 * of the controls it holds are drawn in the text colour of the tone, in both themes. Add the tone.
 */
export const onSyrup = [
  'bg-(--tone) text-(--tone-ink) [&_:focus-visible]:outline-(--tone-ink)',
  '[--area-ink:var(--tone-ink)] [--area-ink-2:var(--tone-ink)] [--area-edge:var(--tone-ink)]',
  '[--area-ground:var(--tone-contrast)]',
  '[--area-s2:color-mix(in_oklab,var(--tone-ink)_12%,var(--tone))]',
  '[--area-line:color-mix(in_oklab,var(--tone-ink)_22%,var(--tone))]',
].join(' ');

/** The colours a service or an AREA can have. */
export type Tone = keyof typeof tones;
