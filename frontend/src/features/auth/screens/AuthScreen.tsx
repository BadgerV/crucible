import React, { useState } from 'react'
import { Button } from '@/components/ui/primitives'
import { useLogin, useSignup } from '../queries'

type AuthMode = 'login' | 'signup'

export function AuthScreen() {
  const [mode, setMode] = useState<AuthMode>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [name, setName] = useState('')

  const login = useLogin()
  const signup = useSignup()

  const isLoading = login.isPending || signup.isPending
  const error = login.error || signup.error

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (mode === 'login') {
      login.mutate({ email, password })
    } else {
      signup.mutate({ email, password, confirmPassword, name })
    }
  }

  const switchMode = () => {
    setMode(mode === 'login' ? 'signup' : 'login')
    login.reset()
    signup.reset()
  }

  return (
    <>
      <style>{`
        .auth-screen {
          display: flex;
          align-items: center;
          justify-content: center;
          min-height: 100dvh;
          padding: 2rem;
          background: var(--base);
        }

        .auth-card {
          width: 100%;
          max-width: 400px;
          background: var(--elevated);
          border: 1px solid var(--border);
          border-radius: var(--r-card);
          padding: 2.5rem;
        }

        .auth-header {
          text-align: center;
          margin-bottom: 2rem;
        }

        .auth-title {
          font-family: var(--font-display);
          font-size: 1.75rem;
          font-weight: 700;
          color: var(--heading);
          margin: 0 0 0.5rem;
        }

        .auth-subtitle {
          font-family: var(--font-read);
          font-size: 14px;
          color: var(--muted);
          margin: 0;
        }

        .auth-form {
          display: flex;
          flex-direction: column;
          gap: 1rem;
        }

        .auth-submit {
          width: 100%;
          margin-top: 0.5rem;
        }

        .auth-footer {
          text-align: center;
          margin-top: 1.5rem;
        }

        .auth-switch {
          background: none;
          border: none;
          color: var(--ember-500);
          font-family: var(--font-ui);
          font-size: 13px;
          cursor: pointer;
          padding: 0;
        }

        .auth-switch:hover {
          text-decoration: underline;
        }

        .auth-switch:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      `}</style>
      <div className="auth-screen">
        <div className="auth-card">
          <div className="auth-header">
            <h1 className="auth-title">
              {mode === 'login' ? 'Welcome back' : 'Create account'}
            </h1>
            <p className="auth-subtitle">
              {mode === 'login'
                ? 'Sign in to continue to Crucible'
                : 'Begin your journey in Crucible'}
            </p>
          </div>

          <form onSubmit={handleSubmit} className="auth-form">
            {mode === 'signup' && (
              <div className="fl-field">
                <label htmlFor="name">Name</label>
                <input
                  id="name"
                  className="fl-input"
                  type="text"
                  placeholder="Your name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  autoComplete="name"
                  disabled={isLoading}
                />
              </div>
            )}

            <div className="fl-field">
              <label htmlFor="email">Email</label>
              <input
                id="email"
                className="fl-input"
                type="email"
                placeholder="you@example.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="email"
                disabled={isLoading}
              />
            </div>

            <div className="fl-field">
              <label htmlFor="password">Password</label>
              <input
                id="password"
                className="fl-input"
                type="password"
                placeholder={mode === 'signup' ? 'At least 8 characters' : 'Your password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                disabled={isLoading}
              />
            </div>

            {mode === 'signup' && (
              <div className="fl-field">
                <label htmlFor="confirmPassword">Confirm password</label>
                <input
                  id="confirmPassword"
                  className="fl-input"
                  type="password"
                  placeholder="Repeat your password"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  autoComplete="new-password"
                  disabled={isLoading}
                />
              </div>
            )}

            {error && (
              <div className="fl-err">
                {error instanceof Error ? error.message : 'Something went wrong'}
              </div>
            )}

            <Button
              type="submit"
              variant="primary"
              size="lg"
              loading={isLoading}
              disabled={isLoading}
              className="auth-submit"
            >
              {mode === 'login' ? 'Sign in' : 'Create account'}
            </Button>
          </form>

          <div className="auth-footer">
            <button type="button" className="auth-switch" onClick={switchMode} disabled={isLoading}>
              {mode === 'login'
                ? "Don't have an account? Sign up"
                : 'Already have an account? Sign in'}
            </button>
          </div>
        </div>
      </div>
    </>
  )
}
