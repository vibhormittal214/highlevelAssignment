import React, { useState } from 'react';
import { formatINR, formatIST, truncateID } from '../utils/formatters.js';
import { cancelSchedule } from '../api/schedules.js';

const statusColor = {
  active: 'bg-blue-100 text-blue-700',
  completed: 'bg-green-100 text-green-700',
  cancelled: 'bg-gray-100 text-gray-600',
  failed: 'bg-red-100 text-red-700',
};

export default function ScheduleTable({ schedules, onRefresh }) {
  const [cancelling, setCancelling] = useState(null);
  const [error, setError] = useState(null);

  if (!schedules || schedules.length === 0) {
    return <p className="text-gray-500 text-sm py-4">No scheduled payments.</p>;
  }

  async function handleCancel(id) {
    setCancelling(id);
    setError(null);
    try {
      await cancelSchedule(id);
      onRefresh();
    } catch (e) {
      setError(e.message || 'Failed to cancel schedule.');
    } finally {
      setCancelling(null);
    }
  }

  return (
    <div className="overflow-x-auto rounded-lg border border-gray-200">
      {error && <p className="text-red-600 text-sm p-3">{error}</p>}
      <table className="min-w-full text-sm">
        <thead className="bg-gray-50 text-gray-600">
          <tr>
            <th className="px-4 py-3 text-left font-medium">ID</th>
            <th className="px-4 py-3 text-left font-medium">Beneficiary A/C</th>
            <th className="px-4 py-3 text-right font-medium">Amount</th>
            <th className="px-4 py-3 text-center font-medium">Type</th>
            <th className="px-4 py-3 text-center font-medium">Frequency</th>
            <th className="px-4 py-3 text-left font-medium">Next Run (IST)</th>
            <th className="px-4 py-3 text-center font-medium">Status</th>
            <th className="px-4 py-3 text-center font-medium">Action</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-100 bg-white">
          {schedules.map((s) => (
            <tr key={s.id} className="hover:bg-gray-50">
              <td className="px-4 py-3 font-mono text-xs text-gray-500">{truncateID(s.id)}</td>
              <td className="px-4 py-3 font-mono text-xs">{s.recipient_account_number}</td>
              <td className="px-4 py-3 text-right font-semibold">{formatINR(s.amount)}</td>
              <td className="px-4 py-3 text-center capitalize">{s.type?.replace('_', '-') ?? '—'}</td>
              <td className="px-4 py-3 text-center capitalize">{s.frequency || '—'}</td>
              <td className="px-4 py-3 text-xs text-gray-500">{formatIST(s.next_run_at)}</td>
              <td className="px-4 py-3 text-center">
                <span className={`inline-block rounded-full px-2 py-0.5 text-xs font-medium ${statusColor[s.status] || ''}`}>
                  {s.status}
                </span>
              </td>
              <td className="px-4 py-3 text-center">
                {s.status === 'active' && (
                  <button
                    onClick={() => handleCancel(s.id)}
                    disabled={cancelling === s.id}
                    className="text-xs text-red-600 hover:text-red-800 disabled:opacity-50 font-medium"
                  >
                    {cancelling === s.id ? 'Cancelling…' : 'Cancel'}
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
