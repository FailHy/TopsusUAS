/**
 * submit.js — Logic for the Submit Job page (index.html).
 *
 * Responsibilities:
 *  1. Client-side validation of form inputs.
 *  2. POST /jobs via api.js.
 *  3. UX states: idle → loading → success → redirect.
 *  4. Display recent jobs list on the page.
 */

import { submitJob, listJobs } from './api.js';
import { showToast, statusBadge, formatDate, escapeHtml, shortId } from './utils.js';

/* ── DOM refs ─────────────────────────────────────────────── */
const form        = document.getElementById('submit-form');
const typeInput   = document.getElementById('job-type');
const payloadInput= document.getElementById('job-payload');
const submitBtn   = document.getElementById('submit-btn');
const btnLabel    = document.getElementById('btn-label');
const btnSpinner  = document.getElementById('btn-spinner');
const resultAlert = document.getElementById('result-alert');
const jobIdSpan   = document.getElementById('result-job-id');
const detailLink  = document.getElementById('result-detail-link');
const recentBody  = document.getElementById('recent-jobs-body');
const recentSection = document.getElementById('recent-section');

/* ── Form submission ──────────────────────────────────────── */
form.addEventListener('submit', async (e) => {
  e.preventDefault();

  const type    = typeInput.value.trim();
  const payload = payloadInput.value.trim();

  // Client-side validation (mirrors backend validation).
  if (!type) {
    typeInput.classList.add('is-invalid');
    typeInput.focus();
    return;
  }
  if (!payload) {
    payloadInput.classList.add('is-invalid');
    payloadInput.focus();
    return;
  }

  typeInput.classList.remove('is-invalid');
  payloadInput.classList.remove('is-invalid');

  setLoading(true);
  resultAlert.classList.add('d-none');

  try {
    const res = await submitJob({ type, payload });

    // Show success alert with job ID.
    jobIdSpan.textContent = res.job_id;
    detailLink.href = `/job-detail.html?id=${res.job_id}`;
    resultAlert.classList.remove('d-none');

    showToast('Job submitted successfully!', 'success');
    form.reset();

    // Redirect to detail page after brief pause so user sees confirmation.
    setTimeout(() => {
      window.location.href = `/job-detail.html?id=${res.job_id}`;
    }, 1500);

  } catch (err) {
    showToast(err.message || 'Failed to submit job.', 'danger');
  } finally {
    setLoading(false);
  }
});

/* ── Input validation feedback ─────────────────────────────── */
typeInput.addEventListener('input', () => typeInput.classList.remove('is-invalid'));
payloadInput.addEventListener('input', () => payloadInput.classList.remove('is-invalid'));

/* ── Loading state ─────────────────────────────────────────── */
function setLoading(active) {
  submitBtn.disabled = active;
  btnLabel.textContent  = active ? 'Submitting…' : 'Submit Job';
  btnSpinner.classList.toggle('d-none', !active);
}

/* ── Recent jobs table ─────────────────────────────────────── */
async function loadRecentJobs() {
  try {
    const jobs = await listJobs();
    const recent = jobs.slice(0, 5);   // show latest 5 on home page

    if (recent.length === 0) {
      recentBody.innerHTML = `
        <tr>
          <td colspan="4" class="empty-state">
            <i class="bi bi-inbox"></i>
            No jobs yet. Submit your first job above!
          </td>
        </tr>`;
      return;
    }

    recentBody.innerHTML = recent.map(j => `
      <tr class="table-clickable-row" data-id="${escapeHtml(j.id)}" style="cursor:pointer">
        <td><span class="job-id">${escapeHtml(shortId(j.id))}</span></td>
        <td>${escapeHtml(j.type)}</td>
        <td>${statusBadge(j.status)}</td>
        <td>${formatDate(j.created_at)}</td>
      </tr>`).join('');

    // Click row → detail page.
    recentBody.querySelectorAll('.table-clickable-row').forEach(row => {
      row.addEventListener('click', () => {
        window.location.href = `/job-detail.html?id=${row.dataset.id}`;
      });
    });

    recentSection.classList.remove('d-none');
  } catch {
    // Non-critical; don't block the submit form.
  }
}

loadRecentJobs();
