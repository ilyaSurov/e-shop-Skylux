/** Публичные файлы с бэкенда (/files/...) и статика витрины (/images/...). */
export function resolveMediaUrl(path?: string | null): string {
  if (!path) return ''
  if (path.startsWith('http://') || path.startsWith('https://')) {
    return path
  }
  return path
}

export function isUploadedMedia(path: string): boolean {
  return path.startsWith('/files/')
}
