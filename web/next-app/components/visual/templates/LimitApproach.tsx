'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Select, Slider } from '../Controls'
import { XAxisTicks } from '../Axis'
import { limitSchema } from '../schemas'
import { continuousAt, limitExists, limitValue, oneSidedLimits, valueAtPoint, type LimitKind } from '../math/limit'
import { pathFromPoints, scaleLinear } from '../scale'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

const W = 340
const H = 250
const PAD = 28
const CAP = 8

const KIND_OPTIONS: Array<{ value: LimitKind; label: string }> = [
  { value: 'removable', label: 'Buraco' },
  { value: 'jump', label: 'Salto' },
  { value: 'vertical_asymptote', label: 'Assíntota' },
]

function limitText(value: number): string {
  if (value === Number.POSITIVE_INFINITY) return '+∞'
  if (value === Number.NEGATIVE_INFINITY) return '−∞'
  if (!Number.isFinite(value)) return 'undefined'
  return fmt(value)
}

export default function LimitApproach({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => limitSchema.parse(params), [params])
  const [kind, setKind] = useState<LimitKind>(defaults.kind)
  const [a, setA] = useState(defaults.a)
  const [delta, setDelta] = useState(defaults.delta)

  const domain: [number, number] = [a - 1.6, a + 1.6]
  const sides = oneSidedLimits(kind, a)
  const exists = limitExists(kind, a)
  const continuous = continuousAt(kind, a)

  // Two paths, one either side of a, because the point at a is exactly where the
  // question is and a single path would draw straight over it.
  const paths = useMemo(() => {
    const left: Array<[number, number]> = []
    const right: Array<[number, number]> = []
    const gap = 0.012
    const lo = a - 1.6
    const hi = a + 1.6
    for (let i = 0; i <= 320; i++) {
      const x = lo + ((hi - lo) * i) / 320
      if (Math.abs(x - a) < gap) continue
      const y = limitValue(kind, a, x)
      if (!Number.isFinite(y) || Math.abs(y) > CAP) continue
      ;(x < a ? left : right).push([x, y])
    }
    return { left, right }
  }, [kind, a])

  const X = scaleLinear(domain[0], domain[1], PAD, W - PAD)
  // The visible range follows the values that were actually drawn, so a figure
  // about a hole near y = 4 does not spend half its height on empty axes.
  const drawn = [...paths.left, ...paths.right].map(([, y]) => y).concat([0])
  const lo = Math.min(...drawn)
  const hi = Math.max(...drawn)
  const padding = Math.max(0.6, (hi - lo) * 0.18)
  const Y = scaleLinear(Math.max(-CAP - 1, lo - padding), Math.min(CAP + 1, hi + padding), H - PAD, PAD)

  const reset = () => {
    setKind(defaults.kind)
    setA(defaults.a)
    setDelta(defaults.delta)
  }

  return (
    <FigureFrame
      title={title ?? 'Dois lados, um limite'}
      hint="Estreite δ e observe os dois lados. Se eles se encontram é a questão."
      caption={
        caption ??
        'A faixa sombreada é |x - a| < δ. Um limite existe quando ambos os lados se aproximam do mesmo valor à medida que a faixa estreita, o que um buraco permite e um salto impede.'
      }
      onReset={reset}
      readout={[
        { label: 'limite à esquerda', value: limitText(sides.left) },
        { label: 'limite à direita', value: limitText(sides.right) },
        { label: 'f(a)', value: limitText(valueAtPoint(kind, a)) },
        { label: 'bilateral', value: exists ? 'existe' : 'não existe' },
        { label: 'contínuo', value: continuous ? 'sim' : 'não' },
        { label: 'δ', value: fmt(delta) },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label="Uma função perto de um ponto, com uma faixa móvel em torno desse ponto"
      >
        <rect x={X(a - delta)} y={PAD} width={Math.max(0, X(a + delta) - X(a - delta))} height={H - PAD * 2} fill="var(--accent-blue)" fillOpacity="0.09" />
        <line x1={PAD} y1={Y(0)} x2={W - PAD} y2={Y(0)} stroke="var(--text-muted)" strokeWidth="0.8" />

        <XAxisTicks ticks={[a - 1, a, a + 1]} scale={X} at={Y(0)} format={(v) => fmt(v)} />
        {exists && Number.isFinite(sides.left) && (
          <line x1={PAD} y1={Y(sides.left)} x2={W - PAD} y2={Y(sides.left)} stroke="var(--accent-green)" strokeWidth="1" strokeDasharray="4 4" />
        )}
        {Number.isFinite(sides.left) && Number.isFinite(sides.right) && Math.abs(sides.left - sides.right) > 1e-12 && (
          <>
            <line x1={PAD} y1={Y(sides.left)} x2={W - PAD} y2={Y(sides.left)} stroke="var(--accent-teal)" strokeWidth="1" strokeDasharray="4 4" />
            <line x1={PAD} y1={Y(sides.right)} x2={W - PAD} y2={Y(sides.right)} stroke="var(--accent-teal)" strokeWidth="1" strokeDasharray="4 4" />
          </>
        )}

        <line x1={X(a)} y1={PAD} x2={X(a)} y2={H - PAD} stroke="var(--text-muted)" strokeWidth="0.9" strokeDasharray="2 3" />

        <path d={pathFromPoints(paths.left.map(([x, y]) => [X(x), Y(y)]))} fill="none" stroke="var(--text-primary)" strokeWidth="1.8" />
        <path d={pathFromPoints(paths.right.map(([x, y]) => [X(x), Y(y)]))} fill="none" stroke="var(--text-primary)" strokeWidth="1.8" />

        {kind === 'removable' && <circle cx={X(a)} cy={Y(sides.left)} r="4" fill="var(--bg)" stroke="var(--accent-blue)" strokeWidth="1.6" />}
        {kind === 'jump' && (
          <>
            <circle cx={X(a)} cy={Y(sides.left)} r="3.6" fill="var(--bg)" stroke="var(--accent-teal)" strokeWidth="1.6" />
            <circle cx={X(a)} cy={Y(sides.right)} r="3.6" fill="var(--accent-teal)" />
          </>
        )}
        {kind === 'vertical_asymptote' && (
          <line x1={X(a)} y1={PAD} x2={X(a)} y2={H - PAD} stroke="var(--accent-blue)" strokeWidth="1.4" />
        )}

        <text x={PAD + 2} y={PAD + 10} fontSize="10" fill={exists ? 'var(--accent-green)' : 'var(--accent-teal)'} stroke="var(--bg)" strokeWidth="3" paintOrder="stroke">
          {exists ? 'ambos os lados convergem' : kind === 'jump' ? 'salto: sem limite' : 'ilimitado'}
        </text>
      </svg>

      <div className="mt-3 space-y-2">
        <Select label="Forma" value={kind} options={KIND_OPTIONS} onChange={(v) => setKind(v as LimitKind)} />
        <Slider label="a" value={a} min={-2} max={2} step={0.1} onChange={setA} />
        <Slider label="δ" value={delta} min={0.05} max={1.5} step={0.01} onChange={setDelta} />
      </div>
    </FigureFrame>
  )
}
