import React from 'react'

interface Props {
  children: React.ReactNode
}

interface State {
  hasError: boolean
  error: Error | null
}

export class GlobalErrorBoundary extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props)
    this.state = { hasError: false, error: null }
  }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error }
  }

  componentDidCatch(error: Error, info: React.ErrorInfo) {
    console.error('GlobalErrorBoundary caught:', error, info)
  }

  render() {
    if (this.state.hasError) {
      return (
        <div style={{
          minHeight: '100vh',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          background: 'var(--canvas)',
          color: 'var(--body)',
          fontFamily: 'var(--font-ui)',
          gap: 16,
          padding: 32,
          textAlign: 'center',
        }}>
          <div style={{ textAlign: 'center', maxWidth: 480 }}>
            <h1 style={{ color: 'var(--heading)', fontSize: 24, margin: 0 }}>Something went wrong</h1>
            <p style={{ color: 'var(--muted)', maxWidth: 480, margin: 0 }}>
              {this.state.error?.message || 'An unexpected error occurred.'}
            </p>
            <button
              className="fl-btn fl-btn--primary"
              onClick={() => {
                this.setState({ hasError: false, error: null })
                window.location.reload()
              }}
            >
              Refresh Page
            </button>
          </div>
        </div>
      )
    }

    return this.props.children
  }
}
