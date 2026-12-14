import { useEffect, useRef, useState } from 'react'
import { api, type RouletteBet, type RouletteBetType, type RouletteResult } from '../api'
import { useAuth } from '../auth/context'

const RED = new Set([1, 3, 5, 7, 9, 12, 14, 16, 18, 19, 21, 23, 25, 27, 30, 32, 34, 36])
const colorOf = (n: number) => (n === 0 ? 'green' : RED.has(n) ? 'red' : 'black')
const CHIPS = [5, 10, 50, 100]
const MAX_TOTAL = 1000
const NUMBER_ROWS = [0, 1, 2].map((r) => Array.from({ length: 12 }, (_, c) => c * 3 + 3 - r))
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

interface CellProps {
  label: string
  amount?: number
  className?: string
  disabled: boolean
  onAdd: () => void
  onRemove: () => void
}

function Cell({ label, amount, className = '', disabled, onAdd, onRemove }: CellProps) {
  return (
    <button
      type="button"
      className={`rt-cell ${className}`}
      disabled={disabled}
      onClick={onAdd}
      onContextMenu={(e) => { e.preventDefault(); onRemove() }}
    >
      {label}
      {amount ? <span className="chip">{amount}</span> : null}
    </button>
  )
}

export default function Roulette() {
  const { user, setPoints } = useAuth()
  const [bets, setBets] = useState<Record<string, number>>({})
  const [chip, setChip] = useState(10)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [shown, setShown] = useState<number | null>(null)
  const [result, setResult] = useState<{ res: RouletteResult; stake: number } | null>(null)
  const [history, setHistory] = useState<number[]>([])
  const mounted = useRef(true)

  useEffect(() => {
    mounted.current = true
    return () => { mounted.current = false }
  }, [])

  const total = Object.values(bets).reduce((a, b) => a + b, 0)
  const canSpin = !busy && total > 0 && total <= MAX_TOTAL && total <= (user?.points ?? 0)

  const add = (k: string) => setBets((b) => ({ ...b, [k]: (b[k] ?? 0) + chip }))
  const remove = (k: string) => setBets((b) => { const next = { ...b }; delete next[k]; return next })

  const spin = async () => {
    const list: RouletteBet[] = Object.entries(bets).map(([k, amount]) => {
      const [type, value] = k.split(':')
      return { type: type as RouletteBetType, value: Number(value), amount }
    })
    const stake = total
    setBusy(true); setError(''); setResult(null)
    try {
      const res = await api.roulette(list)
      const end = Date.now() + 2000
      while (Date.now() < end) {
        if (!mounted.current) return
        setShown(Math.floor(Math.random() * 37))
        await sleep(70)
      }
      if (!mounted.current) return
      setShown(res.number)
      setResult({ res, stake })
      setHistory((h) => [res.number, ...h].slice(0, 12))
      setPoints(res.new_balance)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error')
    } finally {
      if (mounted.current) setBusy(false)
    }
  }

  const cell = (k: string, label: string, className = '') => (
    <Cell key={k} label={label} amount={bets[k]} className={className} disabled={busy}
      onAdd={() => add(k)} onRemove={() => remove(k)} />
  )

  return (
    <>
      <h1>Roulette</h1>

      <div className={`rt-display ${shown === null ? '' : colorOf(shown)}`}>{shown ?? '?'}</div>
      {result && (
        <p className="plinko-result">
          {result.res.payout} pts ({result.res.payout - result.stake >= 0 ? '+' : ''}
          {result.res.payout - result.stake})
        </p>
      )}
      <div className="rt-history">
        {history.map((n, i) => <span key={i} className={`rt-badge ${colorOf(n)}`}>{n}</span>)}
      </div>

      <div className="rt-table">
        {cell('straight:0', '0', 'green')}
        <div className="rt-numbers">
          {NUMBER_ROWS.flat().map((n) => cell(`straight:${n}`, String(n), colorOf(n)))}
        </div>
        <div className="rt-row">{[1, 2, 3].map((d) => cell(`dozen:${d}`, `Dozen ${d} (x3)`))}</div>
        <div className="rt-row">{[1, 2, 3].map((c) => cell(`column:${c}`, `Column ${c} (x3)`))}</div>
        <div className="rt-row">
          {cell('low:0', '1–18')}
          {cell('even:0', 'Even')}
          {cell('red:0', 'Red', 'red')}
          {cell('black:0', 'Black', 'black')}
          {cell('odd:0', 'Odd')}
          {cell('high:0', '19–36')}
        </div>
      </div>

      <div className="plinko-controls">
        <div>
          Chip:{' '}
          {CHIPS.map((c) => (
            <button key={c} type="button" className={c === chip ? 'active' : ''} onClick={() => setChip(c)}>{c}</button>
          ))}
        </div>
        <span>Total bet: <b>{total}</b> / {MAX_TOTAL}</span>
        <button onClick={spin} disabled={!canSpin}>{busy ? '…' : 'Spin'}</button>
        <button onClick={() => setBets({})} disabled={busy || total === 0}>Clear</button>
      </div>
      <small>Click to add a chip, right-click to remove a bet.</small>
      {error && <p className="error">{error}</p>}
    </>
  )
}