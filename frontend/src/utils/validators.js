export function validateAmount(value) {
  const num = parseFloat(value);
  if (isNaN(num) || num <= 0) return 'Amount must be greater than zero.';
  // Max 2 decimal places
  if (!/^\d+(\.\d{1,2})?$/.test(String(value).trim())) return 'Amount can have at most 2 decimal places.';
  return null;
}

export function validateEmail(value) {
  if (!value || !value.trim()) return 'Email is required.';
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())) return 'Enter a valid email address.';
  return null;
}

export function validatePassword(value) {
  if (!value) return 'Password is required.';
  if (value.length < 8) return 'Password must be at least 8 characters.';
  return null;
}

export function validateRequired(value, fieldName) {
  if (!value || !String(value).trim()) return `${fieldName} is required.`;
  return null;
}
