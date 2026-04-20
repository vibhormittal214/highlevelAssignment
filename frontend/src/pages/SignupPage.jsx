import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import * as authApi from '../api/auth.js';
import { getMyAccount } from '../api/accounts.js';
import { useAuth } from '../context/AuthContext.jsx';
import FormField from '../components/FormField.jsx';
import Toast from '../components/Toast.jsx';
import LoadingSpinner from '../components/LoadingSpinner.jsx';

const INITIAL = { full_name: '', email: '', password: '', pan: '', aadhaar: '', signature: '' };

export default function SignupPage() {
  const navigate = useNavigate();
  const { login } = useAuth();
  const [form, setForm] = useState(INITIAL);
  const [errors, setErrors] = useState({});
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState(null);

  function handleChange(e) {
    setForm((f) => ({ ...f, [e.target.name]: e.target.value }));
    setErrors((err) => ({ ...err, [e.target.name]: null }));
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setLoading(true);
    setToast(null);

    try {
      const result = await authApi.signup(form);
      // Signup created the session; fetch account and update auth state.
      const account = await getMyAccount().catch(() => null);
      if (account) {
        setToast({ type: 'success', message: `Account ${result.account_number} created successfully!` });
        setTimeout(() => navigate('/dashboard', { replace: true }), 800);
      } else {
        navigate('/login', { replace: true });
      }
    } catch (err) {
      if (err.code === 'ACCOUNT_RESTRICTED') {
        setToast({
          type: 'error',
          message: 'Your PAN is linked to a dormant or suspended account. Please visit a branch to reactivate it.',
        });
      } else if (err.code === 'EMAIL_TAKEN') {
        setErrors((e) => ({ ...e, email: 'This email is already registered.' }));
      } else if (err.code === 'PAN_TAKEN') {
        setErrors((e) => ({ ...e, pan: 'This PAN is already registered.' }));
      } else {
        setToast({ type: 'error', message: err.message || 'Signup failed. Please try again.' });
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      <div className="w-full max-w-md bg-white rounded-2xl shadow-md p-8">
        <div className="mb-6 text-center">
          <h1 className="text-2xl font-bold text-blue-700">🏦 NexVault</h1>
          <p className="text-gray-500 text-sm mt-1">Open your account</p>
        </div>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <FormField label="Full Name" name="full_name" value={form.full_name} onChange={handleChange} error={errors.full_name} required />
          <FormField label="Email" name="email" type="email" value={form.email} onChange={handleChange} error={errors.email} required />
          <FormField label="Password" name="password" type="password" value={form.password} onChange={handleChange} error={errors.password} required hint="At least 8 characters" />
          <FormField label="PAN Number" name="pan" value={form.pan} onChange={handleChange} error={errors.pan} required placeholder="e.g. ABCDE1234F" />
          <FormField label="Aadhaar Number" name="aadhaar" value={form.aadhaar} onChange={handleChange} error={errors.aadhaar} required placeholder="12-digit Aadhaar" />
          <FormField label="Signature (Full Name)" name="signature" value={form.signature} onChange={handleChange} error={errors.signature} required placeholder="Type your full name as signature" />

          <button
            type="submit"
            disabled={loading}
            className="mt-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-60 text-white font-semibold py-2.5 rounded-lg transition-colors flex items-center justify-center gap-2"
          >
            {loading ? <><LoadingSpinner size="sm" /> Creating account…</> : 'Create Account'}
          </button>
        </form>

        <p className="text-center text-sm text-gray-500 mt-4">
          Already have an account?{' '}
          <Link to="/login" className="text-blue-600 hover:underline font-medium">Login</Link>
        </p>
      </div>
    </div>
  );
}
