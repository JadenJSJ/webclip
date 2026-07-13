import type { Settings } from './types';

const key = 'webclip.settings.v1';

function isMobileDefault() {
  return matchMedia('(pointer: coarse), (max-width: 720px)').matches;
}

export function defaultSettings(): Settings {
  return {
    idleClose: isMobileDefault() ? '2m' : 'off',
    thumbnailMode: 'compressed',
    olderThan: 'off',
    customOlderThan: '',
    pageSize: 40,
    showFullNames: false,
    uploadConcurrency: 3,
    showUploadProgress: true,
    autoReloadUpdates: false,
  };
}

export function loadSettings(): Settings {
  try {
    return { ...defaultSettings(), ...JSON.parse(localStorage.getItem(key) || '{}') };
  } catch {
    return defaultSettings();
  }
}

export function saveSettings(settings: Settings) {
  localStorage.setItem(key, JSON.stringify(settings));
}

export function olderThanValue(settings: Settings) {
  if (settings.olderThan === 'custom') return settings.customOlderThan;
  return settings.olderThan;
}
