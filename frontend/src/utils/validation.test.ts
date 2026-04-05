import { describe, expect, it } from 'vitest'
import { looksLikeEmail } from './validation'

describe('looksLikeEmail', () => {
  it('accepts normal addresses', () => {
    expect(looksLikeEmail('a@b.co')).toBe(true)
    expect(looksLikeEmail('  admin@admin.com  ')).toBe(true)
  })

  it('rejects host without dot (admin@admin)', () => {
    expect(looksLikeEmail('admin@admin')).toBe(false)
  })

  it('rejects empty', () => {
    expect(looksLikeEmail('')).toBe(false)
    expect(looksLikeEmail('   ')).toBe(false)
  })
})
