import React, { createContext, useContext, useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import * as authApi from '../api/auth.js';
import { getMyAccount } from '../api/accounts.js';
import { AUTH_EXPIRED_EVENT } from '../api/client.js';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [account, setAccount] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  const handleAuthExpired = useCallback(() => {
    setAccount(null);
    setIsAuthenticated(false);
    navigate('/login', { replace: true });
  }, [navigate]);

  useEffect(() => {
    window.addEventListener(AUTH_EXPIRED_EVENT, handleAuthExpired);
    return () => window.removeEventListener(AUTH_EXPIRED_EVENT, handleAuthExpired);
  }, [handleAuthExpired]);

  // On mount: check if session is valid by fetching account.
  useEffect(() => {
    getMyAccount()
      .then((data) => {
        setAccount(data);
        setIsAuthenticated(true);
      })
      .catch(() => {
        setIsAuthenticated(false);
      })
      .finally(() => setLoading(false));
  }, []);

  const login = useCallback(async (email, password) => {
    await authApi.login({ email, password });
    const data = await getMyAccount();
    setAccount(data);
    setIsAuthenticated(true);
  }, []);

  const logout = useCallback(async () => {
    try {
      await authApi.logout();
    } catch (_) {
      // Ignore logout errors; proceed anyway.
    }
    setAccount(null);
    setIsAuthenticated(false);
    navigate('/login', { replace: true });
  }, [navigate]);

  const refreshAccount = useCallback(async () => {
    try {
      const data = await getMyAccount();
      setAccount(data);
    } catch (_) {
      // Ignore
    }
  }, []);

  return (
    <AuthContext.Provider value={{ account, isAuthenticated, loading, login, logout, refreshAccount }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
