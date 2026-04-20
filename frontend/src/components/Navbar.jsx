import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext.jsx';

const navLinks = [
  { to: '/dashboard', label: 'Dashboard' },
  { to: '/deposit', label: 'Deposit' },
  { to: '/withdraw', label: 'Withdraw' },
  { to: '/transfer', label: 'Transfer' },
  { to: '/schedule', label: 'Schedule' },
];

export default function Navbar() {
  const { account, logout } = useAuth();
  const location = useLocation();

  return (
    <nav className="bg-blue-700 text-white shadow">
      <div className="max-w-6xl mx-auto px-4 py-3 flex items-center justify-between flex-wrap gap-3">
        <div className="flex items-center gap-6">
          <Link to="/dashboard" className="text-xl font-bold tracking-tight">🏦 NexVault</Link>
          <div className="hidden sm:flex gap-4">
            {navLinks.map((link) => (
              <Link
                key={link.to}
                to={link.to}
                className={`text-sm font-medium transition-colors hover:text-blue-200 ${
                  location.pathname === link.to ? 'text-white underline underline-offset-4' : 'text-blue-100'
                }`}
              >
                {link.label}
              </Link>
            ))}
          </div>
        </div>
        <div className="flex items-center gap-4">
          {account && (
            <span className="text-xs text-blue-200 font-mono">
              A/C: {account.account_number}
            </span>
          )}
          <button
            onClick={logout}
            className="text-sm bg-blue-600 hover:bg-blue-500 border border-blue-400 rounded px-3 py-1 transition-colors"
          >
            Logout
          </button>
        </div>
      </div>
      {/* Mobile nav */}
      <div className="sm:hidden border-t border-blue-600 px-4 py-2 flex gap-4 overflow-x-auto">
        {navLinks.map((link) => (
          <Link
            key={link.to}
            to={link.to}
            className={`text-sm whitespace-nowrap ${
              location.pathname === link.to ? 'text-white font-semibold' : 'text-blue-200'
            }`}
          >
            {link.label}
          </Link>
        ))}
      </div>
    </nav>
  );
}
