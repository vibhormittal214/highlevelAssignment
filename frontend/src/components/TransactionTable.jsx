import React, { useState } from 'react';
import { formatINR, formatIST, truncateID } from '../utils/formatters.js';
import { useAuth } from '../context/AuthContext.jsx';
import { reverseTransaction } from '../api/transactions.js';

const statusColor = {
  success: 'bg-green-100 text-green-700',
  failed: 'bg-red-100 text-red-700',
};

export default function TransactionTable({ transactions, onRefresh }) {
  const { account } = useAuth();
  const [reversing, setReversing] = useState(null);
  const [error, setError] = useState(null);

  if (!transactions || transactions.length === 0) {
    return <p className="text-gray-500 text-sm py-4">No transactions yet.</p>;
  }

  async function handleReverse(txId) {
    setReversing(txId);
    setError(null);
    try {
      await reverseTransaction(txId);
      if (onRefresh) onRefresh();
    } catch (e) {
      setError(e.message || 'Reversal failed.');
    } finally {
      setReversing(null);
    }
  }

  return (
    <div className="overflow-x-auto rounded-lg border border-gray-200">
      {error && <p className="text-red-600 text-sm p-3 border-b border-red-100">{error}</p>}
      <table className="min-w-full text-sm">
        <thead className="bg-gray-50 text-gray-600">
          <tr>
            <th className="px-4 py-3 text-left font-medium">ID</th>
            <th className="px-4 py-3 text-left font-medium">Type</th>
            <th className="px-4 py-3 text-left font-medium">Counterparty A/C</th>
            <th className="px-4 py-3 text-right font-medium">Amount</th>
            <th className="px-4 py-3 text-center font-medium">Direction</th>
            <th className="px-4 py-3 text-center font-medium">Status</th>
            <th className="px-4 py-3 text-left font-medium">Date & Time (IST)</th>
            <th className="px-4 py-3 text-center font-medium">Action</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-100 bg-white">
          {transactions.map((tx) => {
            const isCredit = tx.recipient_account_id === account?.account_id || tx.type === 'deposit';
            const isDebit = tx.sender_account_id === account?.account_id || tx.type === 'withdrawal';
            const direction = isCredit && !isDebit ? 'CREDIT' : 'DEBIT';
            const directionColor =
              direction === 'CREDIT' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700';

            const typeLabel = tx.reversal_of ? 'reversal' : tx.type.replace(/_/g, ' ');

            // Show the OTHER party's account number
            const counterparty = direction === 'DEBIT'
              ? tx.recipient_account_number
              : tx.sender_account_number;

            const canReverse =
              tx.type === 'imps_transfer' &&
              tx.status === 'success' &&
              !tx.reversed &&
              !tx.reversal_of &&
              tx.sender_account_id === account?.account_id;

            return (
              <tr key={tx.id} className={`hover:bg-gray-50 ${tx.reversed ? 'opacity-60' : ''}`}>
                <td className="px-4 py-3 font-mono text-xs text-gray-500">
                  {truncateID(tx.id)}
                  {tx.reversal_of && (
                    <span className="block text-gray-400">↩ {truncateID(tx.reversal_of)}</span>
                  )}
                </td>
                <td className="px-4 py-3 capitalize">{typeLabel}</td>
                <td className="px-4 py-3 font-mono text-xs text-gray-700">
                  {counterparty || <span className="text-gray-400">—</span>}
                </td>
                <td className="px-4 py-3 text-right font-semibold">{formatINR(tx.amount)}</td>
                <td className="px-4 py-3 text-center">
                  <span className={`inline-block rounded-full px-2 py-0.5 text-xs font-medium ${directionColor}`}>
                    {direction}
                  </span>
                </td>
                <td className="px-4 py-3 text-center">
                  {tx.reversed ? (
                    <span className="inline-block rounded-full px-2 py-0.5 text-xs font-medium bg-gray-100 text-gray-500">
                      reversed
                    </span>
                  ) : (
                    <span className={`inline-block rounded-full px-2 py-0.5 text-xs font-medium ${statusColor[tx.status] || ''}`}>
                      {tx.status}
                    </span>
                  )}
                </td>
                <td className="px-4 py-3 text-gray-500 text-xs">{formatIST(tx.created_at)}</td>
                <td className="px-4 py-3 text-center">
                  {canReverse && (
                    <button
                      onClick={() => handleReverse(tx.id)}
                      disabled={reversing === tx.id}
                      className="text-xs text-orange-600 hover:text-orange-800 disabled:opacity-50 font-medium transition-colors"
                    >
                      {reversing === tx.id ? 'Reversing…' : 'Reverse'}
                    </button>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
