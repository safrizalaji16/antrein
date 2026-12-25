const HOME = "/staff";

/** Accepts only same-site staff or admin pages, so a login link cannot redirect elsewhere. */
export function safeReturnPath(value: string | null | undefined) {
  if (!value || !/^\/(staff|admin)(\/[a-z-]+)*(\?[\w=&%.,:-]*)?$/.test(value)) return HOME;
  return value.startsWith("/staff/login") ? HOME : value;
}
