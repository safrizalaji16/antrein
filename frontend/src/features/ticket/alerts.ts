"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import { asApiError, publicRequest, type ApiError } from "@/src/lib/api/client";
import { serverNow } from "@/src/lib/api/clock";
import type { Alert, Ticket } from "@/src/lib/api/types";

/** CHANNEL_POLICY_V1: an alert older than this is no longer worth interrupting for. */
const FRESH = 30_000;
const NEAR = "Giliran Anda semakin dekat. Buka tiket digital.";
const CHANGED = "Status antrean Anda berubah. Buka tiket digital.";

type Outcome = "DISPLAYED" | "SUPPRESSED" | "FAILED";
export type AlertSupport = "unsupported" | "denied" | "available";

function currentSupport(): AlertSupport {
  if (!("Notification" in window) || !window.isSecureContext) return "unsupported";
  return Notification.permission === "denied" ? "denied" : "available";
}

/**
 * Shows a generic system notification. The text never contains a number, a
 * name or the ticket link, because it can appear on a locked screen.
 */
async function show(alert: Alert): Promise<Outcome> {
  const options = { body: alert.kind.startsWith("NEAR_TURN") ? NEAR : CHANGED, tag: "antrein-ticket", icon: "/icon.svg", lang: "id" };
  try {
    const notification = new Notification("Antrein", options);
    notification.onclick = () => {
      window.focus();
      notification.close();
    };
    return "DISPLAYED";
  } catch {
    // Mobile browsers only allow notifications through a service worker.
  }
  try {
    const registration = await navigator.serviceWorker.getRegistration("/sw.js");
    if (!registration) return "FAILED";
    await registration.showNotification("Antrein", options);
    return "DISPLAYED";
  } catch {
    return "FAILED";
  }
}

/** Delivers each browser intent at most once and reports what happened. */
export function useTicketAlerts(publicId: string, ticket: Ticket | null) {
  const handled = useRef(new Set<string>());
  useEffect(() => {
    if (!ticket?.alerts.browserEnabled) return;
    for (const alert of ticket.alerts.recent) {
      const intent = alert.browserIntentId;
      if (!intent || handled.current.has(intent)) continue;
      handled.current.add(intent);
      const useful = document.visibilityState === "hidden" && Notification.permission === "granted" && serverNow() - Date.parse(alert.occurredAt) <= FRESH;
      void (useful ? show(alert) : Promise.resolve<Outcome>("SUPPRESSED"))
        .then((outcome) => publicRequest(`/api/v1/queues/${encodeURIComponent(publicId)}/notifications/${intent}/ack`, { method: "POST", body: { outcome } }))
        .catch(() => undefined); // An unacknowledged intent expires on the server and is counted there.
    }
  }, [publicId, ticket]);
}

/** The opt-in switch. The browser prompt only follows an explicit press. */
export function useAlertPreference(publicId: string, enabled: boolean, onChanged: () => void) {
  const [support, setSupport] = useState<AlertSupport | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    const timer = setTimeout(() => setSupport(currentSupport()), 0);
    return () => clearTimeout(timer);
  }, []);

  const change = useCallback(
    async (next: boolean) => {
      setPending(true);
      setError(null);
      try {
        if (next) {
          const permission = Notification.permission === "default" ? await Notification.requestPermission() : Notification.permission;
          setSupport(currentSupport());
          if (permission !== "granted") return;
          if ("serviceWorker" in navigator) await navigator.serviceWorker.register("/sw.js").catch(() => undefined);
        }
        await publicRequest(`/api/v1/queues/${encodeURIComponent(publicId)}/notification-preference`, { method: "PUT", body: { browserEnabled: next } });
        onChanged();
      } catch (cause) {
        setError(asApiError(cause));
      } finally {
        setPending(false);
      }
    },
    [onChanged, publicId],
  );
  return { support, enabled: enabled && support === "available", pending, error, change };
}
