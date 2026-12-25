"use client";

import { usePathname, useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";

import { ApiError, asApiError } from "@/src/lib/api/client";
import type { Location, Permission, Session } from "@/src/lib/api/types";

import { announceSession, internalRequest, onSessionNotice } from "./client";

const LOCATION_KEY = "antrein.staff.location";

type Value = {
  session: Session;
  /** Presentation only. The API authorizes every request again. */
  can: (permission: Permission) => boolean;
  locations: Location[];
  location: Location | null;
  selectLocation: (id: string) => void;
  reloadLocations: () => Promise<void>;
  logout: () => Promise<void>;
};

const SessionContext = createContext<Value | null>(null);

export function useSession() {
  const value = useContext(SessionContext);
  if (!value) throw new Error("useSession needs a SessionProvider");
  return value;
}

type State = { session: Session | null; locations: Location[]; error: ApiError | null; ended: boolean };

/**
 * Loads the server-validated session once for every internal page. Children
 * render only after it is known, so no control flashes before authorization.
 */
export function SessionProvider({ children, loading, failure }: Readonly<{ children: ReactNode; loading: ReactNode; failure: (error: ApiError, retry: () => void) => ReactNode }>) {
  const router = useRouter();
  const pathname = usePathname();
  const [state, setState] = useState<State>({ session: null, locations: [], error: null, ended: false });
  const [selected, setSelected] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const session = await internalRequest<Session>("/api/v1/auth/session");
      const locations = await internalRequest<Location[]>("/api/v1/staff/locations");
      setSelected((current) => current ?? localStorage.getItem(LOCATION_KEY));
      setState({ session, locations, error: null, ended: false });
    } catch (cause) {
      const error = asApiError(cause);
      setState((previous) => ({ ...previous, error, ended: error.status === 401 }));
    }
  }, []);

  useEffect(() => {
    const timer = setTimeout(() => void load(), 0);
    const stop = onSessionNotice((notice) => {
      if (notice === "ended") setState({ session: null, locations: [], error: null, ended: true });
      else void load();
    });
    return () => {
      clearTimeout(timer);
      stop();
    };
  }, [load]);

  useEffect(() => {
    if (state.ended) router.replace(`/staff/login?next=${encodeURIComponent(pathname)}`);
  }, [pathname, router, state.ended]);

  const { session, locations } = state;
  const value = useMemo<Value | null>(() => {
    if (!session) return null;
    return {
      session,
      can: (permission) => session.permissions.includes(permission),
      locations,
      location: locations.find((item) => item.id === selected) ?? locations[0] ?? null,
      selectLocation: (id) => {
        localStorage.setItem(LOCATION_KEY, id);
        setSelected(id);
      },
      reloadLocations: load,
      logout: async () => {
        await internalRequest("/api/v1/auth/logout", { method: "POST" });
        announceSession("ended");
      },
    };
  }, [load, locations, selected, session]);

  if (value) return <SessionContext value={value}>{children}</SessionContext>;
  if (state.error && !state.ended) return failure(state.error, () => void load());
  return loading;
}
