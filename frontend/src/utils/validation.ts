/** Email shape for auth forms: local@domain.tld */
export function looksLikeEmail(s: string): boolean {
  const t = s.trim()
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(t)
}
