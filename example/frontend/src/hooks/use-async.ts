import { useEffect, useState } from "react";

interface AsyncState<T> {
  data: T | null;
  loading: boolean;
  error: Error | null;
}

// Runs `fetcher` on mount and whenever `deps` changes, tracking loading and
// error state so pages don't each hand-roll the same fetch/loading/error
// bookkeeping.
export function useAsync<T>(fetcher: () => Promise<T>, deps: unknown[] = []): AsyncState<T> {
  const [state, setState] = useState<AsyncState<T>>({ data: null, loading: true, error: null });

  /* oxlint-disable react-hooks/exhaustive-deps -- deps is caller-supplied, not a literal */
  useEffect(() => {
    let cancelled = false;
    // oxlint-disable-next-line react/set-state-in-effect -- a deps change must show loading again
    setState({ data: null, loading: true, error: null });

    fetcher()
      .then((data) => {
        if (!cancelled) setState({ data, loading: false, error: null });
      })
      .catch((error: Error) => {
        if (!cancelled) setState({ data: null, loading: false, error });
      });

    return () => {
      cancelled = true;
    };
  }, deps);
  /* oxlint-enable react-hooks/exhaustive-deps */

  return state;
}
