export function navigate(path: string): void {
  window.location.hash = `#${path}`
}

export function getCurrentRoute(): string {
  const hash = window.location.hash
  return hash ? hash.slice(1) : '/'
}
