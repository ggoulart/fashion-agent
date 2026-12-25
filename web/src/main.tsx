import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router/dom'
import { router } from './routes.tsx'
import './components/menu.css'
import './themes/light-dark/style.css'
import './themes/rose/style.css'
import './pages/PieceFormPage/form.css'

createRoot(document.getElementById('root')!).render(<RouterProvider router={router} />)
