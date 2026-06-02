import { api } from '@/core/api/client'

export interface ProviderKey {
  id: string
  provider: string
  keyLabel: string
  model: string
  isActive: boolean
}

export interface SaveProviderKeyRequest {
  provider: string
  apiKey: string
  model: string
}

export const settingsApi = {
  listProviderKeys: () => api.get<ProviderKey[]>('/api/v1/settings/provider-keys'),

  saveProviderKey: (data: SaveProviderKeyRequest) =>
    api.post<{ status: string }>('/api/v1/settings/provider-keys', data),

  testProviderKey: (provider: string, apiKey: string, model: string) =>
    api.post<{ ok: boolean; error?: string; latency: number; model?: string }>(
      '/api/v1/settings/provider-keys/test',
      { provider, apiKey, model }
    ),
}
