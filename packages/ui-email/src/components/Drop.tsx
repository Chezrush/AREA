import { useContext } from 'react';
import { BrandContext } from '../assets.ts';
import { dropFile, type Tone } from '../drawings.ts';
import type { IconName } from './icons.ts';

/**
 * The drop of the head of an email, 40px wide, with its highlight and its icon. It is one image, so
 * that the dark mode of a client cannot recolour it.
 */
export function MailDrop({ tone, icon }: { tone: Tone; icon: IconName }) {
  const brand = useContext(BrandContext);
  return (
    <img
      src={`${brand}/${dropFile(tone, icon)}`}
      width="40"
      height="42"
      alt=""
      style={{ display: 'block', border: 0 }}
    />
  );
}
