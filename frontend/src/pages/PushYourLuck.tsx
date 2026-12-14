import { useEffect, useState } from 'react'
import { api, type PylState } from '../api'
import { useAuth } from '../auth/context'

type Outcome = { kind: 'crashed' | 'cashed_out'; bet: number; payout: number }

export default function PushYourLuck() {
  const { user, setPoints } = useAuth()
  const [s, setS] = useState<PylState | null>(null)
  const [bet, setBet] = useState(50)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [outcome, setOutcome] = useState<Outcome | null>(null)

  useEffect(() => {
    api.pylState().then(setS).catch((e) => setError(e.message))
  }, [])

  if (!s) return <p>{error || 'Loading…'}</p>

  const act = async (fn: () => Promise<PylState>) => {
    setBusy(true); setError('')
    try {
      const res = await fn()
      setS(res)
      if (res.new_balance !== undefined) setPoints(res.new_balance)
      if (res.status === 'crashed' || res.status === 'cashed_out') {
        setOutcome({ kind: res.status, bet: res.bet, payout: res.payout })
      } else {
        setOutcome(null)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error')
    } finally {
      setBusy(false)
    }
  }

  const crashed = outcome?.kind === 'crashed'
  const canStart = !busy && bet >= s.min_bet && bet <= s.max_bet && bet <= (user?.points ?? 0)

  return (
    <>
      <h1>Asteroid Belt</h1>
      <p>Each jump has an 80% chance to succeed. Cash out before you hit an asteroid!</p>

      <div className="pyl-track">
        {[0, ...s.multipliers].map((m, i) => {
          const here = i === s.step
          const hit = crashed && i === s.step + 1
          return (
            <div key={i} className={`pyl-node ${i <= s.step && (s.active || !crashed) ? 'passed' : ''} ${hit ? 'hit' : ''}`}>
              <span className="pyl-icon">{hit ? '💥' : here && (s.active || !crashed) ? '🚀' : i === 0 ? '🌍' : '☄️'}</span>
              <small>{i === 0 ? 'Start' : `${m}x`}</small>
            </div>
          )
        })}
      </div>

      {s.active ? (
        <>
          <p className="plinko-result">
            {s.step === 0 ? 'Ready to launch' : `${s.multiplier}x → ${s.payout} pts`}
          </p>
          <div className="plinko-controls">
            <button onClick={() => act(api.pylAdvance)} disabled={busy}>
              {busy ? '…' : `Jump${s.step < s.multipliers.length ? ` (→ ${s.multipliers[s.step]}x)` : ''}`}
            </button>
            <button onClick={() => act(api.pylCashout)} disabled={busy || s.step < 1}>
              Cash out ({s.payout} pts)
            </button>
          </div>
          <small>Bet: {s.bet} pts</small>
        </>
      ) : (
        <>
          {outcome && (
            <p className="plinko-result">
              {crashed
                ? `Crashed! You lost ${outcome.bet} pts`
                : `Cashed out ${outcome.payout} pts (${outcome.payout - outcome.bet >= 0 ? '+' : ''}${outcome.payout - outcome.bet})`}
            </p>
          )}
          <div className="plinko-controls">
            <label>
              Bet
              <input type="number" min={s.min_bet} max={s.max_bet} step={10} value={bet}
                onChange={(e) => setBet(Math.floor(Number(e.target.value)))} />
            </label>
            <button onClick={() => act(() => api.pylStart(bet))} disabled={!canStart}>
              Launch
            </button>
          </div>
        </>
      )}
      {error && <p className="error">{error}</p>}
    </>
  )
}