export function basePath(): string {
  const raw = document.querySelector('base')?.getAttribute('href') || '/';
  if (!raw || raw.includes('%WEBCLIP_BASE%')) return '/';
  const url = new URL(raw, location.origin);
  return url.pathname.endsWith('/') ? url.pathname : `${url.pathname}/`;
}

export function appUrl(path: string): string {
  const base = basePath();
  const clean = path.replace(/^\/+/, '');
  return `${base}${clean}`;
}

export function apiUrl(path: string): string {
  return appUrl(`api/${path.replace(/^\/+/, '')}`);
}

export function clipIdFromViewerPath(): string | null {
  const base = basePath();
  const path = location.pathname.startsWith(base)
    ? location.pathname.slice(base.length)
    : location.pathname.replace(/^\/+/, '');
  const match = path.match(/^view\/([^/?#]+)/);
  return match?.[1] ? decodeURIComponent(match[1]) : null;
}

export function revisionFromViewerPath(): number | null {
  const base = basePath();
  const pathname = location.pathname.startsWith(base)
    ? location.pathname.slice(base.length)
    : location.pathname.replace(/^\/+/, '');
  const match = pathname.match(/^view\/[^/?#]+\/(\d+)(?:\/|$)/);
  if (!match?.[1]) return null;
  const revision = Number(match[1]);
  return Number.isSafeInteger(revision) && revision >= 0 ? revision : null;
}
