/**
 * detail.js — Logic for the Job Detail page (job-detail.html).
 *
 * Responsibilities:
 *  1. Read job ID from URL query param.
 *  2. Fetch job from GET /jobs/{id}.
 *  3. Render job metadata, progress bar, and status badge.
 *  4. Poll every 2 seconds, stop when status is "done" or "failed".
 */

import { getJob } from './api.js';
import { showToast, statusBadge, progressBar, formatDate, escapeHtml } from './utils.js';

/* ── DOM refs ─────────────────────────────────────────────── */
const loadingEl      = document.getElementById('detail-loading');
const errorEl        = document.getElementById('detail-error');
const errorMsgEl     = document.getElementById('detail-error-msg');
const contentEl      = document.getElementById('detail-content');

const elId           = document.getElementById('d-id');
const elType         = document.getElementById('d-type');
const elPayload      = document.getElementById('d-payload');
const elStatus       = document.getElementById('d-status');
const elProgress     = document.getElementById('d-progress');
const elProgressText = document.getElementById('d-progress-text');
const elCreatedAt    = document.getElementById('d-created-at');
const elUpdatedAt    = document.getElementById('d-updated-at');
const elProgressBar  = document.getElementById('d-progress-bar');
const pollingBadge   = document.getElementById('polling-badge');

/* ── State ────────────────────────────────────────────────── */
let pollTimer = null;
const POLL_INTERVAL = 2000; // 2 seconds per Blueprint §2 FR-07

/* ── Read job ID from URL ─────────────────────────────────── */
const params = new URLSearchParams(window.location.search);
const jobId  = params.get('id');

if (!jobId) {
  showError('No job ID provided. Please go back and submit a job.');
} else {
  loadJob();
}

/* ── Core fetch & render ──────────────────────────────────── */
async function loadJob() {
  try {
    const job = await getJob(jobId);
    render(job);

    // Start polling only if job is still in-progress.
    if (job.status !== 'done' && job.status !== 'failed') {
      startPolling();
    } else {
      stopPolling();
    }
  } catch (err) {
    if (err.status === 404) {
      showError(`Job "${escapeHtml(jobId)}" not found.`);
    } else {
      showError(err.message || 'Failed to load job details.');
    }
  }
}

function render(job) {
  loadingEl.classList.add('d-none');
  errorEl.classList.add('d-none');
  contentEl.classList.remove('d-none');

  elId.textContent      = job.id;
  elType.textContent    = job.type;
  elPayload.textContent = job.payload;
  elStatus.innerHTML    = statusBadge(job.status);
  elCreatedAt.textContent = formatDate(job.created_at);
  elUpdatedAt.textContent = formatDate(job.updated_at);

  const pct = Math.min(100, Math.max(0, job.progress || 0));
  elProgressBar.innerHTML  = progressBar(pct, job.status);
  elProgressText.textContent = `${pct}%`;

  document.title = `Job ${job.id.slice(0, 8)} — ${job.status} | JobQueue`;
}

function startPolling() {
  if (pollTimer) return;
  pollingBadge.classList.remove('d-none');

  pollTimer = setInterval(async () => {
    try {
      const job = await getJob(jobId);
      render(job);

      if (job.status === 'done') {
        stopPolling();
        showToast('Job completed successfully!', 'success');
      } else if (job.status === 'failed') {
        stopPolling();
        showToast('Job failed.', 'danger');
      }
    } catch {
      // Transient network error — keep polling.
    }
  }, POLL_INTERVAL);
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
  pollingBadge.classList.add('d-none');
}

function showError(msg) {
  loadingEl.classList.add('d-none');
  contentEl.classList.add('d-none');
  errorMsgEl.textContent = msg;
  errorEl.classList.remove('d-none');
}

// Stop polling when page is hidden / closed.
window.addEventListener('beforeunload', stopPolling);
