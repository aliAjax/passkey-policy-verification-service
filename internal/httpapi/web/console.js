const health = document.querySelector('#health');
const serviceState = document.querySelector('#service-state');
const checkedAt = document.querySelector('#checked-at');
const eventCount = document.querySelector('#event-count');
const eventsBody = document.querySelector('#events');

async function checkHealth() {
  try {
    const response = await fetch('/healthz');
    if (!response.ok) throw new Error('unavailable');
    health.textContent = 'Service online';
    health.classList.add('online');
    serviceState.textContent = 'Ready';
  } catch (_) {
    health.textContent = 'Service unavailable';
    serviceState.textContent = 'Offline';
  }
  checkedAt.textContent = new Date().toLocaleTimeString();
}

document.querySelector('#query-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const tenant = new FormData(event.currentTarget).get('tenant').trim();
  eventsBody.innerHTML = '<tr><td colspan="4" class="empty">Loading</td></tr>';
  try {
    const response = await fetch(`/v1/audit-events?tenant_id=${encodeURIComponent(tenant)}`, {
      headers: { Authorization: 'Bearer dev-token' }
    });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const payload = await response.json();
    const items = payload.items || [];
    eventCount.textContent = String(items.length);
    eventsBody.innerHTML = items.length ? items.map((item) => `<tr><td>${new Date(item.created_at).toLocaleString()}</td><td>${item.kind}</td><td>${item.user_id || '-'}</td><td class="${item.success ? 'ok' : 'failed'}">${item.success ? 'Passed' : 'Failed'}</td></tr>`).join('') : '<tr><td colspan="4" class="empty">No events for this tenant</td></tr>';
  } catch (error) {
    eventsBody.innerHTML = `<tr><td colspan="4" class="empty">${error.message}</td></tr>`;
  }
  checkedAt.textContent = new Date().toLocaleTimeString();
});

checkHealth();
