import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './styles/tokens.css'
import './styles/tailwind.css'
import './styles/motion.css'
import './app/theme'
import App from './app/App'
import './features/rider/installPrompt'
import { registerServiceWorker } from './app/serviceWorker'

registerServiceWorker()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
