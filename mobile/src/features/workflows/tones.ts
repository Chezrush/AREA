import type { HeroPanelProps } from '@area/ui-native';

type Syrup = HeroPanelProps['color'];

/** Colours of the blocks in turn, as on the web: two alike that touch would look like one. */
const tones: readonly Syrup[] = ['mandarine', 'curacao', 'litchi', 'pistache'];

/** The colour of the AREA at this place in the list. */
export function toneAt(index: number): Syrup {
  return tones[index % tones.length] ?? 'mandarine';
}
