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
  document.getElementById('out').textContent =
    res.status + ' ' + await res.text();
});
