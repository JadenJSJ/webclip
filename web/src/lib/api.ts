import { apiUrl } from './url';
import type { ArtifactRevision, BatchTextContentResponse, Clip, ClipPayload, Config, ListResponse } from './types';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(apiUrl(path), {
    ...init,
    headers: {
      ...(init?.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }),
      ...(init?.headers || {}),
    },
  });
  if (!response.ok) {
	const text = await response.text();
	let message = text;
	try {
		const body = JSON.parse(text) as { error?: unknown };
		if (typeof body.error === 'string') message = body.error;
	} catch {}
	throw new Error(message || response.statusText);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

export function getConfig() {
  return request<Config>('config');
}

export function listClips(params: { limit: number; cursor?: string; type?: string; olderThan?: string }, signal?: AbortSignal) {
  const query = new URLSearchParams();
  query.set('limit', String(params.limit));
  if (params.cursor) query.set('cursor', params.cursor);
  if (params.type && params.type !== 'all') query.set('type', params.type);
  if (params.olderThan && params.olderThan !== 'off') query.set('olderThan', params.olderThan);
	return request<Omit<ListResponse, 'items'> & { items: ClipPayload[] }>(`clips?${query.toString()}`, { signal }).then((response) => ({
    ...response,
    items: response.items.map(normalizeClip),
  }));
}

export function getTextContentBatch(ids: string[], signal?: AbortSignal) {
  return request<BatchTextContentResponse>('clips/content-batch', {
    method: 'POST',
    body: JSON.stringify({ ids }),
    signal,
  });
}

export function createText(content: string, expiresAt?: string) {
	return request<ClipPayload>('clips/text', { method: 'POST', body: JSON.stringify({ content, expiresAt: expiresAt ?? '' }) }).then(normalizeClip);
}

export function createArtifact(file: File, metadata: { title?: string; description?: string; expiresAt?: string }) {
  const form = new FormData();
  form.set('file', file);
  if (metadata.title) form.set('title', metadata.title);
  if (metadata.description) form.set('description', metadata.description);
  if (metadata.expiresAt !== undefined) form.set('expiresAt', metadata.expiresAt);
  return request<ClipPayload>('artifacts', { method: 'POST', body: form }).then(normalizeClip);
}

export function getArtifact(id: string) {
  return request<ClipPayload>(`artifacts/${encodeURIComponent(id)}`).then(normalizeClip);
}

export function patchArtifact(id: string, patch: { title?: string; description?: string; expiresAt?: string }) {
  return request<ClipPayload>(`artifacts/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify(patch) }).then(normalizeClip);
}

export function createArtifactRevision(id: string, file: File) {
  const form = new FormData();
  form.set('file', file);
  return request<{ artifact: ClipPayload; revision: ArtifactRevision }>(`artifacts/${encodeURIComponent(id)}/revisions`, {
    method: 'POST',
    body: form,
  }).then((response) => ({ ...response, artifact: normalizeClip(response.artifact) }));
}

export function listArtifactRevisions(id: string) {
  return request<{ items: ArtifactRevision[] }>(`artifacts/${encodeURIComponent(id)}/revisions`);
}

export function restoreArtifactRevision(id: string, revision: number) {
  return request<{ artifact: ClipPayload; revision: ArtifactRevision }>(
    `artifacts/${encodeURIComponent(id)}/revisions/${revision}/restore`,
    { method: 'POST' },
  ).then((response) => ({ ...response, artifact: normalizeClip(response.artifact) }));
}

export function getClip(id: string) {
  return request<ClipPayload>(`clips/${encodeURIComponent(id)}`).then(normalizeClip);
}

export function patchClip(id: string, patch: { expiresAt?: string }) {
  return request<ClipPayload>(`clips/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: JSON.stringify(patch),
  }).then(normalizeClip);
}

export function pinClip(id: string, pinned: boolean) {
  return request<ClipPayload>(`clips/${encodeURIComponent(id)}/pin`, {
    method: 'PATCH',
    body: JSON.stringify({ pinned }),
  }).then(normalizeClip);
}

export function rankClip(id: string, rank: number) {
  return request<ClipPayload>(`clips/${encodeURIComponent(id)}/rank`, {
    method: 'PATCH',
    body: JSON.stringify({ rank }),
  }).then(normalizeClip);
}

export function deleteClip(id: string) {
  return request<void>(`clips/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

export function restoreClip(id: string) {
  return request<ClipPayload>(`clips/${encodeURIComponent(id)}/restore`, { method: 'POST' }).then(normalizeClip);
}

export function normalizeClip(clip: ClipPayload): Clip {
  if (!clip.links) throw new Error('Clip response did not include links');
  const title = clip.title || clip.fileName || (clip.kind === 'text' ? 'Text clip' : 'Clip');
  return {
    ...clip,
    title,
    contentPreview: clip.contentPreview || '',
    links: clip.links,
  };
}
