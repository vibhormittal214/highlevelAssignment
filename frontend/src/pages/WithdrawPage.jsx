import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { withdraw } from '../api/transactions.js';
import { useAuth } from '../context/AuthContext.jsx';
import Navbar from '../components/Navbar.jsx';
import FormField from '../components/FormField.jsx';
import Toast from '../components/Toast.jsx';
import LoadingSpinner from '../components/LoadingSpinner.jsx';
import { validateAmount } from '../utils/validators.js';
import { formatINR } from '../utils/formatters.js';

export default function WithdrawPage() {
  const navigate = useNavigate();
  const { account, refreshAccount } = useAuth();
  const [amount, setAmount] = useState('');
  const [amountError, setAmountError] = useState(null);
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState(null);

  async function handleSubmit(e) {
    e.preventDefault();
    const err = validateAmount(amount);
    if (err) { setAmountError(err); return; }

    setLoading(true);
    setToast(null);
    try {
      const data = await withdraw(parseFloat(amount));
      await refreshAccount();
      setToast({ type: 'success', message: `Withdrew ${formatINR(amount)} — Txn ID: ${data.transaction_id}` });
      setAmount('');
      setTimeout(() => navigate('/dashboard'), 1500);
    } catch (err) {
      if (err.code === 'INSUFFICIENT_FUNDS') {
        setAmountError(`Insufficient balance. Current balance: ${account ? formatINR(account.balance) : '—'}`);
      } else {
        setToast({ type: 'error', message: err.message || 'Withdrawal failed.' });
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      <main className="max-w-md mx-auto px-4 py-10">
        <div className="bg-white rounded-2xl shadow-md p-8">
          <h2 className="text-xl font-bold text-gray-800 mb-1">Withdraw Money</h2>
          <p className="text-gray-500 text-sm mb-6">
            Available balance: <span className="font-semibold text-blue-700">{account ? formatINR(account.balance) : '—'}</span>
          </p>

          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <FormField
              label="Amount (₹)"
              name="amount"
              type="number"
              value={amount}
              onChange={(e) => { setAmount(e.target.value); setAmountError(null); }}
              error={amountError}
              required
              placeholder="e.g. 10000"
            />
            <button
              type="submit"
              disabled={loading}
              className="bg-orange-500 hover:bg-orange-600 disabled:opacity-60 text-white font-semibold py-2.5 rounded-lg transition-colors flex items-center justify-center gap-2"
            >
              {loading ? <><LoadingSpinner size="sm" /> Processing…</> : 'Withdraw'}
            </button>
            <button type="button" onClick={() => navigate('/dashboard')} className="text-sm text-gray-500 hover:underline text-center">
              ← Back to Dashboard
            </button>
          </form>
        </div>
      </main>
    </div>
  );
}
