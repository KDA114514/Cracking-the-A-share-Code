function normalized(value: unknown): string {
  return value == null ? '' : String(value).replace(/\r\n?/g, '\n');
}

export function htmlText(value: unknown): string {
  return normalized(value).replace(/\0/g, '');
}

export function htmlAttribute(value: unknown): string {
  return normalized(value).replace(/\0/g, '\uFFFD');
}
