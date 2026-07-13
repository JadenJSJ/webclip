import { apiUrl } from './url';
import { normalizeClip } from './api';
import type { Clip, ClipPayload } from './types';

export type UploadJobStatus = 'queued' | 'uploading' | 'completed' | 'failed';

export interface UploadJob {
  id: string;
  file?: File;
  fileName: string;
  remote?: boolean;
  expiresAt?: string;
  totalBytes: number;
  uploadedBytes: number;
  progress: number;
  status: UploadJobStatus;
  speedBps: number;
  error?: string;
  completedClip?: Clip;
  startedAt?: number;
  speedSampleAt: number;
  speedSampleBytes: number;
  xhr?: XMLHttpRequest;
  removeTimer?: number;
}

export function uploadFile(
  id: string,
  file: File,
  expiresAt: string | undefined,
  onProgress: (loaded: number) => void,
): { promise: Promise<Clip>; xhr: XMLHttpRequest } {
  const form = new FormData();
  form.set('uploadId', id);
  form.set('fileSize', String(file.size));
	form.set('expiresAt', expiresAt ?? '');
  form.append('files', file);

  const xhr = new XMLHttpRequest();
  const promise = new Promise<Clip>((resolve, reject) => {
    xhr.open('POST', apiUrl('clips/files'));
    xhr.responseType = 'json';
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(Math.min(file.size, event.loaded));
    };
    xhr.onload = () => {
      if (xhr.status < 200 || xhr.status >= 300) {
        reject(new Error(errorMessage(xhr)));
        return;
      }
      const data = xhr.response as { items?: ClipPayload[] } | null;
      const clip = data?.items?.[0];
      if (!clip) {
        reject(new Error('Upload response did not include a clip'));
        return;
      }
      resolve(normalizeClip(clip));
    };
    xhr.onerror = () => reject(new Error('Network upload failed'));
    xhr.onabort = () => reject(new DOMException('Upload cancelled', 'AbortError'));
    xhr.send(form);
  });

  return { promise, xhr };
}

function errorMessage(xhr: XMLHttpRequest) {
  if (typeof xhr.response === 'object' && xhr.response) {
    const response = xhr.response as { error?: unknown; message?: unknown };
    if (typeof response.error === 'string') return response.error;
    if (typeof response.message === 'string') return response.message;
  }
  if (typeof xhr.responseText === 'string' && xhr.responseText) return xhr.responseText;
  return xhr.statusText || 'Upload failed';
}
