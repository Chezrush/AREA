import { font, radius, theme } from '@area/ui-tokens';

/** Light colours, written inline so that they survive clients that drop style sheets. */
export const colors = theme.light;

/** Font stacks. The poster one falls back to Arial Black where web fonts are not loaded. */
export const fonts = {
  body: font.web,
  title: '"AREA Poster", "Anybody", "Arial Black", Arial, sans-serif',
} as const;

/** Corner radii of the email boards. */
export const radii = { card: radius.panel + 2, box: radius.card - 2, pill: radius.full } as const;

/**
 * The style sheet of an email: dark theme and phone layout. Everything here is an enhancement,
 * the inline styles alone give a readable light email.
 */
export function styleSheet(posterFontUrl?: string): string {
  const dark = theme.dark;
  const face = posterFontUrl
    ? `@font-face{font-family:"AREA Poster";src:url("${posterFontUrl}") format("woff2");font-weight:100 900;font-stretch:50% 150%;font-display:swap}`
    : '';
  return `${face}
:root{color-scheme:light dark;supported-color-schemes:light dark}
.a-icon:not(:empty)+td .a-word{position:absolute!important;width:1px!important;height:1px!important;overflow:hidden!important;clip:rect(0 0 0 0)!important;white-space:nowrap!important}
@media (prefers-color-scheme:dark){
.a-logo-light{display:none!important}
.a-logo-dark{display:block!important}
.a-ground{background-color:${dark.ground}!important}
.a-card{background-color:${dark.s1}!important}
.a-ink{color:${dark.ink}!important}
.a-muted{color:${dark.ink2}!important}
.a-soft{background-color:${dark.s2}!important}
.a-line{border-color:${dark.line}!important}
}
@media only screen and (max-width:600px){
.a-ground{padding:0!important}
.a-card{border-radius:0!important}
.a-head{padding:20px 22px 0!important}
.a-body{padding:4px 22px 28px!important}
.a-foot{padding:18px 22px 24px!important;border-radius:0!important}
.a-title{font-size:38px!important;line-height:37px!important}
.a-label,.a-value{display:block!important;width:auto!important;padding:0!important}
.a-value{padding-bottom:8px!important}
.a-cta{display:block!important;text-align:center!important;padding-left:14px!important;padding-right:14px!important}
.a-stat{display:block!important;width:auto!important}
.a-gap{display:block!important;width:auto!important;height:10px!important}
}`;
}
