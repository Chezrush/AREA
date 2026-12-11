import { render } from '@testing-library/react';
import { Button, ListBox, ListBoxItem, Popover, Select, SelectValue } from 'react-aria-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import securityHeaders from '../../nginx/security-headers.conf?raw';

// React Aria adds its scroll-locking style only on iOS WebKit: pretend to be an iPhone so this test
// sees it too. jsdom's user agent already says AppleWebKit.
Object.defineProperty(navigator, 'platform', { value: 'iPhone', configurable: true });

async function sha256(text: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  return `sha256-${btoa(String.fromCharCode(...new Uint8Array(digest)))}`;
}

function allowedStyleHashes(): string[] {
  const styleSrc = /style-src ([^;]+);/.exec(securityHeaders)?.[1] ?? '';
  return [...styleSrc.matchAll(/'(sha256-[^']+)'/g)].map((match) => match[1] ?? '');
}

describe('Content-Security-Policy', () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it('allows every <style> element React Aria injects, and nothing more', async () => {
    // React Aria skips its touch-action style when NODE_ENV is "test".
    vi.stubEnv('NODE_ENV', 'development');
    render(
      <Select defaultOpen aria-label="probe">
        <Button>
          <SelectValue />
        </Button>
        <Popover>
          <ListBox>
            <ListBoxItem id="a">a</ListBoxItem>
          </ListBox>
        </Popover>
      </Select>,
    );

    const injected = [...document.head.querySelectorAll('style')].map((style) => style.textContent);
    const hashes = await Promise.all(injected.map(sha256));

    expect(injected).toHaveLength(2);
    expect(hashes.sort()).toEqual(allowedStyleHashes().sort());
  });
});
