import { safeUrl } from '../url.ts';

/**
 * The logo, as two hosted images: mail clients drop inline SVG. The light one is shown unless the
 * client applies the dark theme. Where images are blocked, its alternative text names the product.
 */
export function MailLogo({ assetsUrl }: { assetsUrl: string }) {
  const base = safeUrl(assetsUrl).replace(/\/+$/, '');
  return (
    <>
      <img
        className="a-logo-light"
        src={`${base}/brand/area-ink.png`}
        width="72"
        height="22"
        alt="AREA"
        // The type is that of the alternative text, when the image is blocked.
        style={{ display: 'block', border: 0, fontSize: 16, lineHeight: '22px', letterSpacing: 0 }}
      />
      <img
        className="a-logo-dark"
        src={`${base}/brand/area-orgeat.png`}
        width="72"
        height="22"
        alt="AREA"
        style={{ display: 'none', border: 0, msoHide: 'all' } as React.CSSProperties}
      />
    </>
  );
}
