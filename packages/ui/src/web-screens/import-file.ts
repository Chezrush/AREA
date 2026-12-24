/**
 * The `.area.json` file of this screen: what an export writes and what an import accepts. The
 * checksum only shows an accidental or careless change: the server checks the file again.
 */
export const knownServices = [
  'github',
  'discord',
  'gmail',
  'calendar',
  'todo',
  'spotify',
  'twitch',
  'webhook',
] as const;

export interface AreaFile {
  name: string;
  steps: readonly { service: string }[];
  condition: boolean;
}

export type Refusal =
  | { reason: 'syntax' }
  | { reason: 'shape' }
  | { reason: 'service'; step: number; value: string }
  | { reason: 'checksum' };

/** FNV-1a. */
function checksum(text: string): string {
  let hash = 0x811c9dc5;
  for (let i = 0; i < text.length; i++) {
    hash ^= text.charCodeAt(i);
    hash = Math.imul(hash, 0x01000193);
  }
  return (hash >>> 0).toString(16);
}

const signed = ({ name, steps, condition }: AreaFile) => JSON.stringify({ name, steps, condition });

export const writeAreaFile = (area: AreaFile): string =>
  JSON.stringify({ ...area, checksum: checksum(signed(area)) }, null, 2);

export function readAreaFile(text: string): { area: AreaFile } | { refusals: Refusal[] } {
  let data: Partial<AreaFile & { checksum: string }>;
  try {
    data = JSON.parse(text) ?? {};
  } catch {
    return { refusals: [{ reason: 'syntax' }] };
  }
  const { name, steps, condition } = data;
  if (
    typeof name !== 'string' ||
    typeof condition !== 'boolean' ||
    !Array.isArray(steps) ||
    !steps.every((step) => typeof step?.service === 'string')
  ) {
    return { refusals: [{ reason: 'shape' }] };
  }
  const area = { name, steps, condition };
  const refusals: Refusal[] = [];
  if (data.checksum !== checksum(signed(area))) refusals.push({ reason: 'checksum' });
  for (const [i, step] of steps.entries()) {
    if (!(knownServices as readonly string[]).includes(step.service)) {
      refusals.push({ reason: 'service', step: i + 1, value: step.service });
    }
  }
  return refusals.length === 0 ? { area } : { refusals };
}
