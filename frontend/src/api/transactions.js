import { apiFetch } from './client.js';

export function getTransactions(page = 1, limit = 20) {
  return apiFetch(`/transactions?page=${page}&limit=${limit}`);
}

export function deposit(amount) {
  return apiFetch('/transactions/deposit', { method: 'POST', body: { amount } });
}

export function withdraw(amount) {
  return apiFetch('/transactions/withdraw', { method: 'POST', body: { amount } });
}

export function transfer(recipientAccountNumber, amount) {
  return apiFetch('/transactions/transfer', {
    method: 'POST',
    body: { recipient_account_number: recipientAccountNumber, amount },
  });
}

export function reverseTransaction(txID) {
  return apiFetch(`/transactions/${txID}/reverse`, { method: 'POST', body: {} });
}
