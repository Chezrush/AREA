/// <reference types="vite/client" />

interface ImportMetaEnv {
  // Base URL of the AREA server, read at build time. See .env.example at the repository root.
  readonly VITE_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
