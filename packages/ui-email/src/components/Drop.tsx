import { palette } from '@area/ui-tokens';
import { radii } from '../theme.ts';
import { Icon } from './Icon.tsx';
import type { IconName } from './icons.ts';

/** What an email is about: the colour of the drop in its head. The title says it in words. */
export type Tone = 'alert' | 'action' | 'info' | 'done';

const tones: Record<Tone, { drop: string; edge: string }> = {
  alert: { drop: palette.grenadine, edge: palette.grenadineCote },
  action: { drop: palette.mandarine, edge: palette.mandarineCote },
  info: { drop: palette.curacao, edge: palette.curacaoCote },
  done: { drop: palette.pistache, edge: palette.pistacheCote },
};

/**
 * The drop of the head of an email, 40px wide, with its highlight and its icon. Where SVG is
 * dropped, the coloured drop remains.
 */
export function MailDrop({ tone, icon }: { tone: Tone; icon: IconName }) {
  const { drop, edge } = tones[tone];
  return (
    <table role="presentation" cellPadding={0} cellSpacing={0}>
      <tbody>
        <tr>
          <td
            style={{
              width: 40,
              height: 40,
              borderRadius: radii.pill,
              backgroundColor: drop,
              boxShadow: `0 2px 0 ${edge}`,
              color: palette.cassis,
              fontSize: 0,
              lineHeight: 0,
            }}
          >
            <svg
              width="40"
              height="40"
              viewBox="0 0 40 40"
              fill="none"
              aria-hidden="true"
              focusable="false"
              style={{ display: 'block' }}
            >
              <path
                d="M5.7 16.9A14.6 14.6 0 0 1 12.6 7.4"
                stroke="#fff"
                strokeOpacity="0.72"
                strokeWidth="2"
              />
              <Icon name={icon} x={11} y={11} />
            </svg>
          </td>
        </tr>
      </tbody>
    </table>
  );
}
