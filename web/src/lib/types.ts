export type ClipKind = 'text' | 'image' | 'file' | 'html' | 'markdown' | 'artifact';

export interface ClipLinks {
  content: string;
  download: string;
  thumbnail?: string;
  viewer?: string;
  revisions?: string;
}

export interface ArtifactSummary {
  description?: string;
  latestRevision: number;
  revisionCount: number;
  entryPath: string;
  entryKind: 'html' | 'markdown' | 'file';
  sourceFormat: 'single' | 'zip';
}

export interface ArtifactRevisionLinks {
  viewer: string;
  content: string;
  download: string;
}

export interface ArtifactRevision {
  artifactId: string;
  revision: number;
  sourceName: string;
  sourceFormat: 'single' | 'zip';
  entryPath: string;
  entryKind: 'html' | 'markdown' | 'file';
  hash: string;
  sourceSize: number;
  extractedSize: number;
  fileCount: number;
  createdAt: string;
  links: ArtifactRevisionLinks;
}

export interface Clip {
  id: string;
  kind: ClipKind;
  title: string;
  contentPreview: string;
  mimeType?: string;
  fileName?: string;
  fileSize?: number;
  createdAt: string;
  updatedAt?: string;
  expiresAt?: string;
  pinnedAt?: string;
  rank: number;
  artifact?: ArtifactSummary;
  links: ClipLinks;
  previewHydrated?: boolean;
  previewTrimmed?: boolean;
}

export type ClipPayload = Omit<Clip, 'title' | 'contentPreview'> & {
  title?: string;
  contentPreview?: string;
};

export interface Config {
  name: string;
  description: string;
  basePath: string;
  maxTextBytes: number;
  maxFileBytes: number;
  defaultPageLimit: number;
  maxPageLimit: number;
  version: string;
  commit: string;
  buildDate: string;
  autoUpdate: boolean;
  updateRepository: string;
  serverTime: string;
}

export interface ListResponse {
  items: Clip[];
  nextCursor: string;
  hasMore: boolean;
  total: number;
  serverTime: string;
}

export interface BatchTextContentResponse {
  items: Array<{ id: string; content: string }>;
  omitted: Array<{ id: string; reason: 'not_found' | 'not_text' | 'too_large' | 'total_limit' | 'unavailable' }>;
}

export interface Settings {
  idleClose: 'off' | '2m';
  thumbnailMode: 'original' | 'compressed' | 'off';
  olderThan: 'off' | '1h' | '24h' | '7d' | '30d' | 'custom';
  customOlderThan: string;
  pageSize: number;
  showFullNames: boolean;
  uploadConcurrency: number;
  showUploadProgress: boolean;
  autoReloadUpdates: boolean;
}
