/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL?: string
  readonly VITE_USE_API_STUBS?: string
  /** Полный src iframe из конструктора карт Яндекса (опционально). */
  readonly VITE_YANDEX_MAP_EMBED_SRC?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
