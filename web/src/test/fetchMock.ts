import { vi } from 'vitest';

/** Stands for the server in every test. Each test says what it answers. */
export const fetchMock = vi.fn<typeof fetch>();
