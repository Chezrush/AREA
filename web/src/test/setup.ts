import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, beforeEach, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { fetchMock } from './fetchMock';

// The API client keeps the fetch it finds when it is imported, so the stub must come first.
vi.stubGlobal('fetch', fetchMock);

// Every test starts in English with empty storage, whatever the machine's language.
beforeEach(async () => {
  fetchMock
    .mockReset()
    .mockRejectedValue(new Error('This test calls the API without a mocked answer'));
  localStorage.clear();
  await i18n.changeLanguage('en');
});

afterEach(() => {
  cleanup();
});
