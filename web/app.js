// Signed-up user id, captured so "🔔 Notify me" can target this account.
let currentUserId = null;

document.getElementById('f').addEventListener('submit', async (e) => {
  e.preventDefault();
  const products = [...document.querySelectorAll('.p:checked')].map(c => c.value);
  const body = {
    email: email.value, password: password.value,
    country: country.value, app_version: '4.2.0', products,
  };
  const res = await fetch('http://localhost:8080/v1/signup', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'Idempotency-Key': crypto.randomUUID() },
    body: JSON.stringify(body),
  });
  const text = await res.text();
  document.getElementById('out').textContent = res.status + ' ' + text;

  if (res.status === 201) {
    try { currentUserId = JSON.parse(text).user_id; } catch (_) {}
    if (currentUserId) {
      document.getElementById('notifyBtn').style.display = 'inline-block';
      document.getElementById('out').textContent +=
        `\n\nYou are user ${currentUserId}. Click “🔔 Notify me” to allow notifications and get a real one.`;
    }
  }
});

// Enable Web Push for this account, then send a real OS notification to it.
async function notifyMe() {
  const out = document.getElementById('out');
  if (!currentUserId) { out.textContent += '\nSign up first.'; return; }
  try {
    await enablePush(currentUserId);                     // registers SW + subscription (push.js)
    const res = await fetch('http://localhost:8080/v1/push/test', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ user_id: currentUserId }),
    });
    out.textContent += res.ok
      ? '\n✅ Sent! A notification should appear shortly.'
      : `\n⚠️ ${res.status} ${await res.text()}`;
  } catch (err) {
    out.textContent += '\n⚠️ ' + err;
  }
}
