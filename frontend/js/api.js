/**
 * api.js — Fetch API helper for JobQueue frontend.
 *
 * All backend endpoints are defined here.
 * Other JS files MUST use these functions instead of raw fetch().
 * Base URL is always the same origin (Single-Origin FileServer — no CORS).
 */

const API_BASE = '';   // Same-origin: no prefix needed

/**
 * Low-level fetch wrapper.
 * Throws a descriptive Error for non-2xx responses.
 * @param {string} path
 * @param {RequestInit} [options]
 * @returns {Promise<any>}
 */
async function apiFetch(path, options = {}) {
  const url = API_BASE + path;
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...options.headers },
    ...options,
  });

  // Parse body regardless of status so we can surface error messages.
  let body;
  const ct = res.headers.get('Content-Type') || '';
  if (ct.includes('application/json')) {
    body = await res.json();
  } else {
    body = await res.text();
  }

  if (!res.ok) {
    const msg = (body && body.error) ? body.error : `HTTP ${res.status}`;
    const err = new Error(msg);
    err.status = res.status;
    throw err;
  }

  return body;
}

/* ── Public API ────────────────────────────────────────────── */

/**
 * POST /jobs
 * @param {{ type: string, payload: string }} data
 * @returns {Promise<{ job_id: string, status: string, progress: number }>}
 */
export async function submitJob(data) {
  return apiFetch('/jobs', {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

/**
 * GET /jobs/{id}
 * @param {string} id
 * @returns {Promise<object>}  Full Job object
 */
export async function getJob(id) {
  return apiFetch(`/jobs/${id}`);
}

/**
 * GET /jobs
 * @returns {Promise<object[]>}  Array of Job objects (newest first)
 */
export async function listJobs() {
  return apiFetch('/jobs');
}

/**
 * GET /queue/stats
 * @returns {Promise<{ queued: number, processing: number, done: number, failed: number }>}
 */
export async function getQueueStats() {
  return apiFetch('/queue/stats');
}

/**
 * GET /health
 * @returns {Promise<{ status: string, redis: string, rabbitmq: string }>}
 */
export async function getHealth() {
  return apiFetch('/health');
}
