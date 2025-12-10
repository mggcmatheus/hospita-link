import { Outlet, Link, useLocation } from 'react-router-dom'
import './Layout.css'

export default function Layout() {
  const location = useLocation()

  const isActive = (path: string) => {
    return location.pathname === path || location.pathname.startsWith(path + '/')
  }

  return (
    <div className="layout">
      <nav className="sidebar">
        <div className="sidebar-header">
          <h1>Hospita-Link</h1>
          <p className="subtitle">Hub Gerencial</p>
        </div>
        <ul className="nav-menu">
          <li>
            <Link to="/" className={isActive('/') ? 'active' : ''}>
              Dashboard
            </Link>
          </li>
          <li className="nav-section">
            <span className="nav-section-title">Módulo de Exames</span>
          </li>
          <li>
            <Link
              to="/exames/prescricoes"
              className={isActive('/exames/prescricoes') ? 'active' : ''}
            >
              Prescrições
            </Link>
          </li>
          <li>
            <Link
              to="/exames/exames"
              className={isActive('/exames/exames') ? 'active' : ''}
            >
              Exames Realizados
            </Link>
          </li>
          <li>
            <Link
              to="/exames/faturas"
              className={isActive('/exames/faturas') ? 'active' : ''}
            >
              Faturas
            </Link>
          </li>
          <li>
            <Link
              to="/exames/auditoria"
              className={isActive('/exames/auditoria') ? 'active' : ''}
            >
              Auditoria
            </Link>
          </li>
        </ul>
      </nav>
      <main className="main-content">
        <Outlet />
      </main>
    </div>
  )
}

