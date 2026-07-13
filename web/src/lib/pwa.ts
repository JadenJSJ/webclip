import { appUrl } from './url';

export function registerServiceWorker() {
  if (!('serviceWorker' in navigator)) return;
  const hadController = Boolean(navigator.serviceWorker.controller);
  let updateNotified = false;

  function notifyUpdate() {
    if (!hadController || updateNotified) return;
    updateNotified = true;
    window.dispatchEvent(new CustomEvent('webclip:update-ready'));
  }

  navigator.serviceWorker.addEventListener('controllerchange', () => {
    notifyUpdate();
  });
  navigator.serviceWorker.addEventListener('message', (event) => {
    if (event.data?.type === 'webclip-updated' && navigator.serviceWorker.controller) {
      notifyUpdate();
    }
  });
  navigator.serviceWorker
    .register(appUrl('sw.js'), { scope: appUrl(''), updateViaCache: 'none' })
    .then((registration) => registration.update())
    .catch(() => {});
}
