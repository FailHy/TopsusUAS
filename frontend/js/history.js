/**
 * history.js — Logic for the History page (history.html).
 *
 * Responsibilities:
 *  1. Fetch GET /jobs on load.
 *  2. Render full job history table.
 *  3. Click row → Job Detail page.
 */

import { listJobs } from './api.js';
import { showToast, statusBadge, progressBar, formatDate, escapeHtml, shortId } from './utils.js';

/* ── DOM refs ─────────────────────────────────────────────── */
const tableBody   = document.getElementById('history-body');
const loadingEl   = document.getElementById('history-loading');
const errorEl     = document.getElementById('history-error');
const emptyEl     = document.getElementById('history-empty');
const countEl     = document.getElementById('history-count');
const refreshBtn  = document.getElementById('refresh-btn');
const filterInput = document.getElementById('filter-input');
const filterStatus= document.getElementById('filter-status');

/* ── State ────────────────────────────────────────────────── */
let allJobs = [];

/* ── Init ─────────────────────────────────────────────────── */
loadHistory();

refreshBtn?.addEventListener('click', () => {
  loadHistory();
  showToast('History refreshed', 'info');
});

filterInput?.addEventListener('input',  renderTable);
filterStatus?.addEventListener('change', renderTable);

/* ── Data loading ─────────────────────────────────────────── */
async function loadHistory() {
  showLoading(true);
  errorEl.classList.add('d-none');

  try {
    allJobs = await listJobs();
    renderTable();
  } catch (err) {
    errorEl.querySelector('#history-error-msg').textContent =
      err.message || 'Failed to load job history.';
    errorEl.classList.remove('d-none');
  } finally {
    showLoading(false);
  }
}

/* ── Render ───────────────────────────────────────────────── */
function renderTable() {
  const query  = (filterInput?.value || '').toLowerCase();
  const status = filterStatus?.value || '';

  const filtered = allJobs.filter(j => {
    const matchQuery  = !query  || j.id.toLowerCase().includes(query) || j.type.toLowerCase().includes(query);
    const matchStatus = !status || j.status === status;
    return matchQuery && matchStatus;
  });

  countEl.textContent = `${filtered.length} job${filtered.length !== 1 ? 's' : ''}`;

  if (filtered.length === 0) {
    tableBody.innerHTML = '';
    emptyEl.classList.remove('d-none');
    return;
  }

  emptyEl.classList.add('d-none');
  tableBody.innerHTML = filtered.map(j => `
    <tr class="history-row" data-id="${escapeHtml(j.id)}" style="cursor:pointer">
      <td>
        <span class="job-id" title="${escapeHtml(j.id)}">${escapeHtml(shortId(j.id))}</span>
      </td>
      <td>${escapeHtml(j.type)}</td>
      <td>
        <span class="text-muted small" style="max-width:180px;display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;"
              title="${escapeHtml(j.payload)}">${escapeHtml(j.payload)}</span>
      </td>
      <td>${statusBadge(j.status)}</td>
      <td style="min-width:120px">
        ${progressBar(j.progress ?? 0, j.status)}
        <small class="text-muted">${j.progress ?? 0}%</small>
      </td>
      <td class="text-nowrap">${formatDate(j.created_at)}</td>
      <td class="text-nowrap">${formatDate(j.updated_at)}</td>
    </tr>`).join('');

  tableBody.querySelectorAll('.history-row').forEach(row => {
    row.addEventListener('click', () => {
      window.location.href = `/job-detail.html?id=${row.dataset.id}`;
    });
  });
}

function showLoading(active) {
  loadingEl.classList.toggle('d-none', !active);
}
