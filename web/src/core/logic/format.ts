import type { MarketCapClass, PeLevel } from '../types'

export function fixed(value: number, digits: number, signed = false): string {
  const magnitude = Math.abs(value)
  let text = magnitude.toFixed(digits)
  // Exactly halfway cases are binary multiples of 1/2^(digits+1); Python rounds to even.
  const halfGrid = magnitude * 2 ** (digits + 1)
  if (Number.isSafeInteger(halfGrid) && halfGrid % 2 === 1 && Number(text.at(-1)) % 2 === 1) {
    text = text.slice(0, -1) + (Number(text.at(-1)) - 1)
  }
  const prefix = value < 0 || Object.is(value, -0) ? '-' : signed ? '+' : ''
  return prefix + text
}

export const rounded = (value: number, digits: number): number => Number(fixed(value, digits))

export function floatText(value: number | null): string {
  if (value === null) return '—'
  if (Object.is(value, -0)) return '-0.0'
  const mag = Math.abs(value)
  if (mag !== 0 && (mag < 1e-4 || mag >= 1e16)) {
    return value.toExponential().replace(/e([+-])(\d)$/, (_, sign: string, digit: string) => 'e' + sign + '0' + digit)
  }
  return Number.isInteger(value) ? value + '.0' : String(value)
}

export function fmtYi(value: number | null): string {
  return value === null ? '—' : fixed(value / 1e8, 1) + '亿'
}

export function classifyMv(value: number | null): MarketCapClass {
  if (value === null) return '未知市值'
  if (value >= 1000e8) return '大盘股'
  if (value >= 200e8) return '中盘股'
  if (value >= 50e8) return '中小盘'
  return '小盘股'
}

export function peLevel(pe: number | null): PeLevel {
  if (pe === null) return '未知'
  if (pe <= 0) return '亏损'
  if (pe <= 15) return '低'
  if (pe <= 30) return '中'
  if (pe <= 50) return '偏高'
  return '高'
}

export function localDate(now: Date): string {
  return String(now.getFullYear()).padStart(4, '0') + '-'
    + String(now.getMonth() + 1).padStart(2, '0') + '-'
    + String(now.getDate()).padStart(2, '0')
}
