import React, { useEffect, useState, useCallback } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext.jsx';
import Navbar from '../components/Navbar.jsx';
import TransactionTable from '../components/TransactionTable.jsx';
import ScheduleTable from '../components/ScheduleTable.jsx';
import LoadingSpinner from '../components/LoadingSpinner.jsx';
import { getTransactions } from '../api/transactions.js';
import { getSchedules } from '../api/schedules.js';
import { formatINR } from '../utils/formatters.js';

const ACTION_BUTTONS = [
  { to: '/deposit', label: '+ Deposit', color: 'bg-green-600 hover:bg-green-700' },
  { to: '/withdraw', label: '− Withdraw', color: 'bg-orange-500 hover:bg-orange-600' },
  { to: '/transfer', label: '⇄ Transfer', color: 'bg-blue-600 hover:bg-blue-700' },
  { to: '/schedule', label: '⏰ Schedule', color: 'bg-purple-600 hover:bg-purple-700' },
];

export default function DashboardPage() {
  const { account, refreshAccount } = useAuth();
  const [txns, setTxns] = useState([]);
  const [txTotal, setTxTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [schedules, setSchedules] = useState([]);
  const [loadingTx, setLoadingTx] = useState(true);
  const [loadingSched, setLoadingSched] = useState(true);
  const limit = 10;

  const fetchTransactions = useCallback(async (p) => {
    setLoadingTx(true);
    try {
      const data = await getTransactions(p, limit);
      setTxns(data.transactions || []);
      setTxTotal(data.total || 0);
    } catch (_) {
      // silent
    } finally {
      setLoadingTx(false);
    }
  }, []);

  const fetchSchedules = useCallback(async () => {
    setLoadingSched(true);
    try {
      const data = await getSchedules();
      setSchedules(Array.isArray(data) ? data : []);
    } catch (_) {
      setSchedules([]);
    } finally {
      setLoadingSched(false);
    }
  }, []);

  useEffect(() => {
    fetchTransactions(page);
  }, [page, fetchTransactions]);

  useEffect(() => {
    fetchSchedules();
  }, [fetchSchedules]);

  const totalPages = Math.ceil(txTotal / limit);

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <main className="max-w-6xl mx-auto px-4 py-8 space-y-8">

        {/* Account Summary Card */}
        <div className="bg-gradient-to-r from-blue-600 to-blue-800 rounded-2xl text-white p-6 shadow-lg">
          <p className="text-blue-200 text-sm mb-1">Account Balance</p>
          <p className="text-4xl font-bold mb-4">{account ? formatINR(account.balance) : '—'}</p>
          <div className="flex flex-wrap gap-6 text-sm">
            <div>
              <p className="text-blue-300">Account Holder</p>
              <p className="font-semibold">{account?.full_name}</p>
            </div>
            <div>
              <p className="text-blue-300">Account Number</p>
              <p className="font-mono font-semibold">{account?.account_number}</p>
            </div>
            <div>
              <p className="text-blue-300">Status</p>
              <p className="font-semibold capitalize">{account?.status}</p>
            </div>
          </div>
        </div>

        {/* Action Buttons */}
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
          {ACTION_BUTTONS.map((btn) => (
            <Link
              key={btn.to}
              to={btn.to}
              className={`${btn.color} text-white rounded-xl py-3 text-center font-semibold text-sm transition-colors shadow`}
            >
              {btn.label}
            </Link>
          ))}
        </div>

        {/* Transaction History */}
        <section>
          <h2 className="text-lg font-semibold text-gray-800 mb-3">Transaction History</h2>
          {loadingTx ? (
            <div className="flex justify-center py-8"><LoadingSpinner /></div>
          ) : (
            <>
              <TransactionTable
                transactions={txns}
                onRefresh={() => { fetchTransactions(page); refreshAccount(); }}
              />
              {totalPages > 1 && (
                <div className="flex items-center justify-between mt-4 text-sm text-gray-600">
                  <button
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                    disabled={page === 1}
                    className="px-3 py-1 rounded border disabled:opacity-40 hover:bg-gray-100"
                  >
                    ← Previous
                  </button>
                  <span>Page {page} of {totalPages} ({txTotal} total)</span>
                  <button
                    onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                    disabled={page === totalPages}
                    className="px-3 py-1 rounded border disabled:opacity-40 hover:bg-gray-100"
                  >
                    Next →
                  </button>
                </div>
              )}
            </>
          )}
        </section>

        {/* Scheduled Payments */}
        <section>
          <h2 className="text-lg font-semibold text-gray-800 mb-3">Scheduled Payments</h2>
          {loadingSched ? (
            <div className="flex justify-center py-8"><LoadingSpinner /></div>
          ) : (
            <ScheduleTable
              schedules={schedules}
              onRefresh={() => {
                fetchSchedules();
                refreshAccount();
              }}
            />
          )}
        </section>
      </main>
    </div>
  );
}
