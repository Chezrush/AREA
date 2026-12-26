import { createContext } from 'react';
import { safeUrl } from './url.ts';

/** The brand/ folder of the web client, which serves the images and the font of the emails. */
export const brandUrl = (assetsUrl: string) => `${safeUrl(assetsUrl).replace(/\/+$/, '')}/brand`;

/** Set by the layout, read by the drawings. */
export const BrandContext = createContext('');
