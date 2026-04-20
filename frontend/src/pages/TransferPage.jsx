import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { transfer } from '../api/transactions.js';
import { useAuth } from '../context/AuthContext.jsx';
import Navbar from '../components/Navbar.jsx';
import Toast from '../components/Toast.jsx';
import LoadingSpinner from '../components/LoadingSpinner.jsx';
import { formatINR } from '../utils/formatters.js';

function newRow() {
  return { id: crypto.randomUUID(), recipient: '', amount: '', status: null, error: null, txnId: null };
}

const ERROR_LABELS = {
  INSUFFICIENT_FUNDS: 'Insufficient balance.',
  ACCOUNT_NOT_FOUND: 'Account not found.',
  ACCOUNT_INACTIVE: 'Account is not active.',
  LIMIT_EXCEEDED: 'Exceeds ₹2,00,000 per-transaction limit.',
  DAILY_LIMIT_EXCEEDED: 'You have already sent ₹2,00,000 to this account today.',
  SELF_TRANSFER: 'Cannot transfer to yourself.',
  SERIALIZATION_FAILURE: 'Concurrency conflict — please retry.',
};

export default function TransferPage() {
  const navigate = useNavigate();
  const { account, refreshAccount } = useAuth();
  const [rows, setRows] = useState([newRow()]);
  const [submitting, setSubmitting] = useState(false);
  const [toast, setToast] = useState(null);

  function addRow() {
    setRows((r) => [...r, newRow()]);
  }

  function removeRow(id) {
    setRows((r) => r.filter((row) => row.id !== id));
  }

  function updateRow(id, field, value) {
    setRows((r) => r.map((row) => (row.id === id ? { ...row, [field]: value, error: null } : row)));
  }

  async function handleSubmitAll() {
    // Client-side validation pass
    let hasError = false;
    setRows((r) =>
      r.map((row) => {
        const err = !row.recipient.trim()
          ? 'Recipient required.'
          : !row.amount || parseFloat(row.amount) <= 0
          ? 'Enter a valid amount.'
          : parseFloat(row.amount) > 200000
          ? 'Exceeds ₹2,00,000 limit.'
          : null;
        if (err) hasError = true;
        return { ...row, error: err };
      })
    );
    if (hasError) return;

    setSubmitting(true);
    setToast(null);

    // Snapshot row values — state may update during async work
    const snapshot = rows.map((r) => ({ ...r }));

    // Mark all pending
    setRows((r) => r.map((row) => ({ ...row, status: 'pending' })));

    // Fire all concurrently
    const results = await Promise.allSettled(
      snapshot.map((row) => transfer(row.recipient.trim(), parseFloat(row.amount)))
    );

    setRows((r) =>
      r.map((row, i) => {
        const res = results[i];
        if (res.status === 'fulfilled') {
          return { ...row, status: 'success', txnId: res.value.transaction_id, error: null };
        }
        const code = res.reason?.code;
        return { ...row, status: 'error', error: ERROR_LABELS[code] || res.reason?.message || 'Transfer failed.' };
      })
    );

    await refreshAccount();
    setSubmitting(false);

    const ok = results.filter((r) => r.status === 'fulfilled').length;
    const fail = results.filter((r) => r.status === 'rejected').length;
    if (fail === 0) {
      setToast({ type: 'success', message: `${ok} transfer${ok > 1 ? 's' : ''} completed successfully.` });
    } else if (ok === 0) {
      setToast({ type: 'error', message: `All ${fail} transfers failed.` });
    } else {
      setToast({ type: 'error', message: `${ok} succeeded, ${fail} failed.` });
    }
  }

  const pendingRows = rows.filter((r) => r.status !== 'success');
  const allDone = rows.length > 0 && rows.every((r) => r.status === 'success');

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      <main className="max-w-2xl mx-auto px-4 py-10">
        <div className="bg-white rounded-2xl shadow-md p-8">
          {/* Header */}
          <div className="flex items-center justify-between mb-1">
            <h2 className="text-xl font-bold text-gray-800">IMPS Transfer</h2>
            <span className="text-sm font-semibold text-blue-700">
              {account ? formatINR(account.balance) : '—'}
            </span>
          </div>
          <p className="text-gray-400 text-xs mb-6">
            Add multiple transfers and send them all at once. Each transfer is atomic — all succeed or individually roll back.
          </p>

          {/* Transfer rows */}
          <div className="flex flex-col gap-3 mb-5">
            {rows.map((row, i) => (
              <div
                key={row.id}
                className={`rounded-xl border p-4 transition-colors ${
                  row.status === 'success'
                    ? 'border-green-300 bg-green-50'
                    : row.status === 'error'
                    ? 'border-red-300 bg-red-50'
                    : row.status === 'pending'
                    ? 'border-blue-200 bg-blue-50 animate-pulse'
                    : 'border-gray-200'
                }`}
              >
                <div className="flex items-center gap-2 mb-2">
                  <span className="text-xs font-medium text-gray-400">Transfer #{i + 1}</span>
                  {row.status === 'success' && (
                    <span className="text-xs text-green-600 font-semibold">
                      ✓ Sent · ID: {row.txnId?.slice(0, 8)}…
                    </span>
                  )}
                  {row.status === 'error' && (
                    <span className="text-xs text-red-600 font-medium">{row.error}</span>
                  )}
                  {row.status === 'pending' && (
                    <span className="text-xs text-blue-500">Sending…</span>
                  )}
                  {rows.length > 1 && !submitting && row.status === null && (
                    <button
                      onClick={() => removeRow(row.id)}
                      className="ml-auto text-xs text-gray-400 hover:text-red-500 transition-colors"
                    >
                      Remove
                    </button>
                  )}
                </div>

                <div className="flex gap-3">
                  <input
                    className={`flex-1 rounded-md border px-3 py-2 text-sm shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                      row.error && !row.txnId ? 'border-red-400 bg-red-50' : 'border-gray-300 bg-white'
                    } disabled:bg-gray-50 disabled:text-gray-400`}
                    placeholder="Recipient account number"
                    value={row.recipient}
                    onChange={(e) => updateRow(row.id, 'recipient', e.target.value)}
                    disabled={row.status === 'success' || submitting}
                  />
                  <input
                    type="number"
                    className={`w-36 rounded-md border px-3 py-2 text-sm shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                      row.error && !row.txnId ? 'border-red-400 bg-red-50' : 'border-gray-300 bg-white'
                    } disabled:bg-gray-50 disabled:text-gray-400`}
                    placeholder="Amount ₹"
                    value={row.amount}
                    onChange={(e) => updateRow(row.id, 'amount', e.target.value)}
                    disabled={row.status === 'success' || submitting}
                  />
                </div>
              </div>
            ))}
          </div>

          {/* Actions */}
          <div className="flex items-center gap-4 flex-wrap">
            {!allDone && (
              <button
                type="button"
                onClick={addRow}
                disabled={submitting}
                className="text-sm text-blue-600 hover:text-blue-800 font-medium disabled:opacity-40 transition-colors"
              >
                + Add transfer
              </button>
            )}

            {allDone ? (
              <button
                type="button"
                onClick={() => navigate('/dashboard')}
                className="ml-auto bg-green-600 hover:bg-green-700 text-white font-semibold py-2 px-6 rounded-lg transition-colors"
              >
                Done — Back to Dashboard
              </button>
            ) : (
              <button
                type="button"
                onClick={handleSubmitAll}
                disabled={submitting}
                className="ml-auto bg-blue-600 hover:bg-blue-700 disabled:opacity-60 text-white font-semibold py-2 px-6 rounded-lg transition-colors flex items-center gap-2"
              >
                {submitting ? (
                  <>
                    <LoadingSpinner size="sm" />
                    Sending {pendingRows.length} transfer{pendingRows.length !== 1 ? 's' : ''}…
                  </>
                ) : (
                  `Send ${rows.length} Transfer${rows.length !== 1 ? 's' : ''}`
                )}
              </button>
            )}
          </div>

          <button
            type="button"
            onClick={() => navigate('/dashboard')}
            className="mt-4 text-sm text-gray-400 hover:underline w-full text-center block"
          >
            ← Back to Dashboard
          </button>
        </div>
      </main>
    </div>
  );
}
