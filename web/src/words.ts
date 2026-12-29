export const number = (n: number) => n.toLocaleString('uk-UA').replace('-', '−')

export function many(n: number, one: string, few: string, lots: string): string {
  const a = Math.abs(n) % 100
  const b = a % 10
  return a > 10 && a < 20 ? lots : b === 1 ? one : b > 1 && b < 5 ? few : lots
}

/** "UA" as the letters a system draws as a flag. */
export const flag = (code: string) => String.fromCodePoint(...[...code].map((c) => 0x1f1a5 + c.charCodeAt(0)))
