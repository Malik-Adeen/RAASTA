import { Component, type ReactNode } from 'react'

interface Props {
  /** Shown instead of the Google map if it throws (the SVG map). */
  fallback: ReactNode
  children: ReactNode
}

/**
 * Keeps a Google Maps failure inside the map. When the Demo Key quota runs out, Google's marker code
 * can throw while React unmounts markers; without this boundary that error took down the whole page.
 */
export default class MapBoundary extends Component<Props, { failed: boolean }> {
  state = { failed: false }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  componentDidCatch(error: unknown) {
    console.warn('Google map failed, showing the simple map instead', error)
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children
  }
}
