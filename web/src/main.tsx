import { createRoot } from 'react-dom/client'
import { createBrowserRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { ClosetPage, EditPage, LookPage, NewPage, PiecePage, Start } from './pages/pages.tsx'
import { NotFound, Problem } from './pages/Problems.tsx'
import { InCloset, Site } from './pages/Site.tsx'
import './themes/light-dark/style.css'
import './themes/rose/style.css'
import './pages/form/form.css'

const router = createBrowserRouter([{
  element: <Site />,
  errorElement: <Problem message="Algo deu errado nesta página." />,
  children: [
    { path: '/', element: <Start /> },
    { path: '/:closet', element: <InCloset />, children: [
      { index: true, element: <ClosetPage /> },
      { path: 'pieces/new', element: <NewPage /> },
      { path: 'pieces/:id', element: <PiecePage /> },
      { path: 'pieces/:id/edit', element: <EditPage /> },
      { path: 'looks/:id', element: <LookPage /> },
    ] },
    { path: '*', element: <NotFound /> },
  ],
}])

createRoot(document.getElementById('root')!).render(<RouterProvider router={router} />)
