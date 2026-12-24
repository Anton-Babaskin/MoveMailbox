/**
 * Файлы, которые предлагает сайт.
 *
 * Заполняется только после выпуска: размеры и суммы берутся из опубликованных
 * файлов, проверенных на каждой системе. Пока release пуст, публичный сайт не
 * собирается (scripts/check-export.mjs): кнопка, ведущая на 404 или на старую
 * версию, хуже отложенной публикации.
 */
export const platforms = [
  { key: 'windows-amd64', icon: 'win', system: 'Windows', ext: 'zip' },
  { key: 'darwin-arm64', icon: 'mac', system: 'macOS', ext: 'tar.gz' },
  { key: 'darwin-amd64', icon: 'mac', system: 'macOS', ext: 'tar.gz' },
  { key: 'linux-amd64', icon: 'lnx', system: 'Linux', ext: 'tar.gz' },
  { key: 'linux-arm64', icon: 'lnx', system: 'Linux', ext: 'tar.gz' },
] as const;

export type PlatformKey = (typeof platforms)[number]['key'];
export type Release = {
  /** Тег выпуска, например v1.0.0. */
  tag: string;
  files: Record<PlatformKey, { bytes: number; sha256: string }>;
};

export const release: Release | null = null;

const REPOSITORY = 'https://github.com/Anton-Babaskin/MoveMailbox';

export function downloadUrl(tag: string, key: PlatformKey, ext: string): string {
  return `${REPOSITORY}/releases/download/${tag}/movemailbox-${key}-${tag}.${ext}`;
}
