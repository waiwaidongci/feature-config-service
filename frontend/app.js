const $ = (id) => document.getElementById(id);
$('api-url').value = window.location.origin;
const api = () => $('api-url').value.replace(/\/$/, '');
const message = (text, error = false) => { $('message').textContent = text; $('message').classList.toggle('error', error); };
async function request(path, options = {}) {
  const response = await fetch(`${api()}${path}`, { headers: { 'Content-Type': 'application/json' }, ...options });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || `Request failed (${response.status})`);
  return body;
}
async function checkHealth() {
  try { await request('/healthz'); $('health-dot').className = 'ok'; $('health-label').textContent = 'Service healthy'; message('Connected and ready.'); }
  catch (error) { $('health-dot').className = 'bad'; $('health-label').textContent = 'Service unavailable'; message(error.message, true); }
}
async function loadEnvironments() {
  const project = encodeURIComponent($('scope-project').value.trim());
  try { const data = await request(`/v1/environments?project_id=${project}`); $('environments').innerHTML = data.map((item) => `<li><strong>${item.name}</strong><span>${item.id} · ${item.project_id}</span></li>`).join('') || '<li class="empty">No environments in this scope</li>'; }
  catch (error) { message(error.message, true); }
}
async function loadFlags() {
  const project = encodeURIComponent($('scope-project').value.trim());
  const environment = encodeURIComponent($('scope-environment').value.trim());
  try { const data = await request(`/v1/flags?project_id=${project}&environment_id=${environment}`); $('flags').innerHTML = data.map((item) => `<li><strong>${item.key}</strong><span>${item.id} · ${item.type} · ${item.status}</span></li>`).join('') || '<li class="empty">No flags in this scope</li>'; }
  catch (error) { message(error.message, true); }
}
function formData(form) { return Object.fromEntries(new FormData(form).entries()); }
$('check').addEventListener('click', checkHealth);
$('refresh').addEventListener('click', loadEnvironments);
$('refresh-flags').addEventListener('click', loadFlags);
$('project-form').addEventListener('submit', async (event) => { event.preventDefault(); try { await request('/v1/projects', { method: 'POST', body: JSON.stringify(formData(event.target)) }); event.target.reset(); message('Project created.'); } catch (error) { message(error.message, true); } });
$('environment-form').addEventListener('submit', async (event) => { event.preventDefault(); const data = formData(event.target); try { await request('/v1/environments', { method: 'POST', body: JSON.stringify(data) }); $('scope-project').value = data.project_id; event.target.reset(); message('Environment added.'); await loadEnvironments(); } catch (error) { message(error.message, true); } });
$('flag-form').addEventListener('submit', async (event) => { event.preventDefault(); const data = formData(event.target); data.default_value = data.type === 'boolean' ? data.default_value === 'true' : data.default_value; try { await request('/v1/flags', { method: 'POST', body: JSON.stringify(data) }); $('scope-project').value = data.project_id; $('scope-environment').value = data.environment_id; event.target.reset(); message('Flag created.'); await loadFlags(); } catch (error) { message(error.message, true); } });
$('evaluate-form').addEventListener('submit', async (event) => { event.preventDefault(); const data = formData(event.target); data.tags = Object.fromEntries((data.tags || '').split(',').filter(Boolean).map((pair) => pair.split('='))); try { $('evaluation').textContent = JSON.stringify(await request('/v1/evaluate', { method: 'POST', body: JSON.stringify(data) }), null, 2); } catch (error) { $('evaluation').textContent = error.message; } });
checkHealth(); loadEnvironments(); loadFlags();
