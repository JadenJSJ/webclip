import type { Config, ListResponse } from './types';

export interface QueuedTextPaste {
  id: string;
  content: string;
  expiresAt?: string;
  createdAt: string;
}

function key(name: string) {
  return `webclip:${location.pathname}:${name}`;
}

function read<T>(name: string): T | null {
  try {
    const value = localStorage.getItem(key(name));
    return value ? (JSON.parse(value) as T) : null;
  } catch {
    return null;
  }
}

function write(name: string, value: unknown) {
  try {
    localStorage.setItem(key(name), JSON.stringify(value));
  } catch {
    // Cache persistence is best-effort, including in private browsing modes.
  }
}

export function loadCachedList() {
  return read<ListResponse>('clips');
}

export function saveCachedList(list: ListResponse) {
  write('clips', list);
}

export function loadCachedConfig() {
  return read<Config>('config');
}

export function saveCachedConfig(config: Config) {
  write('config', config);
}

export function queuedTextPastes() {
  return read<QueuedTextPaste[]>('queued-text') || [];
}

export function queueTextPaste(content: string, expiresAt?: string) {
  const paste: QueuedTextPaste = {
    id: `offline-${crypto.randomUUID()}`,
    content,
    expiresAt,
    createdAt: new Date().toISOString(),
  };
  write('queued-text', [...queuedTextPastes(), paste]);
  return paste;
}

export function removeQueuedTextPaste(id: string) {
  write('queued-text', queuedTextPastes().filter((paste) => paste.id !== id));
}
