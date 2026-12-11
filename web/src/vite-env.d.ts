/// <reference types="vite/client" />

interface ImportMetaEnv {
  // Base URL of the AREA API, read at build time. See web/.env.example.
  readonly VITE_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
