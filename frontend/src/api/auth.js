import { apiFetch } from './client.js';

export function signup(data) {
  return apiFetch('/auth/signup', { method: 'POST', body: data });
}

export function login(data) {
  return apiFetch('/auth/login', { method: 'POST', body: data });
}

export function logout() {
  return apiFetch('/auth/logout', { method: 'POST', body: {} });
}
