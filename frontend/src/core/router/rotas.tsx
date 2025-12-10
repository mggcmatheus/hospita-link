import { createBrowserRouter } from 'react-router-dom'
import Layout from '../layout/Layout'
import DashboardExames from '../../modules/exames/pages/DashboardExames'
import PrescricoesPage from '../../modules/exames/pages/PrescricoesPage'
import ExamesPage from '../../modules/exames/pages/ExamesPage'
import FaturasPage from '../../modules/exames/pages/FaturasPage'
import AuditoriaPage from '../../modules/exames/pages/AuditoriaPage'

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout />,
    children: [
      {
        index: true,
        element: <DashboardExames />,
      },
      {
        path: 'exames/prescricoes',
        element: <PrescricoesPage />,
      },
      {
        path: 'exames/exames',
        element: <ExamesPage />,
      },
      {
        path: 'exames/faturas',
        element: <FaturasPage />,
      },
      {
        path: 'exames/auditoria',
        element: <AuditoriaPage />,
      },
    ],
  },
])

