import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { keys } from '@/core/api/queryKeys'
import { Button, Badge } from '@/components/ui'
import { settingsApi, type ProviderKey, type SaveProviderKeyRequest } from '../api'
import { useUIStore } from '@/core/stores/uiStore'

const PROVIDERS = [
  { id: 'deepseek', name: 'DeepSeek', models: ['deepseek-chat', 'deepseek-reasoner'] },
  { id: 'openai', name: 'OpenAI', models: ['gpt-4o', 'gpt-4o-mini', 'o3-mini'] },
  { id: 'anthropic', name: 'Anthropic', models: ['claude-sonnet-4-20250514', 'claude-haiku-3-5', 'claude-opus-4'] },
  { id: 'groq', name: 'Groq', models: ['mixtral-8x7b-32768', 'llama3-70b-8192', 'deepseek-r1-distill-llama-70b'] },
]

function useProviderKeysQuery() {
  return useQuery({
    queryKey: keys.settings.keys(),
    queryFn: settingsApi.listProviderKeys,
  })
}

function useSaveProviderKeyMutation() {
  const qc = useQueryClient()
  const addToast = useUIStore((s) => s.addToast)

  return useMutation({
    mutationFn: (data: SaveProviderKeyRequest) => settingsApi.saveProviderKey(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.settings.keys() })
      addToast('Provider key saved', 'success')
    },
    onError: (err: Error) => {
      addToast(err.message || 'Failed to save key', 'error')
    },
  })
}

function useTestProviderKeyMutation() {
  return useMutation({
    mutationFn: ({ provider, apiKey, model }: { provider: string; apiKey: string; model: string }) =>
      settingsApi.testProviderKey(provider, apiKey, model),
  })
}

export function SettingsScreen() {
  const { data: keys, isLoading } = useProviderKeysQuery()
  const saveMutation = useSaveProviderKeyMutation()
  const testMutation = useTestProviderKeyMutation()
  const [editing, setEditing] = useState<string | null>(null)
  const [editForm, setEditForm] = useState({ apiKey: '', model: '' })
  const [testResult, setTestResult] = useState<{ ok: boolean; latency?: number; error?: string } | null>(null)

  const keyMap = new Map<string, ProviderKey>()
  if (keys) {
    for (const k of keys) {
      keyMap.set(k.provider, k)
    }
  }

  const handleEdit = (providerId: string) => {
    const existing = keyMap.get(providerId)
    setEditForm({
      apiKey: '',
      model: existing?.model || PROVIDERS.find((p) => p.id === providerId)?.models[0] || '',
    })
    setEditing(providerId)
    setTestResult(null)
  }

  const handleSave = (providerId: string) => {
    if (!editForm.apiKey || !editForm.model) return
    saveMutation.mutate({ provider: providerId, apiKey: editForm.apiKey, model: editForm.model })
    setEditing(null)
    setTestResult(null)
  }

  const handleCancel = () => {
    setEditing(null)
    setEditForm({ apiKey: '', model: '' })
    setTestResult(null)
  }

  return (
    <div className="fl-content">
      <h1 className="t-h1" style={{ marginBottom: '1.5rem' }}>Settings</h1>

      <h2 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '1rem', color: 'var(--muted)' }}>
        AI Provider Keys
      </h2>

      {isLoading && (
        <div className="fl-empty">
          <p>Loading…</p>
        </div>
      )}

      <div className="row gap-12" style={{ flexDirection: 'column' }}>
        {PROVIDERS.map((provider) => {
          const configured = keyMap.has(provider.id)
          const isEditing = editing === provider.id

          return (
            <div key={provider.id} className="fl-card fl-provider" style={{ padding: '1.25rem' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  {/* Status dot */}
                  <div style={{
                    width: 10,
                    height: 10,
                    borderRadius: '50%',
                    background: configured ? 'var(--success, #22c55e)' : 'var(--muted, #6b7280)',
                    flexShrink: 0,
                  }} />
                  <div>
                    <div style={{ fontWeight: 600, fontSize: '0.9375rem' }}>{provider.name}</div>
                    {configured && (
                      <div style={{ fontSize: '0.75rem', color: 'var(--muted)' }}>
                        {keyMap.get(provider.id)?.model}
                      </div>
                    )}
                  </div>
                </div>

                {!isEditing && (
                  <button
                    className={`fl-btn ${configured ? 'fl-btn--ghost' : 'fl-btn--primary'}`}
                    onClick={() => handleEdit(provider.id)}
                  >
                    {configured ? 'Edit' : 'Configure'}
                  </button>
                )}
              </div>

              {/* Inline edit form */}
              {isEditing && (
                <div style={{ marginTop: '1rem', paddingTop: '1rem', borderTop: '1px solid var(--border)' }}>
                  <div style={{ marginBottom: '0.75rem' }}>
                    <label style={{ display: 'block', fontSize: '0.75rem', color: 'var(--muted)', marginBottom: '0.25rem' }}>
                      API Key
                    </label>
                    <input
                      className="fl-input fl-input--mono"
                      type="password"
                      placeholder={configured ? 'Enter new key (leave blank to keep)' : 'sk-...'}
                      value={editForm.apiKey}
                      onChange={(e) => setEditForm({ ...editForm, apiKey: e.target.value })}
                      style={{ width: '100%' }}
                    />
                  </div>
                  <div style={{ marginBottom: '1rem' }}>
                    <label style={{ display: 'block', fontSize: '0.75rem', color: 'var(--muted)', marginBottom: '0.25rem' }}>
                      Model
                    </label>
                    <select
                      className="fl-input"
                      value={editForm.model}
                      onChange={(e) => setEditForm({ ...editForm, model: e.target.value })}
                      style={{ width: '100%' }}
                    >
                      {provider.models.map((m) => (
                        <option key={m} value={m}>{m}</option>
                      ))}
                    </select>
                  </div>
                  <div className="row gap-2" style={{ justifyContent: 'flex-end' }}>
                    <Button variant="ghost" size="sm" onClick={handleCancel}>
                      Cancel
                    </Button>
                    <Button
                      variant="ghost" size="sm"
                      loading={testMutation.isPending}
                      disabled={!editForm.apiKey.trim()}
                      onClick={() => {
                        testMutation.mutate(
                          { provider: provider.id, apiKey: editForm.apiKey, model: editForm.model },
                          {
                            onSuccess: (res) => setTestResult(res),
                            onError: () => setTestResult({ ok: false, error: 'Connection failed' }),
                          }
                        )
                      }}
                    >
                      Test Connection
                    </Button>
                    <Button
                      variant="primary" size="sm"
                      loading={saveMutation.isPending}
                      disabled={!editForm.apiKey.trim()}
                      onClick={() => handleSave(provider.id)}
                    >
                      Save Key
                    </Button>
                  </div>
                  {testResult && (
                    <div style={{ marginTop: 10 }}>
                      <Badge variant={testResult.ok ? 'pass' : 'fail'}>
                        {testResult.ok
                          ? `✓ Connected · ${testResult.latency}ms`
                          : `✗ Failed${testResult.error ? ` — ${testResult.error}` : ''}`}
                      </Badge>
                    </div>
                  )}
                </div>
              )}
            </div>
          )
        })}
      </div>
    </div>
  )
}
