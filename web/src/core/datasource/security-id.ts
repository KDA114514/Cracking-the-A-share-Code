import type { AExchange } from '../types'

export function marketOf(code: string): AExchange {
  if (/^[489]/.test(code)) return 'bj'
  return code.startsWith('6') ? 'sh' : 'sz'
}

export function secidOf(code: string): string {
  return (code.startsWith('6') ? '1.' : '0.') + code
}

export function secucodeOf(code: string): string {
  return code + '.' + marketOf(code).toUpperCase()
}

export const validCode = (code: string): boolean => /^\p{Nd}{6}$/u.test(code)
export const hkCode = (code: string): string => {
  const digits = Array.from(code).length
  return '0'.repeat(Math.max(0, 5 - digits)) + code
}
