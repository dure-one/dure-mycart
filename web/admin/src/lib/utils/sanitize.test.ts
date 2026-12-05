import { describe, it, expect } from 'vitest'
import { sanitizeHTML } from './sanitize'

describe('sanitizeHTML', () => {
  it('passes safe HTML through', () => {
    expect(sanitizeHTML('<p>Hello <strong>world</strong></p>')).toContain('<strong>world</strong>')
  })

  it('strips script tags (XSS)', () => {
    expect(sanitizeHTML('<script>alert(1)</script>text')).not.toContain('<script>')
  })

  it('strips onerror attribute (mXSS vector)', () => {
    expect(sanitizeHTML('<img src=x onerror=alert(1)>')).not.toContain('onerror')
  })

  it('strips javascript: href', () => {
    expect(sanitizeHTML('<a href="javascript:alert(1)">click</a>')).not.toContain('javascript:')
  })

  it('allows target and rel attributes', () => {
    const out = sanitizeHTML('<a href="https://example.com" target="_blank" rel="noopener">x</a>')
    expect(out).toContain('target="_blank"')
    expect(out).toContain('rel="noopener"')
  })

  it('returns empty string for null', () => {
    expect(sanitizeHTML(null)).toBe('')
  })

  it('returns empty string for undefined', () => {
    expect(sanitizeHTML(undefined)).toBe('')
  })
})
