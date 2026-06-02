import { create } from 'zustand'
import { type Theme, getStoredTheme, applyTheme } from '@/core/theme/theme'

export interface Toast {
  id: string
  message: string
  variant?: 'info' | 'success' | 'warning' | 'error'
}

interface UIState {
  theme: Theme
  sidebarCollapsed: boolean
  currentRoute: string
  toasts: Toast[]
  setTheme: (theme: Theme) => void
  toggleSidebar: () => void
  setRoute: (route: string) => void
  addToast: (message: string, type: 'success' | 'error' | 'info') => void
  removeToast: (id: string) => void
}

let toastCounter = 0

export const useUIStore = create<UIState>((set) => ({
  theme: getStoredTheme(),
  sidebarCollapsed: false,
  currentRoute: '/',
  toasts: [],
  setTheme: (theme) => {
    applyTheme(theme)
    set({ theme })
  },
  toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
  setRoute: (route) => set({ currentRoute: route }),
  addToast: (message, type) => {
    const id = `toast-${++toastCounter}`
    set((s) => ({ toasts: [...s.toasts, { id, message, variant: type }] }))
  },
  removeToast: (id) => set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) })),
}))

// Initialize theme on load
applyTheme(getStoredTheme())
