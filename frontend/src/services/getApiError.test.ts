import { describe, expect, it } from 'vitest'
import type { AxiosError } from 'axios'
import { getApiError } from './api'

describe('getApiError', () => {
  it('prefers API error envelope message', () => {
    const err = {
      response: {
        status: 400,
        data: { error: { code: 'VALIDATION_ERROR', message: 'Title is required' } },
      },
    } as AxiosError
    expect(getApiError(err)).toBe('Title is required')
  })

  it('maps ERR_NETWORK', () => {
    const err = { code: 'ERR_NETWORK', response: undefined } as AxiosError
    expect(getApiError(err)).toMatch(/Cannot reach API/)
  })

  it('401 without body', () => {
    const err = { response: { status: 401 }, message: 'Request failed' } as AxiosError
    expect(getApiError(err)).toBe('invalid email or password')
  })

  it('falls back to Error message', () => {
    expect(getApiError(new Error('oops'))).toBe('oops')
  })
})
