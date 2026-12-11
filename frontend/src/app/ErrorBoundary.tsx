import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button } from '../ui'

interface Props {
  children: ReactNode
}
interface State {
  error: Error | null
}

/** Catches render errors so one broken screen does not blank the whole app. */
export default class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null }

  static getDerivedStateFromError(error: Error): State {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Render error', error, info.componentStack)
  }

  render() {
    if (!this.state.error) return this.props.children
    return (
      <main style={{ maxWidth: 420, margin: '15vh auto', padding: 24, textAlign: 'center' }}>
        <h1 style={{ fontSize: 22 }}>Something went wrong</h1>
        <p style={{ color: 'var(--muted)', margin: '8px 0 16px' }}>{this.state.error.message}</p>
        <div style={{ display: 'flex', gap: 8, justifyContent: 'center', flexWrap: 'wrap' }}>
          <Button onClick={() => window.location.reload()}>Reload</Button>
          <Button variant="secondary" onClick={() => window.location.assign('/')}>
            Go to your home
          </Button>
        </div>
      </main>
    )
  }
}
