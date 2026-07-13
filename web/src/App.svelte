<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte';
  import Loader from '@lucide/svelte/icons/loader';
  import { HugeiconsIcon } from '@hugeicons/svelte';
  import {
    Archive03Icon,
    ClipboardPasteIcon,
    Download02Icon,
    FileCodeIcon,
    FileRemoveIcon,
    Link02Icon,
    More02Icon,
    RefreshIcon,
    Settings02Icon,
    Upload03Icon,
  } from '@hugeicons/core-free-icons';

  import { createArtifact, createArtifactRevision, createText, deleteClip, getClip, getConfig, getTextContentBatch, listArtifactRevisions, listClips, normalizeClip, patchClip, restoreArtifactRevision, restoreClip } from './lib/api';
  import { appUrl, apiUrl, basePath, clipIdFromViewerPath, revisionFromViewerPath } from './lib/url';
  import { loadCachedConfig, loadCachedList, queueTextPaste, queuedTextPastes, removeQueuedTextPaste, saveCachedConfig, saveCachedList } from './lib/offline';
  import { loadSettings, olderThanValue, saveSettings } from './lib/settings';
  import { registerServiceWorker } from './lib/pwa';
  import { uploadFile, type UploadJob } from './lib/upload';
  import { artifactMarkdownDocument } from './lib/artifact-viewer';
  import { compareClips, hasTextPreview, isArtifactMarkdown, isAudioClip, isImageClip, isMarkdownClip, isMediaPreviewClip, isTextLikeClip, isVideoClip, previewLines, previewWasTrimmed } from './lib/clip';
  import { customRelativeExpiry, detectCustomExpiry, detectExpiryPreset, expiresAtForValue, expiryLabel, expiryProgress as calculateExpiryProgress, isExpiryUrgent as expiryIsUrgent, isoFromLocalDateTime, localDateTimeValue, ttlOptions, type ExpiryUnit } from './lib/expiry';
  import { formatBytes } from './lib/format';
  import type { Toast } from './lib/toast';
  import ActionIcon from './components/ActionIcon.svelte';
  import AppStyles from './components/AppStyles.svelte';
  import SmartFilename from './components/SmartFilename.svelte';
  import Viewer from './components/Viewer.svelte';
  import ToastStack from './components/ToastStack.svelte';
  import ArtifactHistory from './components/ArtifactHistory.svelte';
  import ArtifactDialog from './components/ArtifactDialog.svelte';
  import SettingsDialog from './components/SettingsDialog.svelte';
  import ExpiryDialog from './components/ExpiryDialog.svelte';
  import MediaPreview from './components/MediaPreview.svelte';
  import ClipCard from './components/ClipCard.svelte';
  import type { ArtifactRevision, Clip, ClipPayload, Config, Settings } from './lib/types';

  let viewerId = clipIdFromViewerPath();
  let viewerRevision = revisionFromViewerPath();
  let config: Config | null = null;
  let clips: Clip[] = [];
  let nextCursor = '';
  let hasMore = false;
  let totalClips = 0;
  let loading = false;
  let initialLoadPending = true;
  let cachedClipsNeedValidation = false;
  let loadingMore = false;
  let uploadActive = false;
  let filePickerActive = false;
  let wakeLockActive = false;
  let realtimeConnected = false;
  let realtimePollTimer: number | undefined;
  let dragDepth = 0;
  let composer = '';
  let selectedTTL = 'never';
  let fileInput: HTMLInputElement;
  let settingsOpen = false;
  let overflowOpen = false;
  let artifactDialogOpen = false;
  let artifactDialogTab: 'publish' | 'setup' = 'publish';
  let artifactFile: File | null = null;
  let artifactTitle = '';
  let artifactDescription = '';
  let artifactSubmitting = false;
  let artifactRevisionInput: HTMLInputElement;
  let artifactRevisionTarget: Clip | null = null;
  let artifactHistoryClip: Clip | null = null;
  let artifactRevisions: ArtifactRevision[] = [];
  let artifactHistoryLoading = false;
  let artifactRestoringRevision: number | null = null;
  type ModalKind = 'artifact' | 'settings' | 'expiry' | 'preview' | 'history';
  type ModalHistoryState = { kind: ModalKind; id?: string; tab?: 'publish' | 'setup' };
  let settings: Settings = loadSettings();
  let eventSource: EventSource | null = null;
  let idleTimer: number | undefined;
  let viewerClip: Clip | null = null;
  let viewerSrc = '';
  let viewerHTML = '';
  let viewerSrcdoc = '';
  let viewerText = '';
  let viewerDownload = '';
  let viewerMode: 'loading' | 'error' | 'frame' | 'markdown' | 'artifact-markdown' | 'text' = 'loading';
  let previewClip: Clip | null = null;
  let expiryEditorClip: Clip | null = null;
  let expiryEditorMode: 'relative' | 'exact' = 'relative';
  let expiryRelativeMode: 'preset' | 'custom' = 'preset';
  let expiryPreset = '1h';
  let expiryCustomAmount = 1;
  let expiryCustomUnit: ExpiryUnit = 'h';
  let expiryExact = '';
  let expirySubmitting = false;
  let markdownOn: string[] = [];
  let previewTextById: Record<string, string> = {};
  let trimmedPreviewIds: string[] = [];
  let checkedActionKeys: string[] = [];
  let deletingClipIds: string[] = [];
  let uploadJobs: UploadJob[] = [];
  let ignoredUploadIds: string[] = [];
  const actionCheckTimers: Record<string, number> = {};
  const toastTimers: Record<string, number> = {};
  let realtimeToastId = '';
  let toasts: Toast[] = [];
  let nowMs = Date.now();
  let clockTimer: number | undefined;
  let wakeLockSentinel: WakeLockSentinel | null = null;
  let markdownRenderer: typeof import('./lib/markdown') | null = null;
  let markdownRendererPromise: Promise<typeof import('./lib/markdown')> | null = null;
  let refreshController: AbortController | null = null;
  let loadMoreSentinel: HTMLDivElement;
  let loadMoreObserver: IntersectionObserver | null = null;
  let viewerLoadVersion = 0;
  type ConnectionTone = 'idle' | 'busy' | 'live';
  let connectionTone: ConnectionTone = 'idle';
  let connectionLabel = 'Disconnected';
  const pendingTextBatchIDs = new Set<string>();
  const omittedTextBatchIDs = new Set<string>();
  const rememberedTextContent = new Map<string, string>();
  const rememberedTextOrder: string[] = [];
  const maxRememberedTextLength = 256 << 10;
  const maxRememberedTextTotalLength = 8 << 20;
  let rememberedTextTotalLength = 0;

  $: saveSettings(settings);
  $: olderThan = olderThanValue(settings);
  $: connectionTone = uploadActive || wakeLockActive || filePickerActive ? 'busy' : eventSource && realtimeConnected ? 'live' : 'idle';
  $: connectionLabel = connectionTone === 'busy' ? 'Pending' : connectionTone === 'live' ? 'Connected' : 'Disconnected';
  $: updateModalScrollLock(Boolean(artifactDialogOpen || settingsOpen || expiryEditorClip || previewClip || artifactHistoryClip));

  onMount(async () => {
    registerServiceWorker();
    if (!viewerId) restoreCachedClips();
    void loadConfig();
    window.addEventListener('popstate', handleLocationChange);
    connectEvents();
    if (viewerId) await loadViewer(viewerId);
    else await refresh();
    window.addEventListener('pointerdown', resetIdle, { passive: true });
    window.addEventListener('keydown', resetIdle);
    window.addEventListener('keydown', handleModalKeydown);
    window.addEventListener('paste', handlePaste);
    window.addEventListener('dragenter', handleDragEnter);
    window.addEventListener('dragover', handleDragOver);
    window.addEventListener('dragleave', handleDragLeave);
    window.addEventListener('drop', handleDrop);
    window.addEventListener('online', handleNetworkOnline);
    window.addEventListener('webclip:update-ready', handleAppUpdateReady);
    document.addEventListener('visibilitychange', handleVisibility);
    // Expiry labels are minute/hour/day buckets; a 15-second clock keeps them
    // timely without invalidating every visible card once per second.
    clockTimer = window.setInterval(() => (nowMs = Date.now()), 15_000);
    realtimePollTimer = window.setInterval(syncRealtimeState, 1000);
    void flushQueuedTextPastes();
  });

  onDestroy(() => {
    eventSource?.close();
    refreshController?.abort();
    releaseWakeLock();
    window.removeEventListener('pointerdown', resetIdle);
    window.removeEventListener('keydown', resetIdle);
    window.removeEventListener('keydown', handleModalKeydown);
    window.removeEventListener('paste', handlePaste);
    window.removeEventListener('dragenter', handleDragEnter);
    window.removeEventListener('dragover', handleDragOver);
    window.removeEventListener('dragleave', handleDragLeave);
    window.removeEventListener('drop', handleDrop);
    window.removeEventListener('online', handleNetworkOnline);
    window.removeEventListener('webclip:update-ready', handleAppUpdateReady);
    window.removeEventListener('popstate', handleLocationChange);
    document.removeEventListener('visibilitychange', handleVisibility);
    loadMoreObserver?.disconnect();
    if (idleTimer) window.clearTimeout(idleTimer);
    if (clockTimer) window.clearInterval(clockTimer);
    if (realtimePollTimer) window.clearInterval(realtimePollTimer);
    Object.values(actionCheckTimers).forEach((timer) => window.clearTimeout(timer));
    Object.values(toastTimers).forEach((timer) => window.clearTimeout(timer));
    uploadJobs.forEach((job) => {
      job.xhr?.abort();
      if (job.removeTimer) window.clearTimeout(job.removeTimer);
    });
    document.documentElement.classList.remove('modal-open');
    document.body.classList.remove('modal-open');
  });

  async function refresh() {
	refreshController?.abort();
	const controller = new AbortController();
	refreshController = controller;
    loading = true;
    try {
		const page = await listClips({ limit: settings.pageSize, olderThan }, controller.signal);
      const cachedByID = new Map(clips.map((clip) => [clip.id, clip]));
      const pageItems = page.items.map((clip) => {
        const cached = cachedByID.get(clip.id);
        if (!cached?.previewHydrated) return clip;
        if (clip.kind === 'artifact' && cached.artifact?.latestRevision !== clip.artifact?.latestRevision) return clip;
        return {
          ...clip,
          contentPreview: cached.contentPreview,
          previewHydrated: true,
          previewTrimmed: cached.previewTrimmed,
        };
      });
      const previousClips = cachedClipsNeedValidation ? [] : clips;
      const preservePagination = previousClips.length > pageItems.length && (hasMore || nextCursor);
      clips = [...pageItems, ...previousClips.filter((clip) => !pageItems.some((item) => item.id === clip.id))];
      totalClips = page.total;
      cachedClipsNeedValidation = false;
      if (!preservePagination) {
        nextCursor = page.nextCursor;
        hasMore = page.hasMore;
      }
		void hydrateMissingTextPreviews(pageItems, controller.signal);
      cacheClips();
		dismissToast('offline-cached-clips');
	} catch (error) {
		if (!(error instanceof DOMException && error.name === 'AbortError')) pushToast('error', 'Unable to refresh clips');
    } finally {
		if (refreshController === controller) {
			refreshController = null;
			loading = false;
			initialLoadPending = false;
			await tick();
			watchLoadMore();
		}
    }
  }

  async function loadConfig() {
    try {
      config = await getConfig();
      saveCachedConfig(config);
	  dismissToast('offline-cached-clips');
    } catch {
      config = loadCachedConfig();
      pushToast('error', config ? 'Offline: showing cached clips' : 'Unable to load server configuration', 0, {
        id: 'offline-cached-clips',
        persist: true,
      });
    }
  }

  async function loadMore() {
    if (!hasMore || loading) return;
    loading = true;
    loadingMore = true;
    try {
      const page = await listClips({ limit: settings.pageSize, cursor: nextCursor, olderThan });
      const seen = new Set(clips.map((clip) => clip.id));
      const newItems = page.items.filter((clip) => !seen.has(clip.id));
      clips = [...clips, ...newItems];
      nextCursor = page.nextCursor;
      hasMore = page.hasMore;
	  totalClips = page.total;
      void hydrateMissingTextPreviews(newItems);
      cacheClips();
    } catch {
      pushToast('error', 'Unable to load more clips');
    } finally {
      loadingMore = false;
      loading = false;
		await tick();
		watchLoadMore();
    }
  }

  function watchLoadMore() {
    loadMoreObserver?.disconnect();
    if (!loadMoreSentinel || !hasMore || loading) return;
    loadMoreObserver = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) void loadMore();
      },
      { rootMargin: '360px 0px' },
    );
    loadMoreObserver.observe(loadMoreSentinel);
  }

  async function submitText() {
    const content = composer.trim();
    if (!content) return false;
    await createOrQueueText(content, expiresAtForTTL());
    composer = '';
    return true;
  }

  async function pasteOrSubmitText() {
    if (composer.trim()) {
      return submitText();
    }
    try {
      let files: File[] = [];
      try {
        files = await clipboardFiles();
      } catch {
        // Some browsers expose readText without the binary Clipboard API.
        // Keep the text-only path working in that case.
      }
      if (files.length) {
        await submitFiles(files);
        return true;
      }
      const text = (await navigator.clipboard.readText()).trim();
      if (!text) return false;
      await createOrQueueText(text, expiresAtForTTL());
      return true;
    } catch {
      pushToast('error', 'Clipboard paste failed');
      return false;
    }
  }

  async function openFilePicker() {
    filePickerActive = true;
    void acquireWakeLock();
    window.addEventListener('focus', handleFilePickerFocusReturn, { once: true });
    fileInput.click();
  }

  async function handleFilePickerFocusReturn() {
    await tick();
    window.setTimeout(() => {
      if (uploadActive) return;
      filePickerActive = false;
      releaseWakeLock();
    }, 250);
  }

  async function submitFiles(files: FileList | File[] | null) {
    if (!files?.length) {
      filePickerActive = false;
      await releaseWakeLock();
      return;
    }
    filePickerActive = false;
    await acquireWakeLock();
    enqueueUploads(Array.from(files), expiresAtForTTL());
    if (fileInput) fileInput.value = '';
  }

  function openArtifactDialog(tab: 'publish' | 'setup' = 'publish', recordHistory = true) {
    overflowOpen = false;
    artifactDialogTab = tab;
    artifactDialogOpen = true;
    if (recordHistory) pushModalHistory({ kind: 'artifact', tab });
    if (tab === 'publish') {
      artifactFile = null;
      artifactTitle = '';
      artifactDescription = '';
    }
  }

  function closeArtifactDialog() {
    if (artifactSubmitting) return;
    closeModal('artifact');
  }

  function selectArtifactFile(files: FileList | null) {
    artifactFile = files?.[0] || null;
    if (artifactFile && !artifactTitle) {
      artifactTitle = artifactFile.name.replace(/\.(html?|markdown|md|zip)$/i, '');
    }
  }

  async function publishArtifact() {
    if (!artifactFile || artifactSubmitting) return;
    artifactSubmitting = true;
    try {
      const artifact = await createArtifact(artifactFile, {
        title: artifactTitle.trim() || undefined,
        description: artifactDescription.trim() || undefined,
        expiresAt: expiresAtForTTL() || '',
      });
      mergeClip(artifact);
      closeModal('artifact');
      pushToast('success', `Published revision ${artifact.artifact?.latestRevision ?? 0}`);
      try {
        await writeClipboardText(new URL(artifact.links.viewer || artifact.links.content, location.origin).toString());
      } catch {
        // Publishing succeeded even when browser clipboard permission is unavailable.
      }
    } catch (error) {
      pushToast('error', error instanceof Error ? error.message : 'Artifact publish failed');
    } finally {
      artifactSubmitting = false;
    }
  }

  function chooseArtifactRevision(clip: Clip) {
    artifactRevisionTarget = clip;
    artifactRevisionInput.click();
  }

  async function uploadArtifactRevision(files: FileList | null) {
    const file = files?.[0];
    const target = artifactRevisionTarget;
    artifactRevisionInput.value = '';
    if (!file || !target) return;
    try {
      const result = await createArtifactRevision(target.id, file);
      mergeClip(result.artifact);
      if (artifactHistoryClip?.id === target.id) {
        artifactHistoryClip = result.artifact;
        await loadArtifactHistory(result.artifact);
      }
      pushToast('success', `Published revision ${result.revision.revision}`);
    } catch (error) {
      pushToast('error', error instanceof Error ? error.message : 'Revision upload failed');
    } finally {
      artifactRevisionTarget = null;
    }
  }

  async function loadArtifactHistory(clip: Clip, recordHistory = true) {
    artifactHistoryClip = clip;
    if (recordHistory) pushModalHistory({ kind: 'history', id: clip.id });
    artifactHistoryLoading = true;
    try {
      artifactRevisions = (await listArtifactRevisions(clip.id)).items;
    } catch {
      artifactRevisions = [];
      pushToast('error', 'Unable to load artifact history');
    } finally {
      artifactHistoryLoading = false;
    }
  }

  async function restoreArtifactVersion(revision: ArtifactRevision) {
    if (!artifactHistoryClip || artifactRestoringRevision !== null) return;
    artifactRestoringRevision = revision.revision;
    try {
      const result = await restoreArtifactRevision(artifactHistoryClip.id, revision.revision);
      mergeClip(result.artifact);
      artifactHistoryClip = result.artifact;
      await loadArtifactHistory(result.artifact);
      pushToast('success', `Restored as revision ${result.revision.revision}`);
    } catch {
      pushToast('error', 'Unable to restore revision');
    } finally {
      artifactRestoringRevision = null;
    }
  }

  function webclipBaseURL() {
    return new URL(basePath(), location.origin).toString();
  }

  function enqueueUploads(files: File[], expiresAt?: string) {
    const accepted: UploadJob[] = [];
    let rejected = 0;
    const emptyFiles: File[] = [];
    for (const file of files) {
      if (file.size === 0) {
        emptyFiles.push(file);
        continue;
      }
      if (config?.maxFileBytes && file.size > config.maxFileBytes) {
        rejected += 1;
        continue;
      }
      accepted.push({
        id: crypto.randomUUID(),
        file,
        fileName: file.name,
        expiresAt,
        totalBytes: file.size,
        uploadedBytes: 0,
        progress: 0,
        status: 'queued',
        speedBps: 0,
        speedSampleAt: performance.now(),
        speedSampleBytes: 0,
      });
    }
    if (accepted.length) {
      uploadActive = true;
      uploadJobs = [...uploadJobs, ...accepted];
      pushToast('info', accepted.length === 1 ? 'File queued' : `${accepted.length} files queued`, 3500);
      pumpUploads();
    }
    if (rejected) pushToast('error', rejected === 1 ? 'File exceeds upload limit' : `${rejected} files exceed upload limit`);
    if (emptyFiles.length) {
      const clipboardImage = emptyFiles.length === 1 && emptyFiles[0].name.startsWith('clipboard-');
      pushToast(
        'error',
        clipboardImage
          ? 'Clipboard image is empty and were not uploaded'
          : emptyFiles.length === 1
            ? `${emptyFiles[0].name} is empty and were not uploaded`
            : `${emptyFiles.length} empty files were not uploaded`,
        0,
        { persist: true },
      );
    }
    if (!accepted.length) void releaseWakeLock();
  }

  function uploadConcurrency() {
    return Math.max(1, Math.min(6, Math.floor(Number(settings.uploadConcurrency) || 1)));
  }

  function pumpUploads() {
    const active = uploadJobs.filter((job) => job.status === 'uploading').length;
    const slots = Math.max(0, uploadConcurrency() - active);
    if (!slots) return;
    for (const job of uploadJobs.filter((item) => item.status === 'queued').slice(0, slots)) {
      void runUploadJob(job.id);
    }
  }

  async function runUploadJob(id: string) {
    const job = uploadJobs.find((item) => item.id === id);
    if (!job || job.status !== 'queued') return;
    const speedSampleAt = performance.now();
    updateUploadJob(id, {
      status: 'uploading',
      startedAt: Date.now(),
      speedSampleAt,
      speedSampleBytes: job.uploadedBytes,
      error: undefined,
    });
    const current = uploadJobs.find((item) => item.id === id);
    if (!current) return;
    if (!current.file) return;
    const { promise, xhr } = uploadFile(id, current.file, current.expiresAt, (loaded) => updateUploadProgress(id, loaded, current.totalBytes, current.fileName));
    updateUploadJob(id, { xhr });
    try {
      const clip = await promise;
      updateUploadJob(id, {
        status: 'completed',
        uploadedBytes: current.totalBytes,
        progress: 1,
        speedBps: 0,
        xhr: undefined,
        completedClip: clip,
      });
      scheduleCompletedUploadReplacement(id, clip, 1400);
    } catch (error) {
      if (error instanceof DOMException && error.name === 'AbortError') return;
      const message = error instanceof Error ? error.message : 'Upload failed';
      const networkFailure = isNetworkUploadFailureMessage(message);
      updateUploadJob(id, {
        status: 'failed',
        error: networkFailure ? 'Network upload failed. Will retry when reconnected.' : message,
        speedBps: 0,
        xhr: undefined,
      });
      pushToast(networkFailure ? 'info' : 'error', `${current.fileName}: ${networkFailure ? 'will retry when reconnected' : message}`);
    } finally {
      pumpUploads();
      releaseWakeLockIfUploadsDone();
    }
  }

  function updateUploadProgress(id: string, loaded: number, totalBytes?: number, fileName?: string) {
    const job = uploadJobs.find((item) => item.id === id);
    if (!job) return;
    const now = performance.now();
    const deltaBytes = loaded - job.speedSampleBytes;
    const deltaSeconds = (now - job.speedSampleAt) / 1000;
    const speed = deltaSeconds > 0 ? Math.max(0, deltaBytes / deltaSeconds) : job.speedBps;
    const total = totalBytes && totalBytes > 0 ? totalBytes : job.totalBytes;
    const progress = total > 0 ? Math.min(1, loaded / total) : 0;
    updateUploadJob(id, {
      fileName: fileName || job.fileName,
      totalBytes: total,
      uploadedBytes: loaded,
      progress: job.status === 'uploading' && progress >= 1 ? 0.98 : progress,
      speedBps: speed,
      speedSampleAt: now,
      speedSampleBytes: loaded,
    });
  }

  function upsertRemoteUpload(id: string, data: Record<string, any>, status: UploadJob['status']) {
    const fileName = typeof data.fileName === 'string' ? data.fileName : 'Uploading file';
    const totalBytes = Number(data.fileSize || data.totalBytes || 0);
    const uploadedBytes = Number(data.uploaded || 0);
    const expiresAt = typeof data.expiresAt === 'string' ? data.expiresAt : undefined;
    const existing = uploadJobs.find((job) => job.id === id);
    if (existing) {
      updateUploadJob(id, {
        status,
        fileName,
        expiresAt: expiresAt || existing.expiresAt,
        totalBytes: totalBytes || existing.totalBytes,
        uploadedBytes,
        progress: totalBytes > 0 ? Math.min(1, uploadedBytes / totalBytes) : existing.progress,
        error: typeof data.error === 'string' ? data.error : existing.error,
      });
      return;
    }
    uploadJobs = [
      ...uploadJobs,
      {
        id,
        remote: true,
        fileName,
        expiresAt,
        totalBytes,
        uploadedBytes,
        progress: totalBytes > 0 ? Math.min(1, uploadedBytes / totalBytes) : 0,
        status,
        speedBps: 0,
        speedSampleAt: performance.now(),
        speedSampleBytes: uploadedBytes,
      },
    ];
  }

  function updateUploadJob(id: string, patch: Partial<UploadJob>) {
    uploadJobs = uploadJobs.map((job) => (job.id === id ? { ...job, ...patch } : job));
  }

  function scheduleCompletedUploadReplacement(id: string, clip: Clip, delayMs: number) {
    const job = uploadJobs.find((item) => item.id === id);
    if (!job) {
      mergeClip(clip);
      return;
    }
    if (job.removeTimer) window.clearTimeout(job.removeTimer);
    const removeTimer = window.setTimeout(() => {
      dismissUpload(id);
      mergeClip(clip);
    }, delayMs);
    updateUploadJob(id, { completedClip: clip, removeTimer });
  }

  function retryUpload(id: string) {
    updateUploadJob(id, {
      status: 'queued',
      uploadedBytes: 0,
      progress: 0,
      speedBps: 0,
      error: undefined,
      xhr: undefined,
      speedSampleAt: performance.now(),
      speedSampleBytes: 0,
    });
    void acquireWakeLock();
    pumpUploads();
  }

  function isNetworkUploadFailureMessage(message: string) {
    return message.toLowerCase().includes('network upload failed');
  }

  function isRetryableNetworkUpload(job: UploadJob) {
    return Boolean(job.file && job.status === 'failed' && job.error && isNetworkUploadFailureMessage(job.error));
  }

  function retryNetworkUploads() {
    const retryable = uploadJobs.filter(isRetryableNetworkUpload);
    if (!retryable.length) return;
    uploadActive = true;
    void acquireWakeLock();
    for (const job of retryable) retryUpload(job.id);
  }

  function handleNetworkOnline() {
    retryNetworkUploads();
    void flushQueuedTextPastes();
    void loadConfig();
    void refresh();
  }

  function cancelUpload(id: string) {
    const job = uploadJobs.find((item) => item.id === id);
    ignoreUploadEvents(id);
    void deleteClip(id).catch(() => {});
    job?.xhr?.abort();
    dismissUpload(id);
    pumpUploads();
    releaseWakeLockIfUploadsDone();
  }

  function dismissUpload(id: string) {
    const job = uploadJobs.find((item) => item.id === id);
    if (job?.removeTimer) window.clearTimeout(job.removeTimer);
    uploadJobs = uploadJobs.filter((item) => item.id !== id);
  }

  function ignoreUploadEvents(id: string) {
    ignoredUploadIds = [...ignoredUploadIds.filter((item) => item !== id), id];
    window.setTimeout(() => {
      ignoredUploadIds = ignoredUploadIds.filter((item) => item !== id);
    }, 10 * 60_000);
  }

  async function removeUploadCard(job: UploadJob) {
    if (job.completedClip) {
      await removeClip(job.completedClip);
      dismissUpload(job.id);
      return;
    }
    if ((job.status === 'queued' || job.status === 'uploading') && !job.remote) {
      cancelUpload(job.id);
      return;
    }
    ignoreUploadEvents(job.id);
    void deleteClip(job.id).catch(() => {});
    dismissUpload(job.id);
  }

  function uploadContentLink(job: UploadJob) {
    return job.completedClip?.links.content || apiUrl(`clips/${encodeURIComponent(job.id)}/content`);
  }

  function uploadClip(job: UploadJob): Clip {
    if (job.completedClip) return job.completedClip;
    const createdAt = new Date(job.startedAt || Date.now()).toISOString();
    const content = uploadContentLink(job);
    return {
      id: job.id,
      kind: 'file',
      title: job.fileName,
      contentPreview: '',
      fileName: job.fileName,
      fileSize: job.totalBytes,
      createdAt,
      expiresAt: job.expiresAt,
      rank: job.startedAt || Date.now(),
      links: { content, download: `${content}?download=1` },
    };
  }

  function releaseWakeLockIfUploadsDone() {
    if (uploadJobs.some((job) => job.status === 'queued' || job.status === 'uploading')) return;
    uploadActive = false;
    void releaseWakeLock();
  }

  async function createClipboardText(text: string) {
    const content = text.trim();
    if (!content) return;
    await createOrQueueText(content, expiresAtForTTL());
  }

  async function createOrQueueText(content: string, expiresAt?: string) {
    try {
      const clip = await createText(content, expiresAt);
      rememberTextContent(clip.id, content);
      mergeClip(clip);
      return;
    } catch (error) {
      if (!isNetworkError(error)) throw error;
      const queued = queueTextPaste(content, expiresAt);
      rememberTextContent(queued.id, content);
      mergeClip({
        id: queued.id,
        kind: 'text',
        title: 'Queued paste',
        contentPreview: content.slice(0, 280),
        mimeType: 'text/plain',
        createdAt: queued.createdAt,
        expiresAt,
        rank: Date.now(),
        links: { content: '', download: '' },
      });
      pushToast('info', 'Paste queued until reconnected', 5000);
    }
  }

  function isNetworkError(error: unknown) {
    if (!navigator.onLine || error instanceof TypeError) return true;
    return error instanceof Error && /(network|fetch|offline)/i.test(error.message);
  }

  async function clipboardFiles() {
    if (!navigator.clipboard?.read) return [];
    const items = await navigator.clipboard.read();
    const files: File[] = [];
    for (const item of items) {
      const type = item.types.find((candidate) => !candidate.startsWith('text/'));
      if (!type) continue;
      const blob = await item.getType(type);
      files.push(new File([blob], clipboardFileName(type), { type: blob.type || type }));
    }
    return files;
  }

  function clipboardFileName(type: string) {
    const extension = type.split('/')[1]?.split('+')[0] || 'bin';
    return `clipboard-${new Date().toISOString().replace(/[:.]/g, '-')}.${extension}`;
  }

  function isEditableTarget(target: EventTarget | null) {
    if (!(target instanceof HTMLElement)) return false;
    return Boolean(target.closest('input, textarea, select, [contenteditable="true"]'));
  }

  async function handlePaste(event: ClipboardEvent) {
    if (viewerId || isEditableTarget(event.target)) return;
    const files = Array.from(event.clipboardData?.files || []);
    const text = event.clipboardData?.getData('text/plain') || '';
    if (!files.length && !text.trim()) return;
    event.preventDefault();
    try {
      if (files.length) {
        await submitFiles(files);
      } else {
        await createClipboardText(text);
      }
    } catch {
      pushToast('error', 'Paste failed');
    }
  }

  function handleDragEnter(event: DragEvent) {
    if (viewerId || !event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    if (artifactDialogOpen && artifactDialogTab === 'publish') return;
    dragDepth += 1;
  }

  function handleDragOver(event: DragEvent) {
    if (viewerId || !event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = 'copy';
  }

  function handleDragLeave(event: DragEvent) {
    if (viewerId || !event.dataTransfer?.types.includes('Files')) return;
    event.preventDefault();
    dragDepth = Math.max(0, dragDepth - 1);
  }

  async function handleDrop(event: DragEvent) {
    if (viewerId) return;
    const files = Array.from(event.dataTransfer?.files || []);
    if (!files.length) return;
    event.preventDefault();
    dragDepth = 0;
    if (artifactDialogOpen && artifactDialogTab === 'publish') {
      selectArtifactFile(event.dataTransfer?.files || null);
      return;
    }
    try {
      await submitFiles(files);
    } catch {
      pushToast('error', 'Drop upload failed');
    }
  }

  async function acquireWakeLock() {
    const nav = navigator as Navigator & { wakeLock?: { request: (type: 'screen') => Promise<WakeLockSentinel> } };
    if (!nav.wakeLock?.request || wakeLockSentinel || document.visibilityState !== 'visible') return;
    try {
      wakeLockSentinel = await nav.wakeLock.request('screen');
      wakeLockActive = true;
      wakeLockSentinel.addEventListener?.('release', () => {
        wakeLockSentinel = null;
        wakeLockActive = false;
      });
    } catch {
      wakeLockActive = false;
    }
  }

  async function releaseWakeLock() {
    const sentinel = wakeLockSentinel;
    wakeLockSentinel = null;
    wakeLockActive = false;
    if (!sentinel || sentinel.released) return;
    try {
      await sentinel.release();
    } catch {
      // Ignore wake lock release failures.
    }
  }

  function pushToast(
    kind: 'success' | 'error' | 'info',
    text: string,
    duration = 5000,
    options: { id?: string; loading?: boolean; persist?: boolean; actionLabel?: string; action?: () => void | Promise<void> } = {},
  ) {
    const id = options.id || crypto.randomUUID();
    if (toastTimers[id]) {
      window.clearTimeout(toastTimers[id]);
      delete toastTimers[id];
    }
    const toast = { id, kind, text, loading: options.loading, actionLabel: options.actionLabel, action: options.action };
    const existing = toasts.some((item) => item.id === id);
    toasts = existing ? toasts.map((item) => (item.id === id ? toast : item)) : [...toasts, toast];
    if (!options.persist) {
      toastTimers[id] = window.setTimeout(() => dismissToast(id), duration);
    }
    return id;
  }

  function dismissToast(id: string) {
    if (toastTimers[id]) {
      window.clearTimeout(toastTimers[id]);
      delete toastTimers[id];
    }
    toasts = toasts.filter((toast) => toast.id !== id);
    if (realtimeToastId === id) realtimeToastId = '';
  }

  function showRealtimeToast(text: string, loading = false) {
    realtimeToastId = pushToast('info', text, 0, { id: realtimeToastId || 'realtime-status', loading, persist: true });
  }

  function clearRealtimeToast() {
    if (!realtimeToastId) return;
    dismissToast(realtimeToastId);
  }

  function handleAppUpdateReady() {
    if (settings.autoReloadUpdates) {
      window.location.reload();
      return;
    }
    pushToast('info', 'Updates available', 0, {
      id: 'update-ready',
      persist: true,
      actionLabel: 'Refresh now',
      action: () => window.location.reload(),
    });
  }

  function markAction(key: string) {
    checkedActionKeys = [...checkedActionKeys.filter((id) => id !== key), key];
    if (actionCheckTimers[key]) window.clearTimeout(actionCheckTimers[key]);
    actionCheckTimers[key] = window.setTimeout(() => {
      checkedActionKeys = checkedActionKeys.filter((id) => id !== key);
      delete actionCheckTimers[key];
    }, 1100);
  }

  function downloadClip(clip: Clip) {
    const anchor = document.createElement('a');
    anchor.href = clip.links.download || clip.links.content;
    anchor.download = clip.fileName || clip.title || '';
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
  }

  async function cardBackgroundClick(clip: Clip) {
    if (clip.kind === 'text') {
      await clickClipBody(clip);
      return;
    }
    downloadClip(clip);
    markAction(`${clip.id}:download`);
  }

  async function removeClip(clip: Clip) {
    deletingClipIds = [...deletingClipIds.filter((id) => id !== clip.id), clip.id];
    try {
      await deleteClip(clip.id);
      markAction(`${clip.id}:delete`);
      pushToast('info', `Deleted ${clip.fileName || clip.title}`, 8000, {
        actionLabel: 'Undo',
        action: async () => {
          const restored = await restoreClip(clip.id);
          mergeClip(restored);
          deletingClipIds = deletingClipIds.filter((id) => id !== clip.id);
        },
      });
    } catch (error) {
      deletingClipIds = deletingClipIds.filter((id) => id !== clip.id);
      throw error;
    }
  }

  function mergeClip(clip: Clip) {
    const exists = clips.some((item) => item.id === clip.id);
    clips = [clip, ...clips.filter((item) => item.id !== clip.id)].sort(compareClips);
    if (!exists) totalClips = Math.max(totalClips + 1, clips.length);
    cacheClips();
    if (clip.links.content) void hydrateMissingTextPreviews([clip]);
  }

  function restoreCachedClips() {
    const cached = loadCachedList();
    if (!cached) return;
    clips = cached.items.map(normalizeClip);
    trimmedPreviewIds = clips.filter((clip) => clip.previewTrimmed).map((clip) => clip.id);
    nextCursor = cached.nextCursor;
    hasMore = cached.hasMore;
    totalClips = Math.max(typeof cached.total === 'number' ? cached.total : 0, cached.items.length);
    initialLoadPending = false;
    cachedClipsNeedValidation = true;
  }

  function cacheClips() {
    saveCachedList({
      items: clips,
      nextCursor,
      hasMore,
      total: Math.max(totalClips, clips.length),
      serverTime: new Date().toISOString(),
    });
  }

  async function flushQueuedTextPastes() {
    if (!navigator.onLine) return;
    for (const queued of queuedTextPastes()) {
      try {
        const clip = await createText(queued.content, queued.expiresAt);
        clips = clips.filter((item) => item.id !== queued.id);
        removeQueuedTextPaste(queued.id);
        mergeClip(clip);
      } catch (error) {
        if (isNetworkError(error)) return;
        pushToast('error', 'Unable to send a queued paste', 0, { persist: true });
        return;
      }
    }
  }

  function expiresAtForTTL() {
    return expiresAtForValue(selectedTTL, undefined);
  }

  function uploadExpiresAt(job: UploadJob) {
    return job.completedClip?.expiresAt || job.expiresAt;
  }

  function uploadTTLLabel(job: UploadJob) {
    return expiryLabel(uploadExpiresAt(job), nowMs);
  }

  function uploadExpiryProgress(job: UploadJob) {
    if (job.completedClip) return calculateExpiryProgress(job.completedClip.createdAt, job.completedClip.expiresAt, nowMs);
    return calculateExpiryProgress(job.startedAt, uploadExpiresAt(job), nowMs);
  }

  function isUploadExpiryUrgent(job: UploadJob) {
    return expiryIsUrgent(uploadExpiresAt(job), nowMs);
  }

  function openExpiryEditor(clip: Clip, recordHistory = true) {
    const preset = detectExpiryPreset(clip.expiresAt);
    const custom = detectCustomExpiry(clip.expiresAt);
    expiryEditorClip = clip;
    if (recordHistory) pushModalHistory({ kind: 'expiry', id: clip.id });
    expiryEditorMode = 'relative';
    expiryRelativeMode = ttlOptions.some((item) => item.value === preset) ? 'preset' : 'custom';
    expiryPreset = preset;
    expiryCustomAmount = custom.amount;
    expiryCustomUnit = custom.unit;
    expiryExact = clip.expiresAt ? localDateTimeValue(clip.expiresAt) : localDateTimeValue(new Date(Date.now() + 60 * 60_000).toISOString());
  }

  function closeExpiryEditor() {
    if (expirySubmitting) return;
    closeModal('expiry');
  }

  function expiryFromCustomRelative() {
    return customRelativeExpiry(expiryCustomAmount, expiryCustomUnit);
  }

  async function submitExpiryEditor() {
    if (!expiryEditorClip) return;
    const expiresAt =
      expiryEditorMode === 'exact'
        ? isoFromLocalDateTime(expiryExact)
        : expiryRelativeMode === 'preset'
          ? expiresAtForValue(expiryPreset)
          : expiryFromCustomRelative();
    if (expiryEditorMode === 'exact' && !expiresAt) return;
    expirySubmitting = true;
    let saved = false;
    try {
      const updated = await patchClip(expiryEditorClip.id, { expiresAt });
      clips = clips.map((item) => (item.id === updated.id ? updated : item));
      uploadJobs = uploadJobs.map((job) =>
        job.id === updated.id ? { ...job, expiresAt: updated.expiresAt, completedClip: job.completedClip ? updated : job.completedClip } : job,
      );
      saved = true;
    } catch (error) {
      pushToast('error', error instanceof Error ? error.message : 'Unable to change expiry');
    } finally {
      expirySubmitting = false;
      if (saved) closeExpiryEditor();
    }
  }

  function cardPreviewText(clip: Clip) {
    if (previewTextById[clip.id]) return previewTextById[clip.id];
    if (clip.kind !== 'artifact' || clip.previewHydrated) return clip.contentPreview;
    return '';
  }

  function hasRememberedTextContent(id: string) {
    return rememberedTextContent.has(id);
  }

  function rememberTextContent(id: string, content: string) {
    if (content.length > maxRememberedTextLength) return;
    const previous = rememberedTextContent.get(id);
    if (previous !== undefined) rememberedTextTotalLength -= previous.length;
    else rememberedTextOrder.push(id);
    rememberedTextContent.set(id, content);
    rememberedTextTotalLength += content.length;
    while (rememberedTextTotalLength > maxRememberedTextTotalLength && rememberedTextOrder.length > 1) {
      const oldest = rememberedTextOrder.shift();
      if (!oldest) break;
      const removed = rememberedTextContent.get(oldest);
      rememberedTextContent.delete(oldest);
      rememberedTextTotalLength -= removed?.length || 0;
    }
  }

  function isMarkdownMode(clip: Clip) {
    return markdownOn.includes(clip.id);
  }

  async function toggleMarkdown(clip: Clip) {
    if (isMarkdownMode(clip)) {
      markdownOn = markdownOn.filter((id) => id !== clip.id);
      return;
    }
    await Promise.all([loadMarkdownRenderer(), ensureFullTextPreview(clip)]);
    markdownOn = [...markdownOn.filter((id) => id !== clip.id), clip.id];
  }

  function markdownPreviewHTML(content: string) {
    return markdownRenderer?.renderMarkdown(content) || '';
  }

  async function loadMarkdownRenderer() {
    markdownRendererPromise ||= import('./lib/markdown');
    markdownRenderer = await markdownRendererPromise;
    return markdownRenderer;
  }

  function openClip(clip: Clip) {
    if (isMediaPreviewClip(clip)) {
      openMediaPreview(clip);
      return;
    }
    if (clip.links.viewer) {
		openViewer(clip.links.viewer);
      return;
    }
    if (clip.kind !== 'text' && isTextLikeClip(clip)) {
      location.href = clip.links.content;
    }
  }

  function openPreviewInNewTab(clip: Clip) {
    if (isMediaPreviewClip(clip)) {
      openMediaPreview(clip);
      return;
    }
    const href = clip.links.viewer || clip.links.content;
    window.open(new URL(href, location.origin).toString(), '_blank', 'noopener');
  }

  function handleFilePanelClick(clip: Clip, event: MouseEvent) {
    if (clip.kind === 'artifact') {
      openClip(clip);
      return;
    }
    const target = event.target;
    if (target instanceof HTMLElement && target.closest('.file-preview') && (clip.links.viewer || isTextLikeClip(clip))) {
		if (clip.links.viewer) openViewer(clip.links.viewer);
		else location.href = clip.links.content;
      return;
    }
    if (isAudioClip(clip) || isVideoClip(clip)) {
      openPreviewInNewTab(clip);
      return;
    }
    downloadClip(clip);
    markAction(`${clip.id}:download`);
  }

  async function ensureFullTextPreview(clip: Clip) {
    if (clip.previewHydrated || previewTextById[clip.id] || !hasTextPreview(clip) || (clip.fileSize || 0) > 512_000) return;
    try {
      const response = await fetch(clip.links.content, { headers: { Range: 'bytes=0-65535' } });
      const text = response.ok ? await response.text() : '';
      const preview = previewLines(text);
      if (!preview) return;
      previewTextById = { ...previewTextById, [clip.id]: preview };
      const previewTrimmed = previewWasTrimmed(text);
      trimmedPreviewIds = previewTrimmed
        ? [...trimmedPreviewIds.filter((id) => id !== clip.id), clip.id]
        : trimmedPreviewIds.filter((id) => id !== clip.id);
      clips = clips.map((item) => (item.id === clip.id ? { ...item, contentPreview: preview, previewHydrated: true, previewTrimmed } : item));
      cacheClips();
    } catch {
      // Preview hydration is opportunistic; cards still keep server-provided previews.
    }
  }

  async function hydrateMissingTextPreviews(items: Clip[], signal?: AbortSignal) {
    for (const clip of items) {
      if (isArtifactMarkdown(clip)) void loadMarkdownRenderer();
    }
    const ids = items
      .filter(
        (clip) =>
          hasTextPreview(clip) &&
          Boolean(clip.links.content) &&
          !hasRememberedTextContent(clip.id) &&
          !pendingTextBatchIDs.has(clip.id) &&
          !omittedTextBatchIDs.has(clip.id),
      )
      .map((clip) => clip.id);
    if (!ids.length) return;
    ids.forEach((id) => pendingTextBatchIDs.add(id));
    try {
      const response = await getTextContentBatch(ids, signal);
      response.omitted.forEach((item) => omittedTextBatchIDs.add(item.id));
      if (!response.items.length) return;

      const previews = { ...previewTextById };
      const hydrated = new Map<string, { preview: string; trimmed: boolean }>();
      for (const item of response.items) {
        rememberTextContent(item.id, item.content);
        const preview = previewLines(item.content);
        previews[item.id] = preview;
        hydrated.set(item.id, { preview, trimmed: previewWasTrimmed(item.content) });
      }
      previewTextById = previews;
      trimmedPreviewIds = [
        ...trimmedPreviewIds.filter((id) => !hydrated.has(id)),
        ...[...hydrated].filter(([, value]) => value.trimmed).map(([id]) => id),
      ];
      clips = clips.map((clip) => {
        const content = hydrated.get(clip.id);
        return content
          ? { ...clip, contentPreview: content.preview, previewHydrated: true, previewTrimmed: content.trimmed }
          : clip;
      });
      cacheClips();
    } catch (error) {
      if (!(error instanceof DOMException && error.name === 'AbortError')) {
        // Batch hydration is opportunistic; individual copy requests still work.
      }
    } finally {
      ids.forEach((id) => pendingTextBatchIDs.delete(id));
    }
  }

  function connectEvents() {
    eventSource?.close();
    realtimeConnected = false;
    eventSource = new EventSource(apiUrl('events'));
    eventSource.onopen = () => {
      realtimeConnected = true;
      clearRealtimeToast();
      retryNetworkUploads();
    };
    eventSource.onerror = () => {
      realtimeConnected = false;
      updateRealtimeToast();
    };
    eventSource.addEventListener('created', handleCreatedEvent);
    eventSource.addEventListener('updated', () => handleServerUpdate());
    eventSource.addEventListener('deleted', (event) => dropEventClip(event));
    eventSource.addEventListener('expired', (event) => dropEventClip(event));
    eventSource.addEventListener('upload_started', handleUploadEvent);
    eventSource.addEventListener('upload_progress', handleUploadEvent);
    eventSource.addEventListener('upload_completed', handleUploadEvent);
    eventSource.addEventListener('upload_failed', handleUploadEvent);
    eventSource.addEventListener('upload_updated', handleUploadEvent);
    scheduleIdleClose();
    syncRealtimeState();
  }

  function handleServerUpdate() {
    realtimeConnected = true;
    clearRealtimeToast();
    retryNetworkUploads();
    refresh();
  }

  function handleCreatedEvent(event: Event) {
    realtimeConnected = true;
    clearRealtimeToast();
    retryNetworkUploads();
    try {
      const payload = JSON.parse((event as MessageEvent).data) as { data?: { uploadId?: string; clip?: ClipPayload } };
      const uploadId = payload.data?.uploadId;
      const clip = payload.data?.clip ? normalizeClip(payload.data.clip) : undefined;
      if (!uploadId && clip) {
        mergeClip(clip);
        return;
      }
      if (uploadId && clip) {
        if (ignoredUploadIds.includes(uploadId)) return;
        const job = uploadJobs.find((item) => item.id === uploadId);
        if (job?.remote) {
          dismissUpload(uploadId);
          mergeClip(clip);
          return;
        }
        if (job) {
          updateUploadJob(uploadId, {
            status: 'completed',
            uploadedBytes: job.totalBytes,
            progress: 1,
            speedBps: 0,
            completedClip: clip,
          });
          scheduleCompletedUploadReplacement(uploadId, clip, 1400);
          return;
        }
        mergeClip(clip);
        return;
      }
    } catch {
      // Fall back to a list refresh for older event payloads or malformed data.
    }
    refresh();
  }

  function dropEventClip(event: Event) {
    try {
      const data = JSON.parse((event as MessageEvent).data);
      realtimeConnected = true;
      clearRealtimeToast();
      retryNetworkUploads();
      clips = clips.filter((clip) => clip.id !== data.id);
      deletingClipIds = deletingClipIds.filter((id) => id !== data.id);
      totalClips = Math.max(clips.length, totalClips - 1);
      cacheClips();
    } catch {
      refresh();
    }
  }

  function handleUploadEvent(event: Event) {
    try {
      realtimeConnected = true;
      clearRealtimeToast();
      retryNetworkUploads();
      const payload = JSON.parse((event as MessageEvent).data) as { type: string; id?: string; data?: Record<string, any> };
      if (!payload.id) return;
      if (ignoredUploadIds.includes(payload.id)) return;
      const data = payload.data || {};
      if (payload.type === 'upload_started') {
        upsertRemoteUpload(payload.id, data, 'uploading');
        return;
      }
      if (payload.type === 'upload_progress') {
        upsertRemoteUpload(payload.id, data, 'uploading');
        updateUploadProgress(payload.id, Number(data.uploaded || 0), Number(data.fileSize || 0), typeof data.fileName === 'string' ? data.fileName : undefined);
        return;
      }
      if (payload.type === 'upload_completed') {
        upsertRemoteUpload(payload.id, data, 'completed');
        updateUploadProgress(payload.id, Number(data.uploaded || data.fileSize || 0), Number(data.fileSize || 0), typeof data.fileName === 'string' ? data.fileName : undefined);
        return;
      }
      if (payload.type === 'upload_failed') {
        upsertRemoteUpload(payload.id, data, 'failed');
        return;
      }
      if (payload.type === 'upload_updated') {
        uploadJobs = uploadJobs.map((job) => (job.id === payload.id ? { ...job, expiresAt: typeof data.expiresAt === 'string' ? data.expiresAt : undefined } : job));
      }
    } catch {
      // Upload progress is advisory; completed clips still arrive through created events.
    }
  }

  function syncRealtimeState() {
    if (!eventSource) {
      realtimeConnected = false;
      clearRealtimeToast();
      return;
    }
    realtimeConnected = eventSource.readyState === EventSource.OPEN;
    updateRealtimeToast();
  }

  function updateRealtimeToast() {
    if (!eventSource || eventSource.readyState === EventSource.OPEN) {
      clearRealtimeToast();
      return;
    }
    showRealtimeToast('Reconnecting...', true);
  }

  function resetIdle() {
    if (!eventSource) connectEvents();
    scheduleIdleClose();
  }

  function scheduleIdleClose() {
    if (idleTimer) window.clearTimeout(idleTimer);
    if (settings.idleClose === 'off') {
      idleTimer = undefined;
      return;
    }
    idleTimer = window.setTimeout(() => {
      eventSource?.close();
      eventSource = null;
      realtimeConnected = false;
    }, 120_000);
  }

  function handleVisibility() {
    if (document.visibilityState === 'visible') {
      if (!eventSource) connectEvents();
      refresh();
    } else if (settings.idleClose === '2m') {
      resetIdle();
    }
  }

  async function copyLink(link: string) {
    await writeClipboardText(new URL(link, location.origin).toString());
    pushToast('success', 'Link copied', 3500);
  }

  async function copyImage(clip: Clip) {
    if (!('ClipboardItem' in window) || !navigator.clipboard?.write) {
      await copyLink(clip.links.content);
      return;
    }
    const response = await fetch(clip.links.content);
    if (!response.ok) throw new Error('image fetch failed');
    const blob = await response.blob();
    const type = blob.type || clip.mimeType || 'image/png';
    await navigator.clipboard.write([new ClipboardItem({ [type]: blob })]);
    pushToast('success', 'Image copied', 3500);
  }

  async function copyClip(clip: Clip) {
    if (isTextLikeClip(clip)) {
      const queued = queuedTextPastes().find((paste) => paste.id === clip.id);
      let text = queued?.content;
      if (text === undefined && hasRememberedTextContent(clip.id)) text = rememberedTextContent.get(clip.id);
      if (text === undefined) {
        const response = await fetch(clip.links.content);
        if (!response.ok) throw new Error('content fetch failed');
        text = await response.text();
        rememberTextContent(clip.id, text);
      }
      await writeClipboardText(text);
      pushToast('success', 'Copied', 3500);
    } else {
      await writeClipboardText(new URL(clip.links.viewer || clip.links.content, location.origin).toString());
      pushToast('success', 'Link copied', 3500);
    }
  }

  async function copyCardContent(clip: Clip) {
    try {
      if (isImageClip(clip)) await copyImage(clip);
      else await copyClip(clip);
      markAction(`${clip.id}:copy`);
    } catch {
      pushToast('error', 'Copy failed');
    }
  }

  async function copyCardLink(clip: Clip, link: string) {
    try {
      await copyLink(link);
      markAction(`${clip.id}:link`);
    } catch {
      pushToast('error', 'Copy failed');
    }
  }

  async function deleteCardClip(clip: Clip) {
    try {
      await removeClip(clip);
    } catch {
      pushToast('error', 'Delete failed');
    }
  }

  async function writeClipboardText(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch {
      const textarea = document.createElement('textarea');
      textarea.value = text;
      textarea.setAttribute('readonly', '');
      textarea.style.position = 'fixed';
      textarea.style.left = '-9999px';
      document.body.appendChild(textarea);
      textarea.select();
      const copied = document.execCommand('copy');
      textarea.remove();
      if (!copied) throw new Error('copy failed');
    }
  }

  async function clickClipBody(clip: Clip) {
    if (isTextLikeClip(clip)) {
      try {
        await copyClip(clip);
        markAction(`${clip.id}:copy`);
      } catch {
        pushToast('error', 'Copy failed');
      }
      return;
    }
    openClip(clip);
  }

  function handleLocationChange() {
    syncModalFromHistory();
    const nextViewerID = clipIdFromViewerPath();
    const nextRevision = revisionFromViewerPath();
    if (nextViewerID === viewerId && nextRevision === viewerRevision) return;
    viewerId = nextViewerID;
    viewerRevision = nextRevision;
    if (viewerId) void loadViewer(viewerId);
    else resetViewer();
  }

  function openMediaPreview(clip: Clip) {
    if (previewClip?.id === clip.id) return;
    previewClip = clip;
    pushModalHistory({ kind: 'preview', id: clip.id });
  }

  function closeMediaPreview() {
    if (!previewClip) return;
    closeModal('preview');
  }

  async function copyPreviewLink() {
    if (!previewClip) return;
    try {
      await copyLink(previewClip.links.content);
      markAction('preview:copy-link');
    } catch {
      pushToast('error', 'Copy failed');
    }
  }

  function openSettings(recordHistory = true) {
    overflowOpen = false;
    settingsOpen = true;
    if (recordHistory) pushModalHistory({ kind: 'settings' });
  }

  function pushModalHistory(modal: ModalHistoryState) {
    const current = history.state?.webclipModal as ModalHistoryState | undefined;
    if (current?.kind === modal.kind && current.id === modal.id && current.tab === modal.tab) return;
    history.pushState({ ...history.state, webclipModal: modal }, '', location.href);
  }

  function closeModal(kind: ModalKind) {
    dismissModal(kind);
    if (history.state?.webclipModal?.kind === kind) history.back();
  }

  function dismissModal(kind: ModalKind) {
    if (kind === 'artifact') artifactDialogOpen = false;
    if (kind === 'settings') settingsOpen = false;
    if (kind === 'expiry') expiryEditorClip = null;
    if (kind === 'preview') previewClip = null;
    if (kind === 'history') artifactHistoryClip = null;
  }

  function dismissAllModals() {
    artifactDialogOpen = false;
    settingsOpen = false;
    expiryEditorClip = null;
    previewClip = null;
    artifactHistoryClip = null;
  }

  function activeModalKind(): ModalKind | null {
    if (artifactHistoryClip) return 'history';
    if (previewClip) return 'preview';
    if (expiryEditorClip) return 'expiry';
    if (settingsOpen) return 'settings';
    if (artifactDialogOpen) return 'artifact';
    return null;
  }

  function handleModalKeydown(event: KeyboardEvent) {
    if (event.key !== 'Escape') return;
    const kind = activeModalKind();
    if (!kind) return;
    event.preventDefault();
    if (kind === 'artifact') closeArtifactDialog();
    else if (kind === 'expiry') closeExpiryEditor();
    else closeModal(kind);
  }

  function modalClip(id?: string) {
    if (!id) return null;
    return clips.find((clip) => clip.id === id) || uploadJobs.find((job) => job.id === id)?.completedClip || null;
  }

  function syncModalFromHistory() {
    const modal = history.state?.webclipModal as ModalHistoryState | undefined;
    if (modal?.kind === activeModalKind()) return;
    dismissAllModals();
    if (!modal) return;
    if (modal.kind === 'artifact') openArtifactDialog(modal.tab || 'publish', false);
    else if (modal.kind === 'settings') openSettings(false);
    else if (modal.kind === 'expiry') {
      const clip = modalClip(modal.id);
      if (clip) openExpiryEditor(clip, false);
    } else if (modal.kind === 'preview') previewClip = modalClip(modal.id);
    else if (modal.kind === 'history') {
      const clip = modalClip(modal.id);
      if (clip) void loadArtifactHistory(clip, false);
    }
  }

  function updateModalScrollLock(locked: boolean) {
    if (typeof document === 'undefined') return;
    document.documentElement.classList.toggle('modal-open', locked);
    document.body.classList.toggle('modal-open', locked);
  }

  function openViewer(href: string) {
    history.pushState({ webclipViewer: true }, '', href);
    handleLocationChange();
  }

  function closeViewer() {
    history.pushState({}, '', appUrl(''));
    handleLocationChange();
  }

  function resetViewer() {
    viewerLoadVersion += 1;
    viewerMode = 'loading';
    viewerClip = null;
    viewerHTML = '';
    viewerSrcdoc = '';
    viewerText = '';
    viewerSrc = '';
    viewerDownload = '';
  }

  async function loadViewer(id: string) {
    const version = ++viewerLoadVersion;
    viewerMode = 'loading';
    viewerClip = null;
    viewerHTML = '';
    viewerSrcdoc = '';
    viewerText = '';
    viewerSrc = '';
    viewerDownload = '';
    try {
      const clip = await getClip(id);
      if (version !== viewerLoadVersion) return;
      viewerClip = clip;
      viewerDownload = clip.links.download;
      if (clip.kind === 'artifact' && clip.artifact) {
        let entryKind = clip.artifact.entryKind;
        let contentURL = clip.links.content;
        if (viewerRevision !== null) {
          const revisions = (await listArtifactRevisions(clip.id)).items;
          const revision = revisions.find((item) => item.revision === viewerRevision);
          if (!revision) throw new Error('revision not found');
          entryKind = revision.entryKind;
          contentURL = revision.links.content;
          viewerDownload = revision.links.download;
        }
        if (entryKind === 'markdown') {
          const response = await fetch(contentURL);
          if (!response.ok) throw new Error('artifact content failed');
          const markdown = await response.text();
          if (version !== viewerLoadVersion) return;
          const entryURL = response.url;
          const resourceBase = new URL('.', entryURL).toString();
          const body = (await loadMarkdownRenderer()).renderTrustedMarkdown(markdown);
          viewerMode = 'artifact-markdown';
          viewerSrcdoc = artifactMarkdownDocument(body, resourceBase, clip.title);
        } else {
          viewerMode = 'frame';
          viewerSrc = contentURL;
        }
      } else if (isMarkdownClip(clip)) {
        const text = await fetch(clip.links.content).then((r) => r.text());
        if (version !== viewerLoadVersion) return;
        const renderer = await loadMarkdownRenderer();
        if (version !== viewerLoadVersion) return;
        viewerHTML = renderer.renderMarkdown(text);
        viewerMode = 'markdown';
      } else if (isTextLikeClip(clip)) {
        const text = await fetch(clip.links.content).then((r) => r.text());
        if (version !== viewerLoadVersion) return;
        viewerText = text;
        viewerMode = 'text';
      } else {
        viewerMode = 'frame';
        viewerSrc = clip.links.content;
      }
    } catch {
      if (version === viewerLoadVersion) {
        viewerMode = 'error';
        pushToast('error', 'Unable to load preview');
      }
    }
    await tick();
  }

</script>

<AppStyles />

{#if viewerId}
  <Viewer clip={viewerClip} mode={viewerMode} html={viewerHTML} text={viewerText} srcdoc={viewerSrcdoc} src={viewerSrc} download={viewerDownload} onClose={closeViewer} onHistory={loadArtifactHistory} />
{:else}
  <main class:drop-active={dragDepth > 0} class="min-h-screen bg-[#020617] px-4 py-8 text-slate-100">
    <section class="mx-auto max-w-[860px]">
      <div class="action-dock">
        <button class="dock-primary" on:click={async () => { try { if (await pasteOrSubmitText()) markAction('paste'); } catch { pushToast('error', 'Paste failed'); } }}>
          <ActionIcon checked={checkedActionKeys.includes('paste')} icon={ClipboardPasteIcon} size={17} /> Paste
        </button>
        <button class="dock-button" on:click={openFilePicker}>
          <HugeiconsIcon icon={Upload03Icon} size={17} /> Upload
        </button>
        <button class="dock-button artifacts-dock-button" on:click={() => openArtifactDialog('publish')}>
          <HugeiconsIcon icon={Archive03Icon} size={17} /> Artifacts
        </button>
        <span class="dock-spacer"></span>
        <span class="dock-status" title={connectionLabel}>
          <span class:busy={connectionTone === 'busy'} class:live={connectionTone === 'live'} class="status-dot"></span>
        </span>
        <button class="dock-icon" title={loading ? 'Loading clips' : 'Refresh'} aria-label={loading ? 'Loading clips' : 'Refresh'} on:click={refresh}>
          <span class:toast-spinner={loading}>
            {#if loading}
              <Loader size={18} />
            {:else}
              <HugeiconsIcon icon={RefreshIcon} size={18} />
            {/if}
          </span>
        </button>
        <button class="dock-icon desktop-settings-button" title="Settings" on:click={() => openSettings()}>
          <HugeiconsIcon icon={Settings02Icon} size={18} />
        </button>
        <div class="mobile-overflow">
          <button class:selected={overflowOpen} class="dock-icon" title="More" aria-label="More actions" aria-expanded={overflowOpen} on:click={() => (overflowOpen = !overflowOpen)}>
            <HugeiconsIcon icon={More02Icon} size={19} />
          </button>
          {#if overflowOpen}
            <div class="overflow-menu">
              <button on:click={() => openArtifactDialog('publish')}><HugeiconsIcon icon={Archive03Icon} size={17} /> Publish artifact</button>
              <button on:click={() => openArtifactDialog('setup')}><HugeiconsIcon icon={FileCodeIcon} size={17} /> AI setup</button>
              <button on:click={() => openSettings()}><HugeiconsIcon icon={Settings02Icon} size={17} /> Settings</button>
            </div>
          {/if}
        </div>
        <input class="hidden" bind:this={fileInput} type="file" multiple on:change={(e) => submitFiles(e.currentTarget.files)} />
      </div>
    </section>

    <section class="mx-auto mt-8 max-w-[860px] pb-8">
      <div class="mb-3 flex items-center justify-between px-1 text-sm text-slate-500">
        <span class="font-medium">{clips.length}/{Math.max(totalClips, clips.length)} loaded clips</span>
      </div>

      <div class="clip-grid">
        {#if settings.showUploadProgress}
          {#each uploadJobs as job (job.id)}
            <article class:failed={job.status === 'failed'} class:completed={job.status === 'completed'} class="clip-card upload-card">
              <div class="clip-main upload-main">
                <div class="upload-job">
                  <div class="upload-job-header">
                    <div class="min-w-0">
                      <div class="upload-job-title"><SmartFilename name={job.fileName} /></div>
                      <div class="upload-job-status">
                        {#if job.status === 'queued'}
                          Queued
                        {:else if job.status === 'uploading'}
                          Uploading
                        {:else if job.status === 'completed'}
                          Uploaded
                        {:else}
                          Failed
                        {/if}
                      </div>
                    </div>
                  </div>
                  <div class="upload-progress-track">
                    <span style={`width:${Math.round(job.progress * 100)}%`}></span>
                  </div>
                  <div class="upload-job-meta">
                    <span>{formatBytes(job.uploadedBytes)} / {formatBytes(job.totalBytes)}</span>
                    <span>{job.status === 'uploading' && job.speedBps > 0 ? `${formatBytes(job.speedBps)}/s` : `${Math.round(job.progress * 100)}%`}</span>
                  </div>
                  {#if job.error}
                    <div class="upload-job-error">{job.error}</div>
                  {/if}
                </div>
              </div>
              <div class="clip-actions">
                <div class="mr-auto flex min-w-0 items-center gap-2 text-xs text-slate-500">
                  <span class="truncate">{job.status === 'completed' ? 'Uploaded' : job.remote ? 'Remote upload' : 'Uploading'}</span>
                </div>
                <button
                  class:urgent={isUploadExpiryUrgent(job)}
                  class="mini-btn expiry-btn"
                  title="Change expiry"
                  style={`--expiry-progress:${uploadExpiryProgress(job) * 100}%`}
                  on:click={() => openExpiryEditor(uploadClip(job))}
                >
                  <span>{uploadTTLLabel(job)}</span>
                  <span class="expiry-track"><span class="expiry-fill"></span></span>
                </button>
                {#if job.completedClip}
                  <a class="mini-btn icon-only" title="Download" href={job.completedClip.links.download} on:click={() => markAction(`${job.id}:download`)}>
                    <ActionIcon checked={checkedActionKeys.includes(`${job.id}:download`)} icon={Download02Icon} />
                  </a>
                {:else}
                  <button class="mini-btn icon-only" type="button" title="Download available after upload" disabled>
                    <ActionIcon checked={false} icon={Download02Icon} />
                  </button>
                {/if}
                <a
                  class="mini-btn"
                  href={uploadContentLink(job)}
                  title="Copy link"
                  on:click|preventDefault={async () => {
                    try {
                      await copyLink(uploadContentLink(job));
                      markAction(`${job.id}:link`);
                    } catch {
                      pushToast('error', 'Copy failed');
                    }
                  }}
                >
                  <ActionIcon checked={checkedActionKeys.includes(`${job.id}:link`)} icon={Link02Icon} /> <span class="copy-link-full">Copy link</span><span class="copy-link-compact">Copy</span>
                </a>
                <button
                  class="mini-btn icon-only danger"
                  title={job.completedClip ? 'Delete' : job.remote ? 'Dismiss' : 'Cancel upload'}
                  on:click={async () => { try { await removeUploadCard(job); } catch { pushToast('error', job.completedClip ? 'Delete failed' : 'Upload action failed'); } }}
                >
                  <ActionIcon checked={checkedActionKeys.includes(`${job.completedClip?.id || job.id}:delete`)} icon={FileRemoveIcon} />
                </button>
              </div>
            </article>
          {/each}
        {/if}
        {#each clips as clip (clip.id)}
          <ClipCard
            {clip}
            {settings}
            previewText={cardPreviewText(clip)}
            previewTrimmed={trimmedPreviewIds.includes(clip.id)}
            markdownMode={markdownOn.includes(clip.id)}
            markdownHTML={markdownPreviewHTML(cardPreviewText(clip))}
            now={nowMs}
            downloadChecked={checkedActionKeys.includes(`${clip.id}:download`)}
            copyChecked={checkedActionKeys.includes(`${clip.id}:copy`)}
            linkChecked={checkedActionKeys.includes(`${clip.id}:link`)}
            deleteChecked={checkedActionKeys.includes(`${clip.id}:delete`)}
            deleting={deletingClipIds.includes(clip.id)}
            onBackground={cardBackgroundClick}
            onOpen={openClip}
            onOpenPreview={openPreviewInNewTab}
            onFilePanelClick={handleFilePanelClick}
            onExpiry={openExpiryEditor}
            onRevise={chooseArtifactRevision}
            onHistory={loadArtifactHistory}
            onDownload={(item) => markAction(`${item.id}:download`)}
            onToggleMarkdown={toggleMarkdown}
            onCopy={copyCardContent}
            onCopyLink={copyCardLink}
            onDelete={deleteCardClip}
          />
        {/each}
        {#if !clips.length && initialLoadPending}
          {#each Array(4) as _}
            <article class="clip-card skeleton-card" aria-hidden="true">
              <div class="clip-main">
                <span class="skeleton-block skeleton-title"></span>
                <span class="skeleton-block skeleton-line"></span>
                <span class="skeleton-block skeleton-line short"></span>
              </div>
              <div class="clip-actions">
                <span class="skeleton-block skeleton-meta"></span>
                <span class="skeleton-block skeleton-action"></span>
                <span class="skeleton-block skeleton-action"></span>
              </div>
            </article>
          {/each}
        {:else if !clips.length && !loading}
          <div class="col-span-full rounded-2xl border border-slate-800 bg-slate-900 p-8 text-center text-sm text-slate-500">No clips match the current filter.</div>
        {/if}
      </div>

      <div class="mt-3 flex justify-center">
        {#if hasMore}
          <button class="secondary-btn" disabled={loading} on:click={loadMore}>
            {#if loadingMore}
              <span class="toast-spinner" aria-hidden="true"><Loader size={15} /></span>
            {/if}
            Load more
          </button>
        {/if}
      </div>
      <div class="load-more-sentinel" bind:this={loadMoreSentinel} aria-hidden="true"></div>
    </section>

    {#if artifactDialogOpen}
      <ArtifactDialog
        bind:tab={artifactDialogTab}
        bind:file={artifactFile}
        bind:title={artifactTitle}
        bind:description={artifactDescription}
        {selectedTTL}
        submitting={artifactSubmitting}
        baseURL={webclipBaseURL()}
        onClose={closeArtifactDialog}
        onSelectFile={selectArtifactFile}
        onPublish={publishArtifact}
        onCopy={writeClipboardText}
      />
    {/if}

    {#if settingsOpen}
      <SettingsDialog
        bind:settings
        bind:selectedTTL
        {config}
        maxPageLimit={config?.maxPageLimit || 100}
        onClose={() => closeModal('settings')}
        onRefresh={refresh}
        onResetIdle={resetIdle}
        onPumpUploads={pumpUploads}
      />
    {/if}

    {#if expiryEditorClip}
      <ExpiryDialog
        bind:mode={expiryEditorMode}
        bind:relativeMode={expiryRelativeMode}
        bind:preset={expiryPreset}
        bind:customAmount={expiryCustomAmount}
        bind:customUnit={expiryCustomUnit}
        bind:exact={expiryExact}
        submitting={expirySubmitting}
        onClose={closeExpiryEditor}
        onSubmit={submitExpiryEditor}
      />
    {/if}

    {#if dragDepth > 0 && !artifactDialogOpen}
      <div class="drop-overlay" aria-hidden="true"></div>
    {/if}

    {#if previewClip}
      <MediaPreview
        clip={previewClip}
        linkCopied={checkedActionKeys.includes('preview:copy-link')}
        onClose={closeMediaPreview}
        onCopyLink={copyPreviewLink}
      />
    {/if}

    <ToastStack {toasts} onDismiss={dismissToast} onActionError={() => pushToast('error', 'Undo failed')} />
  </main>
{/if}

<input class="hidden" bind:this={artifactRevisionInput} type="file" accept=".html,.htm,.md,.markdown,.zip" on:change={(e) => uploadArtifactRevision(e.currentTarget.files)} />

{#if artifactHistoryClip}
  <ArtifactHistory clip={artifactHistoryClip} revisions={artifactRevisions} loading={artifactHistoryLoading} restoringRevision={artifactRestoringRevision} onClose={() => closeModal('history')} onOpen={openViewer} onRestore={restoreArtifactVersion} onUpload={chooseArtifactRevision} />
{/if}
