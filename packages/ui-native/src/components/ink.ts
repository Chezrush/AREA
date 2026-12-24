import { createContext } from 'react';

/**
 * The colour of the writing on a coloured surface. A surface painted in a syrup provides it, and
 * the running text, the titles and the outlined buttons inside take it. React Native has no
 * `currentColor`.
 */
export const InkContext = createContext<string | undefined>(undefined);

/** True inside a block of an AREA, where a state is written bare or in cassis. */
export const AreaBlockContext = createContext(false);

/**
 * Which states are written bare, without a chip: the successes of a list of runs, or every calm
 * state along the steps of a run.
 */
export const BareContext = createContext<'none' | 'ok' | 'calm'>('none');
