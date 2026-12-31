'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider } from '../Controls'
import { XAxisTicks } from '../Axis'
import { inferenceSchema } from '../schemas'
import {
  densityCurve,
  distributionPdf,
  inferenceModel,
  type InferenceDistribution,
} from '../math/inference'
import { scaleLinear } from '../scale'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

const W = 360
const H = 330
const PAD = 32
const XMIN = -4
const XMAX = 6
const PLOT_TOP = 26
const PLOT_BOTTOM = 214

type Point = [number, number]

function areaPath(points: Point[], baseline: number): string {
  if (points.length === 0) return ''
  const top = points.map(([x, y], index) => `${index === 0 ? 'M' : 'L'}${x.toFixed(2)},${y.toFixed(2)}`).join(' ')
  const last = points[points.length - 1]
  const first = points[0]
  return `${top} L${last[0].toFixed(2)},${baseline.toFixed(2)} L${first[0].toFixed(2)},${baseline.toFixed(2)} Z`
}

export default function InferenceLab({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => inferenceSchema.parse(params), [params])
  const [dist, setDist] = useState<InferenceDistribution>(defaults.dist)
  const [df, setDf] = useState(defaults.df)
  const [alpha, setAlpha] = useState(defaults.alpha)
  const [effect, setEffect] = useState(defaults.effect)
  const [observed, setObserved] = useState(defaults.observed)

  const model = useMemo(
    () => inferenceModel({ dist, df, alpha, effect, observed }),
    [dist, df, alpha, effect, observed],
  )
  const X = scaleLinear(XMIN, XMAX, PAD, W - PAD)
  const highest = Math.max(
    distributionPdf(dist, df, 0),
    distributionPdf(dist, df, effect),
    distributionPdf(dist, df, observed),
  )
  const Y = scaleLinear(0, highest * 1.08, PLOT_BOTTOM, PLOT_TOP)
  const ticks = [-4, -2, 0, 2, 4, 6]

  const curve = (center: number): Point[] =>
    densityCurve(dist, df, XMIN - center, XMAX - center, 160).map(([x, density]) => [
      X(x + center),
      Y(density),
    ])

  const nullCurve = curve(0)
  const altCurve = curve(effect)
  const critical = model.critical
  const leftTail = Number.isFinite(critical)
    ? densityCurve(dist, df, XMIN, -critical, 90).map(([x, density]) => [X(x), Y(density)] as Point)
    : []
  const rightTail = Number.isFinite(critical)
    ? densityCurve(dist, df, critical, XMAX, 130).map(([x, density]) => [X(x), Y(density)] as Point)
    : []

  const reset = () => {
    setDist(defaults.dist)
    setDf(defaults.df)
    setAlpha(defaults.alpha)
    setEffect(defaults.effect)
    setObserved(defaults.observed)
  }

  const decision = model.reject ? 'rejeita a nula' : 'não rejeita'
  const intervalText = Number.isFinite(model.interval[0])
    ? `[${fmt(model.interval[0], 2)}, ${fmt(model.interval[1], 2)}]`
    : '—'

  return (
    <FigureFrame
      title={title ?? 'Um teste é uma distribuição e duas caudas'}
      hint="Mova a estatística observada e o efeito verdadeiro. As caudas sombreadas são alfa, a linha vertical é a observação, e o intervalo abaixo usa o mesmo valor crítico."
      caption={
        caption ??
        'Sob a hipótese nula a estatística segue a distribuição azul. A região de rejeição são as duas caudas cuja área total é alfa. A estatística observada fixa o valor-p, a decisão e o intervalo. A curva laranja é a alternativa, então sua massa dentro da região de rejeição é o poder.'
      }
      onReset={reset}
      readout={[
        { label: 'distribuição nula', value: dist === 'z' ? 'normal padrão' : `t com ${df} gl` },
        { label: 'alfa', value: fmt(alpha, 3) },
        { label: 'valor crítico', value: fmt(critical, 3) },
        { label: 'efeito verdadeiro', value: fmt(effect, 2) },
        { label: 'estatística observada', value: fmt(model.statistic, 3) },
        { label: 'valor-p', value: fmt(model.pValue, 4) },
        { label: 'decisão', value: decision },
        { label: 'potência', value: fmt(model.power, 3) },
        { label: 'Erro tipo II', value: fmt(model.typeTwo, 3) },
        { label: 'intervalo', value: intervalText },
        ...(model.note ? [{ label: 'nota', value: model.note }] : []),
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`Bilateral ${dist} teste com alfa ${fmt(alpha, 2)} e estatística observada ${fmt(observed, 2)}`}
      >
        <line x1={PAD} x2={W - PAD} y1={PLOT_BOTTOM} y2={PLOT_BOTTOM} stroke="var(--text-muted)" strokeWidth="0.8" />

        <path d={areaPath(leftTail, PLOT_BOTTOM)} fill="var(--accent-red)" fillOpacity="0.22" />
        <path d={areaPath(rightTail, PLOT_BOTTOM)} fill="var(--accent-red)" fillOpacity="0.22" />

        <path
          d={nullCurve.map(([x, y], index) => `${index === 0 ? 'M' : 'L'}${x.toFixed(2)},${y.toFixed(2)}`).join(' ')}
          fill="none"
          stroke="var(--accent-blue)"
          strokeWidth="2"
        />
        <path
          d={altCurve.map(([x, y], index) => `${index === 0 ? 'M' : 'L'}${x.toFixed(2)},${y.toFixed(2)}`).join(' ')}
          fill="none"
          stroke="var(--chart-3)"
          strokeWidth="1.6"
          strokeDasharray="5 3"
        />

        <line x1={X(-critical)} x2={X(-critical)} y1={PLOT_TOP} y2={PLOT_BOTTOM} stroke="var(--accent-red)" strokeWidth="1" strokeDasharray="3 3" />
        <line x1={X(critical)} x2={X(critical)} y1={PLOT_TOP} y2={PLOT_BOTTOM} stroke="var(--accent-red)" strokeWidth="1" strokeDasharray="3 3" />
        <line x1={X(observed)} x2={X(observed)} y1={PLOT_TOP - 2} y2={PLOT_BOTTOM + 4} stroke="var(--text-primary)" strokeWidth="1.8" />

        <text x={X(critical) + 4} y={PLOT_TOP + 10} fontSize="8" fill="var(--accent-red)">
          {fmt(critical, 2)}
        </text>
        <text x={X(observed) + 4} y={PLOT_BOTTOM - 6} fontSize="8" fill="var(--text-primary)">
          {dist} = {fmt(observed, 2)}
        </text>
        <text x={PAD} y={PLOT_TOP + 10} fontSize="9" fill="var(--text-muted)">
          nulo
        </text>
        <text x={PAD + 38} y={PLOT_TOP + 10} fontSize="9" fill="var(--chart-3)">
          alternativa
        </text>

        <text x={PAD} y={250} fontSize="9" fill="var(--text-muted)">
          intervalo a partir do mesmo valor crítico
        </text>
        <line x1={X(model.interval[0])} x2={X(model.interval[1])} y1={274} y2={274} stroke="var(--accent-teal)" strokeWidth="4" strokeLinecap="round" />
        <line x1={X(model.interval[0])} x2={X(model.interval[0])} y1={268} y2={280} stroke="var(--accent-teal)" strokeWidth="1.5" />
        <line x1={X(model.interval[1])} x2={X(model.interval[1])} y1={268} y2={280} stroke="var(--accent-teal)" strokeWidth="1.5" />
        <circle cx={X(observed)} cy={274} r="3.5" fill="var(--text-primary)" />
        <text x={X(observed)} y={292} textAnchor="middle" fontSize="8" fill="var(--text-muted)">
          {fmt(observed, 2)}
        </text>

        <XAxisTicks ticks={ticks} scale={X} at={PLOT_BOTTOM} />
      </svg>

      <div className="mt-3 grid grid-cols-1 gap-2">
        <div className="flex items-center gap-2">
          <label htmlFor="inference-distribution" className="w-24 shrink-0 font-mono text-[10px] text-mathua-muted">
            Distribuição
          </label>
          <select
            id="inference-distribution"
            aria-label="Distribuição"
            value={dist}
            onChange={(event) => setDist(event.target.value as InferenceDistribution)}
            className="h-7 min-w-0 flex-1 border border-mathua-border bg-transparent px-1 font-mono text-[10px] text-mathua-secondary"
          >
            <option value="z">normal padrão</option>
            <option value="t">t de Student</option>
          </select>
        </div>
        {dist === 't' ? <Slider label="Graus de liberdade" value={df} min={1} max={60} step={1} onChange={setDf} /> : null}
        <Slider label="Alfa" value={alpha} min={0.01} max={0.2} step={0.01} onChange={setAlpha} />
        <Slider label="Efeito verdadeiro" value={effect} min={-1} max={3} step={0.1} onChange={setEffect} />
        <Slider label="Estatística observada" value={observed} min={-4} max={6} step={0.1} onChange={setObserved} />
      </div>
    </FigureFrame>
  )
}
