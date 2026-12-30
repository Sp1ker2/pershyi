/** localStorage may be switched off: then the game simply forgets. */
export function load(name: string): string {
  try {
    return localStorage.getItem(name) ?? ''
  } catch {
    return ''
  }
}
export function save(name: string, value: string): void {
  try {
    if (value) localStorage.setItem(name, value)
    else localStorage.removeItem(name)
  } catch {
    // private mode
  }
}

/** The room this screen runs. */
export function keep(code: string, key: string): void {
  const old = load('last')
  if (old && old !== code) save(`key-${old}`, '')
  save('last', code)
  save(`key-${code}`, key)
}
export function last() {
  const code = load('last')
  return { code, key: load(`key-${code}`) }
}
