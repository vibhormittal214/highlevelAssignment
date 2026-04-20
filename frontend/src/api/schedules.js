import { apiFetch } from './client.js';

export function getSchedules() {
  return apiFetch('/schedules');
}

export function createSchedule(data) {
  return apiFetch('/schedules', { method: 'POST', body: data });
}

export function cancelSchedule(id) {
  return apiFetch(`/schedules/${id}`, { method: 'DELETE', body: {} });
}
