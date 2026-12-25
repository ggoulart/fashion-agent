import { createBrowserRouter } from 'react-router'
import { ClosetLayout } from './pages/ClosetLayout.tsx'
import { ClosetPage } from './pages/ClosetPage.tsx'
import { LookPage } from './pages/LookPage.tsx'
import { NotFoundPage } from './pages/NotFoundPage.tsx'
import { EditPiecePage } from './pages/PieceFormPage/EditPiecePage.tsx'
import { NewPiecePage } from './pages/PieceFormPage/NewPiecePage.tsx'
import { PiecePage } from './pages/PiecePage.tsx'
import { ProblemPage } from './pages/ProblemPage.tsx'
import { SiteLayout } from './pages/SiteLayout.tsx'
import { StartPage } from './pages/StartPage.tsx'

export const router = createBrowserRouter([{
  element: <SiteLayout />,
  errorElement: <ProblemPage message="Algo deu errado nesta página." />,
  children: [
    { path: '/', element: <StartPage /> },
    { path: '/:closet', element: <ClosetLayout />, children: [
      { index: true, element: <ClosetPage /> },
      { path: 'pieces/new', element: <NewPiecePage /> },
      { path: 'pieces/:id', element: <PiecePage /> },
      { path: 'pieces/:id/edit', element: <EditPiecePage /> },
      { path: 'looks/:id', element: <LookPage /> },
    ] },
    { path: '*', element: <NotFoundPage /> },
  ],
}])
