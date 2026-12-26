import { type CSSProperties, useContext } from 'react';
import { BrandContext } from '../assets.ts';
import { iconFile } from '../drawings.ts';
import type { IconName } from './icons.ts';

/**
 * A decorative icon, as a hosted PNG: Gmail and Outlook drop inline SVG. `ink` and `ink2` follow
 * the theme of the client, with one image for each.
 */
export function Icon({
  name,
  color,
  style,
}: {
  name: IconName;
  color: 'ink' | 'ink2' | 'on-accent' | 'cassis';
  style?: CSSProperties;
}) {
  const brand = useContext(BrandContext);
  const image: CSSProperties = {
    display: 'inline-block',
    border: 0,
    verticalAlign: '-4px',
    ...style,
  };
  const props = { width: '18', height: '18', 'aria-hidden': true } as const;
  if (color === 'on-accent' || color === 'cassis') {
    return <img {...props} alt="" src={`${brand}/${iconFile(name, color)}`} style={image} />;
  }
  return (
    <>
      <img
        {...props}
        alt=""
        className="a-icon-light"
        src={`${brand}/${iconFile(name, color)}`}
        style={image}
      />
      <img
        {...props}
        alt=""
        className="a-icon-dark"
        src={`${brand}/${iconFile(name, `${color}-dark`)}`}
        style={{ ...image, display: 'none', msoHide: 'all' } as CSSProperties}
      />
    </>
  );
}
