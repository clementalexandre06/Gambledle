// src/App.tsx
import { Link, Navigate, Outlet, Route, Routes } from 'react-router-dom'
import { useAuth } from './auth/context'
import { api } from './api'
import './App.css'

import Login from './pages/Login'
import Home from './pages/Home'
import Packs from './pages/Packs'
import Collection from './pages/Collection'
import Plinko from './pages/Plinko'
import Roulette from './pages/Roulette'
import PushYourLuck from './pages/PushYourLuck'

function Layout() {
  const { user, loading, logout, refresh } = useAuth()
  const claim = async () => { try { await api.daily() } catch { /* déjà pris */ } await refresh() }
  if (loading) return <p>Loading...</p>
  if (!user) return <Navigate to="/login" replace />
  return (
    <>
      <header className="nav">
        <Link to="/" className="logo">Gambledle</Link>
        <nav>
          <Link to="/">Games</Link>
          <Link to="/packs">Packs</Link>
        </nav>
        <nav>
          <Link to="/">Games</Link>
          <Link to="/packs">Packs</Link>
          <Link to="/collection">Collection</Link>
        </nav>
        {user.can_claim_daily && <button onClick={claim}>Bonus +100</button>}
        <span className="points">Money {user.points}</span>
        <span className="points">Points {user.points}</span>
        <button onClick={logout}>Disconnect ({user.username})</button>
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
        <Route path="/collection" element={<Collection />} />
        <Route path="/roulette" element={<Roulette />} />
        <Route path="/pyl" element={<PushYourLuck />} />
      </Route>
    </Routes>
  )
}