import { useEffect, useState } from "react";

export const DEFAULT_SEARCH_DEBOUNCE_MS = 300;

/**
 * Delays propagation of a changing value until it has remained stable for
 * the configured interval. The initial value is available immediately, so
 * normal first-page loading is not delayed.
 */
export function useDebouncedValue<T>(value: T, delay = DEFAULT_SEARCH_DEBOUNCE_MS): T {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const timeout = window.setTimeout(() => setDebouncedValue(value), delay);
    return () => window.clearTimeout(timeout);
  }, [value, delay]);

  return debouncedValue;
}
