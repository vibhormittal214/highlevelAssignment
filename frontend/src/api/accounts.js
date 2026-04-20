import { apiFetch } from './client.js';

export function getMyAccount() {
  return apiFetch('/accounts/me');
}
