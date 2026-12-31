'use client'

import { useId, useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider, Toggle } from '../Controls'
import { XAxisTicks, YAxisTicks } from '../Axis'
import { functionGraphSchema } from '../schemas'
import {
  FUNCTION_FAMILIES,
  domainOf,
  endBehavior,
  functionFormula,
  functionValue,
  inverseFormula,
  inverseIsFunction,
  rangeOf,
  type FunctionFamily,
} from '../math/functionGraph'
import { scaleLinear } from '../scale'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

const W = 360
const H = 320
const PAD = 30
const X_MIN = -4
const X_MAX = 4
const Y_MIN = -4
const Y_MAX = 4

export default function FunctionGraph({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => functionGraphSchema.parse(params), [params])
  const [family, setFamily] = useState<FunctionFamily>(defaults.family)
  const [a, setA] = useState(defaults.a)
  const [h, setH] = useState(defaults.h)
  const [k, setK] = useState(defaults.k)
  const [showInverse, setShowInverse] = useState(defaults.showInverse)
  const clipId = useId()

  const X = scaleLinear(X_MIN, X_MAX, PAD, W - PAD)
  const Y = scaleLinear(Y_MAX, Y_MIN, PAD, H - PAD)
  const ticksX = [-4, -3, -2, -1, 0, 1, 2, 3, 4]
  const ticksY = [-4, -3, -2, -1, 0, 1, 2, 3, 4]

  const formula = functionFormula(family, a, h, k)
  const ends = endBehavior(family, a)
  const inverse = inverseIsFunction(family, a)
  const inverseText = inverseFormula(family, a, h, k) ?? 'não é função neste domínio'

  const curve = useMemo(() => {
    let d = ''
    let drawing = false
    for (let index = 0; index <= 240; index++) {
      const x = X_MIN + ((X_MAX - X_MIN) * index) / 240
      const y = functionValue(family, a, h, k, x)
      if (y === null || y < Y_MIN || y > Y_MAX) {
        drawing = false
        continue
      }
      d += `${drawing ? 'L' : 'M'}${X(x).toFixed(2)},${Y(y).toFixed(2)} `
      drawing = true
    }
    return d.trim()
  }, [family, a, h, k, X, Y])

  const reflected = useMemo(() => {
    if (!showInverse) return ''
    let d = ''
    let drawing = false
    for (let index = 0; index <= 240; index++) {
      const x = X_MIN + ((X_MAX - X_MIN) * index) / 240
      const y = functionValue(family, a, h, k, x)
      if (y === null || y < X_MIN || y > X_MAX || x < Y_MIN || x > Y_MAX) {
        drawing = false
        continue
      }
      d += `${drawing ? 'L' : 'M'}${X(y).toFixed(2)},${Y(x).toFixed(2)} `
      drawing = true
    }
    return d.trim()
  }, [family, a, h, k, showInverse, X, Y])

  const reset = () => {
    setFamily(defaults.family)
    setA(defaults.a)
    setH(defaults.h)
    setK(defaults.k)
    setShowInverse(defaults.showInverse)
  }

  const vertex = family === 'quadratic' ? `(${fmt(h, 2)}, ${fmt(k, 2)})` : '—'

  return (
    <FigureFrame
      title={title ?? 'A função e sua inversa compartilham um gráfico'}
      hint="Mude a família, a escala a, o deslocamento h e a elevação k. A curva tracejada é a reflexão em y = x."
      caption={
        caption ??
        'Uma função e sua inversa trocam x e y, então seus gráficos são reflexões na reta y = x. Uma quadrática não é injetora em todos os x reais, então sua reflexão não é uma função a menos que o domínio seja restrito.'
      }
      onReset={reset}
      readout={[
        { label: 'família', value: FUNCTION_FAMILIES.find((item) => item.id === family)?.label ?? family },
        { label: 'fórmula', value: formula },
        { label: 'comportamento final', value: `esquerda ${ends.left}, direita ${ends.right}` },
        { label: 'domínio', value: domainOf(family) },
        { label: 'intervalo', value: rangeOf(family, a, k) },
        { label: 'vértice', value: vertex },
        { label: 'inversa', value: inverse ? 'uma função' : 'não é uma função neste domínio' },
        { label: 'fórmula da inversa', value: inverseText },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`Gráfico de ${formula} com sua reflexão inversa`}
      >
        <defs>
          <clipPath id={clipId}>
            <rect x={PAD} y={PAD} width={W - PAD * 2} height={H - PAD * 2} />
          </clipPath>
        </defs>

        <line x1={PAD} y1={Y(0)} x2={W - PAD} y2={Y(0)} stroke="var(--text-muted)" strokeWidth="0.8" />
        <line x1={X(0)} y1={PAD} x2={X(0)} y2={H - PAD} stroke="var(--text-muted)" strokeWidth="0.8" />

        <g clipPath={`url(#${clipId})`}>
          <line
            x1={X(X_MIN)}
            y1={Y(X_MIN)}
            x2={X(X_MAX)}
            y2={Y(X_MAX)}
            stroke="var(--text-muted)"
            strokeWidth="0.8"
            strokeDasharray="3 3"
          />
          <path d={curve} fill="none" stroke="var(--accent-blue)" strokeWidth="2" />
          {showInverse ? (
            <path d={reflected} fill="none" stroke="var(--accent-green)" strokeWidth="1.8" strokeDasharray="5 4" />
          ) : null}
          {family === 'quadratic' ? (
            <circle cx={X(h)} cy={Y(k)} r="3.5" fill="var(--accent-blue)" />
          ) : null}
        </g>

        <XAxisTicks ticks={ticksX} scale={X} at={Y(0)} />
        <YAxisTicks ticks={ticksY} scale={Y} at={X(0)} />

        <text x={PAD + 2} y={PAD + 10} fontSize="10" fill="var(--accent-blue)">
          {formula}
        </text>
        {showInverse ? (
          <text x={W - PAD - 2} y={H - PAD - 4} fontSize="9" fill="var(--accent-green)" textAnchor="end">
            inversa
          </text>
        ) : null}
      </svg>

      <div className="mt-3 space-y-2">
        <div className="flex items-center gap-2">
          <label htmlFor="function-family" className="w-14 shrink-0 font-mono text-[10px] text-mathua-muted">
            Família
          </label>
          <select
            id="function-family"
            aria-label="Família"
            value={family}
            onChange={(event) => setFamily(event.target.value as FunctionFamily)}
            className="h-7 min-w-0 border border-mathua-border bg-transparent px-1 font-mono text-[10px] text-mathua-secondary"
          >
            {FUNCTION_FAMILIES.map((item) => (
              <option key={item.id} value={item.id}>
                {item.label}
              </option>
            ))}
          </select>
        </div>
        <Slider label="Escala a" value={a} min={-2} max={2} step={0.1} onChange={setA} />
        <Slider label="Deslocamento h" value={h} min={-2} max={2} step={0.1} onChange={setH} />
        <Slider label="Elevação k" value={k} min={-2} max={2} step={0.1} onChange={setK} />
        <Toggle label="Mostrar inversa" checked={showInverse} onChange={setShowInverse} />
      </div>
    </FigureFrame>
  )
}
