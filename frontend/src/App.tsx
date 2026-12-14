// src/App.tsx
import { Link, Navigate, Outlet, Route, Routes } from 'react-router-dom'
import { useAuth } from './auth/context'
import Login from './pages/Login'
import Home from './pages/Home'
import Packs from './pages/packs'
import './App.css'
import Plinko from './pages/Plinko'

function Layout() {
  const { user, loading, logout } = useAuth()
  if (loading) return <p>Chargement…</p>
  if (!user) return <Navigate to="/login" replace />
  return (
    <>
      <header className="nav">
        <Link to="/" className="logo">Gambledle</Link>
        <nav>
          <Link to="/">Jeux</Link>
          <Link to="/packs">Packs</Link>
        </nav>
        <span className="points">Points {user.points}</span>
        <button onClick={logout}>Déconnexion ({user.username})</button>
      </header>
      <main><Outlet /></main>
    </>
  )
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route element={<Layout />}>
        <Route path="/" element={<Home />} />
        <Route path="/packs" element={<Packs />} />
        <Route path="/plinko" element={<Plinko />} />
      </Route>
    </Routes>
  )
}