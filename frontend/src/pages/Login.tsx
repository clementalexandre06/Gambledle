// src/pages/Login.tsx
import { useState, type SubmitEvent } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { api } from '../api'
import { useAuth } from '../auth/context'

export default function Login() {
  const { user, refresh } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')

  if (user) return <Navigate to="/" replace />

  const submit = async (e: SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError('')
    try {
      if (mode === 'register') await api.register(username, password)
      await api.login(username, password)
      await refresh()
      navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erreur')
    }
  }

  return (
    <form className="card-form" onSubmit={submit}>
      <h1>Gambledle</h1>
      <input placeholder="Pseudo" value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" />
      <input type="password" placeholder="Mot de passe (8+ car.)" value={password}
        onChange={(e) => setPassword(e.target.value)}
        autoComplete={mode === 'login' ? 'current-password' : 'new-password'} />
      {error && <p className="error">{error}</p>}
      <button type="submit">{mode === 'login' ? 'Se connecter' : 'Créer un compte (+500 pts)'}</button>
      <button type="button" className="link" onClick={() => setMode(mode === 'login' ? 'register' : 'login')}>
        {mode === 'login' ? 'Pas de compte ? Inscris-toi' : 'Déjà un compte ? Connecte-toi'}
      </button>
    </form>
  )
}