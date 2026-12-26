import { font, radius, theme } from '@area/ui-tokens';

/** Light colours, written inline so that they survive clients that drop style sheets. */
export const colors = theme.light;

/** Font stacks. The poster one falls back to Impact, condensed like it, where web fonts are not loaded. */
export const fonts = {
  body: font.web,
  title: '"AREA Poster", "Anybody", Impact, "Arial Black", Arial, sans-serif',
} as const;

/** Corner radii of the email boards. */
export const radii = { card: radius.panel + 2, box: radius.card - 2, pill: radius.full } as const;

// Dark colours. Outlook recolours plain backgrounds in its dark mode, but leaves gradients alone;
// Outlook.com marks what it recoloured with data-ogsc and data-ogsb.
function darkRules(scope: string): string {
  const dark = theme.dark;
  const background = (name: string, color: string) =>
    `${scope}.${name}{background-color:${color}!important;background-image:linear-gradient(${color},${color})!important}`;
  return [
    `${scope}.a-logo-light,${scope}.a-icon-light{display:none!important}`,
    `${scope}.a-logo-dark{display:block!important}`,
    `${scope}.a-icon-dark{display:inline-block!important}`,
    background('a-ground', dark.ground),
    background('a-card', dark.s1),
    background('a-soft', dark.s2),
    `${scope}.a-ink{color:${dark.ink}!important}`,
    `${scope}.a-muted{color:${dark.ink2}!important}`,
    `${scope}.a-line{border-color:${dark.line}!important}`,
  ].join('\n');
}

/**
 * The style sheet of an email: dark theme and phone layout. Everything here is an enhancement,
 * the inline styles alone give a readable light email.
 */
export function styleSheet(posterFontUrl: string): string {
  return `@font-face{font-family:"AREA Poster";src:url("${posterFontUrl}") format("truetype");font-weight:100 900;font-stretch:50% 150%;font-display:swap;mso-font-alt:'Impact'}
:root{color-scheme:light dark;supported-color-schemes:light dark}
@media (prefers-color-scheme:dark){
${darkRules('')}
}
${darkRules('[data-ogsc] ')}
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
