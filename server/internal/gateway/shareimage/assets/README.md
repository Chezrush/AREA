# Assets of the share images

Embedded in the gateway, whose build cannot read `packages/`: these files are copies.

| Files | Source |
| --- | --- |
| `fonts/AREAPoster-Black.ttf` | `packages/ui-native/fonts/`, the poster font of the design at one width and weight |
| `fonts/InterDisplay-*.ttf` | Inter 4.1, drawn for large text, `extras/ttf/` of the release archive of <https://github.com/rsms/inter>, unmodified |
| `icons/*.png` | [Lucide](https://lucide.dev) (ISC licence), the icons of `@area/ui`, drawn at 96 px. Only their shape is used |
| `logos/*.png` | `packages/ui-tokens/logos/png/`, with its rules on the marks of the providers |

A test of `packages/ui-tokens` fails when a logo, the poster font or a color of the design differs
from its copy here. Both fonts are under the
SIL Open Font License 1.1, whose texts are next to them.
