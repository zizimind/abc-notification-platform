async function enablePush(userId) {
  const reg = await navigator.serviceWorker.register('sw.js');
  await navigator.serviceWorker.ready;
  const { key } = await (await fetch('http://localhost:8080/v1/push/vapid-public-key')).json();
  const appServerKey = Uint8Array.from(atob(key.replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0));

  // A subscription from an earlier demo run may exist with a *different* VAPID key
  // (each `make demo` regenerates keys). Reuse it if the key matches; otherwise
  // unsubscribe and re-subscribe with the current key.
  let sub = await reg.pushManager.getSubscription();
  if (sub) {
    const same = sub.options && sub.options.applicationServerKey &&
      new Uint8Array(sub.options.applicationServerKey).toString() === appServerKey.toString();
    if (!same) { await sub.unsubscribe(); sub = null; }
  }
  if (!sub) {
    sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: appServerKey });
  }

  await fetch('http://localhost:8080/v1/push/subscribe', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: userId, subscription: sub }),
  });
  document.getElementById('out').textContent += '\npush enabled';
}
