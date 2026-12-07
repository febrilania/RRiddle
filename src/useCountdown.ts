import { useEffect, useState } from "react";

// Smoothly counts down from a server-provided "ms remaining" value between polls.
export function useCountdown(remainingMs: number, key: unknown) {
  const [now, setNow] = useState(() => Date.now());
  const [base, setBase] = useState(() => ({ at: Date.now(), ms: remainingMs }));
  useEffect(() => {
    setBase({ at: Date.now(), ms: remainingMs });
  }, [remainingMs, key]);
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 100);
    return () => clearInterval(t);
  }, []);
  return Math.max(0, base.ms - (now - base.at));
}
