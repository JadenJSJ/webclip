import type { Clip, ClipKind } from './types';

type ClipDescriptor = {
  kind: ClipKind;
  mimeType?: string;
  fileName?: string;
  title?: string;
};

export function isImageClip(clip: ClipDescriptor) {
  return clip.kind === 'image' || clip.mimeType?.startsWith('image/');
}

export function isAudioClip(clip: ClipDescriptor) {
  return clip.mimeType?.startsWith('audio/');
}

export function isVideoClip(clip: ClipDescriptor) {
  return clip.mimeType?.startsWith('video/');
}

export function isMediaPreviewClip(clip: ClipDescriptor) {
  return isImageClip(clip) || isAudioClip(clip) || isVideoClip(clip);
}

export function isTextLikeClip(clip: ClipDescriptor) {
  if (clip.kind === 'artifact') return false;
  return clip.kind === 'text' || clip.kind === 'html' || clip.kind === 'markdown' || clip.mimeType?.startsWith('text/');
}

export function isMarkdownClip(clip: ClipDescriptor) {
  const mimeType = clip.mimeType?.toLowerCase().split(';', 1)[0].trim();
  return clip.kind === 'markdown' || mimeType === 'text/markdown' || mimeType === 'text/x-markdown';
}

export function isArtifactMarkdown(clip: Clip) {
  return clip.kind === 'artifact' && clip.artifact?.entryKind === 'markdown';
}

export function hasTextPreview(clip: Clip) {
  return isTextLikeClip(clip) || isMarkdownClip(clip) || isArtifactMarkdown(clip);
}

export function compareClips(a: Clip, b: Clip) {
  const aPinned = Boolean(a.pinnedAt);
  const bPinned = Boolean(b.pinnedAt);
  if (aPinned !== bPinned) return aPinned ? -1 : 1;
  const aSortTime = aPinned ? a.pinnedAt || '' : a.createdAt.slice(0, 10);
  const bSortTime = bPinned ? b.pinnedAt || '' : b.createdAt.slice(0, 10);
  if (aSortTime !== bSortTime) return bSortTime.localeCompare(aSortTime);
  if (a.rank !== b.rank) return b.rank - a.rank;
  if (a.createdAt !== b.createdAt) return b.createdAt.localeCompare(a.createdAt);
  return b.id.localeCompare(a.id);
}

export function previewLines(content: string, maxLines = 15) {
  return content.replaceAll('\r\n', '\n').split('\n').slice(0, maxLines).join('\n').trimEnd();
}

export function previewWasTrimmed(content: string, maxLines = 15) {
  return content.replaceAll('\r\n', '\n').trimEnd().split('\n').length > maxLines;
}

export function extensionLabel(clip: Clip) {
  if (clip.kind === 'artifact') return `R${clip.artifact?.latestRevision ?? 0}`;
  const source = clip.fileName || clip.kind;
  const extension = source.includes('.') ? source.split('.').pop() || clip.kind : clip.kind;
  return extension.slice(0, 6).toUpperCase();
}
