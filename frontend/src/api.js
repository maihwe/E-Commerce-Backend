import { useEffect, useState } from 'react';

export function catalogParams(params, changes) {
  const next = new URLSearchParams(params);
  for (const [key, value] of Object.entries(changes)) {
    if (value) next.set(key, value);
    else next.delete(key);
  }
  return next;
}

export async function request(path, { method = 'GET', body, signal } = {}) {
  const response = await fetch(path, {
    method,
    signal,
    credentials: 'same-origin',
    headers: {
      Accept: 'application/json',
      ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  const text = await response.text();
  let payload;
  try {
    payload = text ? JSON.parse(text) : null;
  } catch {
    payload = undefined;
  }

  if (!response.ok) {
    const detail =
      payload?.error ??
      (response.status < 500 && !text.includes('<') ? text.trim() : '');
    const error = new Error(
      detail || 'The store could not complete this request. Please try again.',
    );
    error.status = response.status;
    throw error;
  }
  if (payload === undefined)
    throw new Error(
      'The store returned an unexpected response. Please try again.',
    );
  return payload;
}

export function useResource(path) {
  const [result, setResult] = useState(null);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    request(path, { signal: controller.signal }).then(
      (data) => {
        if (!controller.signal.aborted) setResult({ path, attempt, data });
      },
      (error) => {
        if (!controller.signal.aborted) setResult({ path, attempt, error });
      },
    );
    return () => controller.abort();
  }, [path, attempt]);

  const current =
    result?.path === path && result?.attempt === attempt ? result : null;
  return {
    data: current?.data,
    error: current?.error,
    pending: Boolean(path && !current),
    retry: () => setAttempt((count) => count + 1),
  };
}

export function money(amount, currency = 'NGN') {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(amount);
}
