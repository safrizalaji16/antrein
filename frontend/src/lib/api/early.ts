import { preload } from "react-dom";

/**
 * Lets the browser ask for a page's data while the scripts are still loading.
 * The component then finds the answer waiting. Never use it for ticket links.
 */
export function requestEarly(path: string) {
  preload(path, { as: "fetch", crossOrigin: "anonymous" });
}

export function catalogPath(locationCode: string) {
  return `/api/v1/locations/${encodeURIComponent(locationCode)}/services`;
}
