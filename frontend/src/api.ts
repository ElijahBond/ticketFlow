import { useEffect, useState } from 'react';

export type Role = 'buyer' | 'artist';

export interface Member {
  id: number;
  role: Role;
}

export interface TicketEvent {
  id: number;
  creator_id: number;
  name: string;
  starts_at: string;
  seat_price_cop: number;
}

export interface Seat {
  id: number;
  event_id: number;
  number: number;
  status: 'available' | 'reserved' | 'sold';
}

export interface Reservation {
  id: number;
  expires_at: string;
}

export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
    this.name = 'ApiError';
  }
}

export async function api<T>(
  path: string,
  { json, ...init }: RequestInit & { json?: unknown } = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  if (json !== undefined) headers.set('Content-Type', 'application/json');
  const timeout = AbortSignal.timeout(10_000);
  const signal = init.signal ? AbortSignal.any([init.signal, timeout]) : timeout;
  let response: Response;
  let body: string;
  try {
    response = await fetch('/api' + path, {
      ...init,
      headers,
      signal,
      credentials: 'same-origin',
      cache: 'no-store',
      body: json === undefined ? init.body : JSON.stringify(json),
    });
    body = await response.text();
  } catch {
    throw new ApiError(0, 'network error');
  }
  if (!response.ok) throw new ApiError(response.status, body.trim());
  if (!body) return undefined as T;
  try {
    return JSON.parse(body) as T;
  } catch {
    throw new ApiError(502, 'invalid response');
  }
}

export function errorText(error: unknown, fallback: string): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Сессия истекла. Войди в аккаунт ещё раз.';
    if (error.status === 403) return 'У этого аккаунта нет доступа к действию.';
    if (error.status === 0 || error.status >= 500) {
      return 'Сервис временно недоступен. Попробуй ещё раз.';
    }
  }
  return fallback;
}

export function useQuery<T>(path: string) {
  const [data, setData] = useState<T>();
  const [error, setError] = useState<ApiError>();
  const [loading, setLoading] = useState(true);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(undefined);
    api<T>(path, { signal: controller.signal })
      .then((result) => {
        if (!controller.signal.aborted) setData(result);
      })
      .catch((failure: ApiError) => {
        if (!controller.signal.aborted) setError(failure);
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [path, revision]);

  return { data, error, loading, reload: () => setRevision((n) => n + 1) };
}
