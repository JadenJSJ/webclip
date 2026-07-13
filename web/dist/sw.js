const VERSION = 'webclip-%WEBCLIP_BUILD%';
const APP_CACHE = `${VERSION}-app`;

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(APP_CACHE).then((cache) =>
      cache.addAll([
        new URL('.', self.registration.scope).pathname,
        new URL('manifest.webmanifest', self.registration.scope).pathname,
        new URL('icon.svg', self.registration.scope).pathname,
      ]),
    ),
  );
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    (async () => {
      const keys = await caches.keys();
      await Promise.all(keys.filter((key) => key.startsWith('webclip-') && !key.startsWith(VERSION)).map((key) => caches.delete(key)));
      await self.clients.claim();
      const clients = await self.clients.matchAll({ type: 'window' });
      for (const client of clients) {
        client.postMessage({ type: 'webclip-updated', version: VERSION });
      }
    })(),
  );
});

self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url);
  if (event.request.method !== 'GET' || url.origin !== location.origin) return;

  const scope = new URL(self.registration.scope);
  const relative = url.pathname.slice(scope.pathname.length);

  // API/content transfers must stay on the browser's native network path.
  // In particular, mobile download managers use Range requests for large files.
  if (relative.startsWith('api/')) return;
  if (relative.startsWith('content/') || relative.startsWith('docs/') || relative.startsWith('skills/') || relative === 'llms.txt') return;

  if (event.request.headers.has('range')) {
    event.respondWith(fetch(event.request));
    return;
  }

  if (event.request.mode === 'navigate' || relative === '') {
    event.respondWith(cacheFirst(event.request, APP_CACHE));
    return;
  }

  if (relative.startsWith('assets/') || relative === 'manifest.webmanifest' || relative === 'icon.svg') {
    event.respondWith(cacheFirst(event.request, APP_CACHE));
  }
});

async function cacheFirst(request, cacheName) {
  const cache = await caches.open(cacheName);
  const cached = await cache.match(request);
  if (cached) return cached;
  const response = await fetch(request);
  if (response.ok && response.status !== 206) await cache.put(request, response.clone());
  return response;
}

async function networkFirst(request, cacheName) {
  const cache = await caches.open(cacheName);
  try {
    const response = await fetch(request);
    if (response.ok) await cache.put(request, response.clone());
    return response;
  } catch (error) {
    const cached = await cache.match(request);
    if (cached) return cached;
    throw error;
  }
}
