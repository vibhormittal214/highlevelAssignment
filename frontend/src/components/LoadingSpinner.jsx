import React from 'react';

export default function LoadingSpinner({ size = 'md' }) {
  const sizeClass = size === 'sm' ? 'h-5 w-5' : 'h-10 w-10';
  return (
    <div className={`animate-spin rounded-full border-4 border-blue-200 border-t-blue-600 ${sizeClass}`} />
  );
}
