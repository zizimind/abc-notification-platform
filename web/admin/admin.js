document.getElementById('go').addEventListener('click', async () => {
  const channels = [...document.querySelectorAll('.ch:checked')].map(c => c.value);
  const countries = segCountry.value.split(',').map(s => s.trim()).filter(Boolean);
  const segment = { and: [
    { field: 'product', op: 'has', value: segProduct.value },
    { field: 'country', op: 'in', value: countries },
    { field: 'app_version', op: '>=', value: segApp.value },
  ]};
  const body = { product: product.value, title: title.value, priority: priority.value, channels, segment };
  const res = await fetch('http://localhost:8081/v1/campaigns', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'Idempotency-Key': crypto.randomUUID() },
    body: JSON.stringify(body),
  });
  document.getElementById('out').textContent = res.status + ' ' + await res.text();
});
