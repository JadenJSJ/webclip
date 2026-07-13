export type ExpiryUnit = 'm' | 'h' | 'd';

export const ttlOptions = [
  { value: '1m', label: '1m', ms: 60_000 },
  { value: '5m', label: '5m', ms: 5 * 60_000 },
  { value: '30m', label: '30m', ms: 30 * 60_000 },
  { value: '1h', label: '1h', ms: 60 * 60_000 },
  { value: '1d', label: '1d', ms: 24 * 60 * 60_000 },
  { value: '7d', label: '7d', ms: 7 * 24 * 60 * 60_000 },
  { value: 'never', label: 'Never', ms: 0 },
];

export function expiresAtForValue(value: string, emptyValue: string | undefined = '') {
  const option = ttlOptions.find((item) => item.value === value);
  if (!option || option.ms === 0) return emptyValue;
  return new Date(Date.now() + option.ms).toISOString();
}

export function expiryLabel(expiresAt: string | undefined, now: number) {
  if (!expiresAt) return 'Never';
  const remaining = new Date(expiresAt).getTime() - now;
  if (remaining <= 0) return 'Expired';
  if (remaining < 60 * 60_000) return `${remainingBucket(remaining, 60_000)}m`;
  if (remaining < 24 * 60 * 60_000) return `${remainingBucket(remaining, 60 * 60_000)}h`;
  return `${remainingBucket(remaining, 24 * 60 * 60_000)}d`;
}

export function expiryProgress(createdAt: string | number | undefined, expiresAt: string | undefined, now: number) {
  if (!expiresAt) return 1;
  const expires = new Date(expiresAt).getTime();
  const created = typeof createdAt === 'number' ? createdAt : new Date(createdAt || '').getTime();
  if (!Number.isFinite(expires) || !Number.isFinite(created) || expires <= created) return 0;
  return Math.max(0, Math.min(1, Math.max(0, expires - now) / (expires - created)));
}

export function isExpiryUrgent(expiresAt: string | undefined, now: number) {
  return Boolean(expiresAt && new Date(expiresAt).getTime() - now < 5 * 60_000);
}

export function localDateTimeValue(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
  return local.toISOString().slice(0, 16);
}

export function isoFromLocalDateTime(value: string) {
  if (!value) return '';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? '' : date.toISOString();
}

export function detectExpiryPreset(expiresAt?: string) {
  if (!expiresAt) return 'never';
  const minutes = Math.max(1, Math.round((new Date(expiresAt).getTime() - Date.now()) / 60_000));
  if (!Number.isFinite(minutes) || minutes <= 0) return '1h';
  return ttlOptions.find((item) => item.ms && Math.round(item.ms / 60_000) === minutes)?.value || '1h';
}

export function detectCustomExpiry(expiresAt?: string): { amount: number; unit: ExpiryUnit } {
  if (!expiresAt) return { amount: 1, unit: 'h' };
  const minutes = Math.max(1, Math.round(Math.max(60_000, new Date(expiresAt).getTime() - Date.now()) / 60_000));
  if (minutes % 1440 === 0) return { amount: minutes / 1440, unit: 'd' };
  if (minutes % 60 === 0) return { amount: minutes / 60, unit: 'h' };
  return { amount: minutes, unit: 'm' };
}

export function customRelativeExpiry(amount: number, unit: ExpiryUnit) {
  const normalized = Math.max(1, Math.floor(Number(amount) || 1));
  const multiplier = unit === 'd' ? 24 * 60 * 60_000 : unit === 'h' ? 60 * 60_000 : 60_000;
  return new Date(Date.now() + normalized * multiplier).toISOString();
}

function remainingBucket(remaining: number, unitMs: number) {
  return Math.max(1, Math.ceil((remaining - 1000) / unitMs));
}
