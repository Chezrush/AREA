import { Zap } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { OgCard, type OgCardProps, type OgDrop } from '../components/OgCard';
import type { WebLang } from './frame';

export const drops: Record<string, OgDrop> = {
  gh: { id: 'gh', mark: 'Gh', color: 'cassis', provider: 'github' },
  di: { id: 'di', mark: 'Di', color: 'curacao', provider: 'discord' },
  gm: { id: 'gm', mark: 'Gm', color: 'grenadine', provider: 'gmail' },
  tw: { id: 'tw', mark: 'Tw', color: 'litchi', provider: 'twitch' },
  sp: { id: 'sp', mark: 'Sp', color: 'pistache', provider: 'spotify' },
};

export const owner = { initials: 'LM', name: 'Léa Martin', detail: '@lea-martin' };

/** The card of anything private or deleted: no title and no name, the same for all. */
export function privateCard(lang: WebLang): OgCardProps {
  return lang === 'fr'
    ? {
        tone: 'cassis',
        kindLabel: 'area.example',
        title: 'Un AREA privé',
        separator: ' :',
        isLocked: true,
        description:
          'Son propriétaire ne l’a pas partagé. Connecte-toi pour voir s’il t’est ouvert.',
        footnote: { label: 'AREA · tes services, reliés', icon: Zap },
      }
    : {
        tone: 'cassis',
        kindLabel: 'area.example',
        title: 'A private AREA',
        isLocked: true,
        description: 'Its owner has not shared it. Sign in to see whether it is open to you.',
        footnote: { label: 'AREA · your services, linked', icon: Zap },
      };
}

/** An {@link OgCard} as wide as the space it is given. */
export function FittedOgCard(props: Omit<OgCardProps, 'width'>) {
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(520);
  useEffect(() => {
    const element = box.current;
    if (!element || typeof ResizeObserver !== 'function') return;
    const observer = new ResizeObserver(() => element.clientWidth && setWidth(element.clientWidth));
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  return (
    <div ref={box} className="w-full min-w-0 overflow-hidden rounded-[22px]">
      <OgCard {...props} width={width} />
    </div>
  );
}
