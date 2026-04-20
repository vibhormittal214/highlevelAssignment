import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { createSchedule } from '../api/schedules.js';
import Navbar from '../components/Navbar.jsx';
import FormField from '../components/FormField.jsx';
import Toast from '../components/Toast.jsx';
import LoadingSpinner from '../components/LoadingSpinner.jsx';
import { validateAmount, validateRequired } from '../utils/validators.js';

export default function SchedulePage() {
  const navigate = useNavigate();
  const [type, setType] = useState('one_time');
  const [form, setForm] = useState({ recipient: '', amount: '', scheduled_at: '', frequency: 'monthly' });
  const [errors, setErrors] = useState({});
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState(null);

  function handleChange(e) {
    setForm((f) => ({ ...f, [e.target.name]: e.target.value }));
    setErrors((err) => ({ ...err, [e.target.name]: null }));
  }

  async function handleSubmit(e) {
    e.preventDefault();
    const newErrors = {
      recipient: validateRequired(form.recipient, 'Recipient account number'),
      amount: validateAmount(form.amount),
    };
    if (type === 'one_time' && !form.scheduled_at) {
      newErrors.scheduled_at = 'Scheduled date & time is required.';
    }
    if (Object.values(newErrors).some(Boolean)) { setErrors(newErrors); return; }

    const payload = {
      recipient_account_number: form.recipient.trim(),
      amount: parseFloat(form.amount),
      type,
    };
    if (type === 'one_time') {
      payload.scheduled_at = new Date(form.scheduled_at).toISOString();
    } else {
      payload.frequency = form.frequency;
    }

    setLoading(true);
    setToast(null);
    try {
      const data = await createSchedule(payload);
      setToast({ type: 'success', message: `Schedule created — ID: ${data.schedule_id}` });
      setTimeout(() => navigate('/dashboard'), 1500);
    } catch (err) {
      setToast({ type: 'error', message: err.message || 'Failed to create schedule.' });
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
          <h2 className="text-xl font-bold text-gray-800 mb-6">Schedule Payment</h2>

          {/* Type toggle */}
          <div className="flex rounded-lg border border-gray-200 overflow-hidden mb-6">
            {['one_time', 'recurring'].map((t) => (
              <button
                key={t}
                type="button"
                onClick={() => setType(t)}
                className={`flex-1 py-2 text-sm font-medium transition-colors ${
                  type === t ? 'bg-blue-600 text-white' : 'bg-white text-gray-600 hover:bg-gray-50'
                }`}
              >
                {t === 'one_time' ? 'One-Time' : 'Recurring'}
              </button>
            ))}
          </div>

          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <FormField
              label="Recipient Account Number"
              name="recipient"
              value={form.recipient}
              onChange={handleChange}
              error={errors.recipient}
              required
              placeholder="12-digit account number"
            />
            <FormField
              label="Amount (₹)"
              name="amount"
              type="number"
              value={form.amount}
              onChange={handleChange}
              error={errors.amount}
              required
              placeholder="e.g. 5000"
            />

            {type === 'one_time' ? (
              <FormField
                label="Scheduled Date & Time"
                name="scheduled_at"
                type="datetime-local"
                value={form.scheduled_at}
                onChange={handleChange}
                error={errors.scheduled_at}
                required
              />
            ) : (
              <div className="flex flex-col gap-1">
                <label className="text-sm font-medium text-gray-700">Frequency <span className="text-red-500">*</span></label>
                <select
                  name="frequency"
                  value={form.frequency}
                  onChange={handleChange}
                  className="rounded-md border border-gray-300 px-3 py-2 text-sm shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  <option value="daily">Daily</option>
                  <option value="weekly">Weekly</option>
                  <option value="monthly">Monthly</option>
                </select>
              </div>
            )}

            <button
              type="submit"
              disabled={loading}
              className="bg-purple-600 hover:bg-purple-700 disabled:opacity-60 text-white font-semibold py-2.5 rounded-lg transition-colors flex items-center justify-center gap-2"
            >
              {loading ? <><LoadingSpinner size="sm" /> Scheduling…</> : 'Schedule Payment'}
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
