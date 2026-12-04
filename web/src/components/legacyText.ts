function normalized(value: unknown): string {
  return value == null ? '' : String(value).replace(/\r\n?/g, '\n');
}

// React inserts DOM strings directly; the old HTML parser treated NUL differently in text and attributes.
export function htmlText(value: unknown): string {
  return normalized(value).replace(/\0/g, '');
}

export function htmlAttribute(value: unknown): string {
  return normalized(value).replace(/\0/g, '\uFFFD');
}
