const inrFormatter = new Intl.NumberFormat('en-IN', {
  style: 'currency',
  currency: 'INR',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const istFormatter = new Intl.DateTimeFormat('en-IN', {
  timeZone: 'Asia/Kolkata',
  day: '2-digit',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hour12: true,
});

export function formatINR(amount) {
  const num = typeof amount === 'string' ? parseFloat(amount) : amount;
  if (isNaN(num)) return '₹0.00';
  return inrFormatter.format(num);
}

export function formatIST(isoString) {
  if (!isoString) return '—';
  try {
    return istFormatter.format(new Date(isoString)) + ' IST';
  } catch {
    return isoString;
  }
}

export function truncateID(id) {
  if (!id) return '—';
  return id.substring(0, 8) + '…';
}
