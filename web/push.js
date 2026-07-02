async function enablePush(userId) {
  const reg = await navigator.serviceWorker.register('sw.js');
  const { key } = await (await fetch('http://localhost:8080/v1/push/vapid-public-key')).json();
  const sub = await reg.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: Uint8Array.from(atob(key.replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0)),
  });
  await fetch('http://localhost:8080/v1/push/subscribe', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: userId, subscription: sub }),
  });
  document.getElementById('out').textContent += '\npush enabled';
}
