/**
 * monitor.js — Logic for the Queue Monitor page (monitor.html).
 *
 * Responsibilities:
 *  1. Fetch GET /queue/stats on load and every 2 seconds.
 *  2. Render stat cards: queued, processing, done, failed.
 *  3. Fetch and render full job table from GET /jobs.
 *  4. Show health status from GET /health.
 */

import { getQueueStats, listJobs, getHealth } from './api.js';
import { showToast, statusBadge, progressBar, formatDate, escapeHtml, shortId } from './utils.js';

/* ── DOM refs ─────────────────────────────────────────────── */
const elQueued     = document.getElementById('stat-queued');
const elProcessing = document.getElementById('stat-processing');
const elDone       = document.getElementById('stat-done');
const elFailed     = document.getElementById('stat-failed');
const jobsBody     = document.getElementById('monitor-jobs-body');
const healthRedis  = document.getElementById('health-redis');
const healthRabbit = document.getElementById('health-rabbitmq');
const lastUpdated  = document.getElementById('last-updated');
const refreshBtn   = document.getElementById('refresh-btn');

/* ── State ────────────────────────────────────────────────── */
let pollTimer = null;
const POLL_INTERVAL = 2000;

/* ── Init ─────────────────────────────────────────────────── */
loadAll();
startPolling();

refreshBtn?.addEventListener('click', () => {
  loadAll();
  showToast('Refreshed!', 'info');
});

/* ── Polling ──────────────────────────────────────────────── */
function startPolling() {
  if (pollTimer) return;
  pollTimer = setInterval(loadAll, POLL_INTERVAL);
}

window.addEventListener('beforeunload', () => {
  if (pollTimer) clearInterval(pollTimer);
});

/* ── Load all data ────────────────────────────────────────── */
async function loadAll() {
  await Promise.all([loadStats(), loadJobs(), loadHealth()]);
  lastUpdated.textContent = new Date().toLocaleTimeString('id-ID');
}

/* ── Stats ────────────────────────────────────────────────── */
async function loadStats() {
  try {
    const s = await getQueueStats();
    elQueued.textContent     = s.queued     ?? 0;
    elProcessing.textContent = s.processing ?? 0;
    elDone.textContent       = s.done       ?? 0;
    elFailed.textContent     = s.failed     ?? 0;
  } catch {
    // Non-fatal; keep stale values.
  }
}

/* ── Jobs table ───────────────────────────────────────────── */
async function loadJobs() {
  try {
    const jobs = await listJobs();

    if (jobs.length === 0) {
      jobsBody.innerHTML = `
        <tr>
          <td colspan="6">
            <div class="empty-state">
              <i class="bi bi-inbox"></i>
              No jobs submitted yet.
            </div>
          </td>
        </tr>`;
      return;
    }

    jobsBody.innerHTML = jobs.map(j => `
      <tr class="monitor-row" data-id="${escapeHtml(j.id)}" style="cursor:pointer">
        <td><span class="job-id">${escapeHtml(shortId(j.id))}</span></td>
        <td>${escapeHtml(j.type)}</td>
        <td>${statusBadge(j.status)}</td>
        <td style="min-width:140px">
          ${progressBar(j.progress ?? 0, j.status)}
        </td>
        <td>${formatDate(j.created_at)}</td>
        <td>${formatDate(j.updated_at)}</td>
      </tr>`).join('');

    jobsBody.querySelectorAll('.monitor-row').forEach(row => {
      row.addEventListener('click', () => {
        window.location.href = `/job-detail.html?id=${row.dataset.id}`;
      });
    });
  } catch {
    jobsBody.innerHTML = `
      <tr><td colspan="6" class="text-danger text-center py-3">
        Failed to load jobs.
      </td></tr>`;
  }
}

/* ── Health ───────────────────────────────────────────────── */
async function loadHealth() {
  try {
    const h = await getHealth();
    setHealthDot(healthRedis,  h.redis    === 'connected');
    setHealthDot(healthRabbit, h.rabbitmq === 'connected');
  } catch {
    setHealthDot(healthRedis,  false);
    setHealthDot(healthRabbit, false);
  }
}

function setHealthDot(el, ok) {
  if (!el) return;
  el.className = `health-dot ${ok ? 'ok' : 'error'}`;
  el.title     = ok ? 'Connected' : 'Disconnected';
}
