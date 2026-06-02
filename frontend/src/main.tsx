import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from '@/app/App'

// Frozen CSS assets — order matters
import './styles/tokens.css'
import './styles/typography.css'
import './styles/layout.css'
import './styles/components.css'
import './styles/forms.css'
import './styles/terminal.css'
import './styles/callouts.css'
import './styles/utils.css'
import './core/theme/light.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
