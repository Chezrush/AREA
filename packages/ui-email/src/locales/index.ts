import type { Lang } from '../lang.ts';
import { en } from './en.ts';
import { fr } from './fr.ts';

/** The strings every language provides. */
export type Messages = typeof en;

export const locales: Record<Lang, Messages> = { en, fr };
