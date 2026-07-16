/**
 * utils.js — Shared utility functions for all pages.
 *
 * Includes: toast, badge helpers, date formatting, progress bar rendering.
 */

/* ── Toast Notification ────────────────────────────────────── */

/**
 * Show a Bootstrap-style toast in the #toast-container div.
 * @param {string} message
 * @param {'success'|'danger'|'warning'|'info'} [type='info']
 */
export function showToast(message, type = 'info') {
  const container = document.getElementById('toast-container');
  if (!container) return;

  const iconMap = {
    success: 'bi-check-circle-fill',
    danger:  'bi-x-circle-fill',
    warning: 'bi-exclamation-triangle-fill',
    info:    'bi-info-circle-fill',
  };

  const toast = document.createElement('div');
  toast.className = `toast align-items-center text-bg-${type} border-0 show`;
  toast.setAttribute('role', 'alert');
  toast.setAttribute('aria-live', 'assertive');
  toast.innerHTML = `
    <div class="d-flex">
      <div class="toast-body">
        <i class="bi ${iconMap[type] || 'bi-info-circle-fill'} me-2"></i>${escapeHtml(message)}
      </div>
      <button type="button" class="btn-close btn-close-white me-2 m-auto"
              aria-label="Close"></button>
    </div>`;

  toast.querySelector('.btn-close').addEventListener('click', () => toast.remove());
  container.appendChild(toast);

  setTimeout(() => {
    toast.classList.remove('show');
    setTimeout(() => toast.remove(), 300);
  }, 4000);
}

/* ── Badge ─────────────────────────────────────────────────── */

/**
 * Return a Bootstrap badge HTML string for a job status.
 * @param {string} status
 * @returns {string} HTML
 */
export function statusBadge(status) {
  const cfg = {
    queued:     { cls: 'bg-secondary', icon: 'bi-clock',              label: 'Queued' },
    processing: { cls: 'bg-warning text-dark', icon: 'bi-arrow-repeat', label: 'Processing' },
    done:       { cls: 'bg-success',   icon: 'bi-check-circle',       label: 'Done' },
    failed:     { cls: 'bg-danger',    icon: 'bi-x-circle',           label: 'Failed' },
  };
  const s = cfg[status] || { cls: 'bg-secondary', icon: 'bi-question', label: status };
  return `<span class="badge ${s.cls}">
    <i class="bi ${s.icon} me-1"></i>${s.label}
  </span>`;
}

/* ── Progress Bar ───────────────────────────────────────────── */

/**
 * Render an animated Bootstrap progress bar.
 * @param {number} progress  0..100
 * @param {string} status
 * @returns {string} HTML
 */
export function progressBar(progress, status) {
  const pct = Math.min(100, Math.max(0, progress));
  const isActive = status === 'processing';
  const colorMap = {
    queued:     'bg-secondary',
    processing: 'bg-warning',
    done:       'bg-success',
    failed:     'bg-danger',
  };
  const color = colorMap[status] || 'bg-secondary';
  const animated = isActive
    ? 'progress-bar-striped progress-bar-animated progress-bar-animated-custom'
    : '';

  return `
    <div class="progress" style="height:18px;" role="progressbar"
         aria-valuenow="${pct}" aria-valuemin="0" aria-valuemax="100"
         aria-label="Progress ${pct}%">
      <div class="progress-bar ${color} ${animated}" style="width:${pct}%">
        ${pct > 10 ? pct + '%' : ''}
      </div>
    </div>`;
}

/* ── Date / Time ────────────────────────────────────────────── */

/**
 * Format an ISO timestamp into a human-readable local string.
 * @param {string} iso
 * @returns {string}
 */
export function formatDate(iso) {
  if (!iso) return '—';
  try {
    return new Date(iso).toLocaleString('id-ID', {
      day:    '2-digit',
      month:  'short',
      year:   'numeric',
      hour:   '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  } catch {
    return iso;
  }
}

/**
 * Return a short relative time string (e.g. "2 min ago").
 * @param {string} iso
 * @returns {string}
 */
export function timeAgo(iso) {
  if (!iso) return '—';
  const diff = Date.now() - new Date(iso).getTime();
  const sec  = Math.floor(diff / 1000);
  if (sec < 60)  return `${sec}s ago`;
  const min = Math.floor(sec / 60);
  if (min < 60)  return `${min}m ago`;
  const hr  = Math.floor(min / 60);
  if (hr  < 24)  return `${hr}h ago`;
  return `${Math.floor(hr / 24)}d ago`;
}

/* ── Security ───────────────────────────────────────────────── */

/**
 * Escape HTML special characters to prevent XSS.
 * @param {string} str
 * @returns {string}
 */
export function escapeHtml(str) {
  if (str == null) return '';
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');
}

/* ── Short ID ───────────────────────────────────────────────── */

/**
 * Return first 8 chars of a UUID for compact display.
 * @param {string} id
 * @returns {string}
 */
export function shortId(id) {
  return id ? id.slice(0, 8) + '…' : '—';
}
