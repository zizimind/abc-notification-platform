self.addEventListener('push', (event) => {
  const data = event.data ? event.data.json() : { title: 'ABC', body: '' };
  event.waitUntil(self.registration.showNotification(data.title, { body: data.body }));
});
self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const nid = event.notification.data && event.notification.data.nid;
  if (nid) {
    event.waitUntil(fetch('http://localhost:8085/v1/events', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nid, type: 'opened' }),
    }));
  }
});
