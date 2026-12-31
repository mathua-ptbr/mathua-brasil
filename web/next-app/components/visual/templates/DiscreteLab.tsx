'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider } from '../Controls'
import { discreteSchema } from '../schemas'
import { binomial, combinations, setOperation, truthTable, type SetOp } from '../math/discrete'
import type { TemplateProps } from '../types'

const W = 360
const H = 300

const SET_LABELS = ['1', '2', '3', '4', '5', '6']

export default function DiscreteLab({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => discreteSchema.parse(params), [params])
  const [mode, setMode] = useState(defaults.mode)
  const [op, setOp] = useState(defaults.op)
  const [setOpValue, setSetOpValue] = useState<SetOp>('union')
  const [leftMask, setLeftMask] = useState(defaults.leftMask)
  const [rightMask, setRightMask] = useState(defaults.rightMask)
  const [n, setN] = useState(defaults.n)
  const [k, setK] = useState(defaults.k)

  const reset = () => {
    setMode(defaults.mode)
    setOp(defaults.op)
    setLeftMask(defaults.leftMask)
    setRightMask(defaults.rightMask)
    setN(defaults.n)
    setK(defaults.k)
  }

  const table = truthTable(op)
  const sets = setOperation(setOpValue, leftMask, rightMask)
  const combos = combinations(n, k)

  return (
    <FigureFrame
      title={title ?? 'Uma estrutura finita que você pode enumerar'}
      hint="Mude o conectivo, os dois conjuntos ou o tamanho do subconjunto. Cada linha e elemento é listado exaustivamente."
      caption={caption ?? 'Uma tabela verdade enumera cada atribuição. Uma operação de conjunto é calculada a partir da pertinência. Uma combinação lista os k-subconjuntos reais, então a contagem binomial pode ser verificada contando-os.'}
      onReset={reset}
      readout={[
        { label: 'modelo', value: mode },
        { label: 'linhas de verdade', value: mode === 'truth' ? String(table.rows.length) : '—' },
        { label: 'linhas verdadeiras', value: mode === 'truth' ? String(table.trueCount) : '—' },
        { label: 'conjunto à esquerda', value: sets.left.join(', ') || 'vazio' },
        { label: 'conjunto à direita', value: sets.right.join(', ') || 'vazio' },
        { label: 'conjunto resultado', value: sets.result.join(', ') || 'vazio' },
        { label: 'cardinalidade', value: String(sets.count) },
        { label: 'C(n, k)', value: mode === 'combinations' ? `${binomial(n, k)} = ${combos.length} listado` : '—' },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`${mode} estrutura discreta`}
      >
        {mode === 'truth' && (
          <>
            <text x={30} y={28} fontSize="10" fill="var(--accent-blue)">
              {table.expression}
            </text>
            {['P', 'Q', 'resultado'].map((label, col) => (
              <text key={label} x={60 + col * 100} y={54} textAnchor="middle" fontSize="10" fill="var(--text-muted)">
                {label}
              </text>
            ))}
            {table.rows.map((row, index) => (
              <g key={index}>
                <text x={60} y={78 + index * 28} textAnchor="middle" fontSize="11" fill="var(--text-secondary)">
                  {row.p ? 'T' : 'F'}
                </text>
                <text x={160} y={78 + index * 28} textAnchor="middle" fontSize="11" fill="var(--text-secondary)">
                  {row.q ? 'T' : 'F'}
                </text>
                <text
                  x={260}
                  y={78 + index * 28}
                  textAnchor="middle"
                  fontSize="11"
                  fill={row.value ? 'var(--accent-green)' : 'var(--accent-red)'}
                >
                  {row.value ? 'T' : 'F'}
                </text>
              </g>
            ))}
          </>
        )}

        {mode === 'sets' && (
          <>
            <circle cx="140" cy="135" r="72" fill="var(--accent-blue)" fillOpacity="0.12" stroke="var(--accent-blue)" />
            <circle cx="220" cy="135" r="72" fill="var(--accent-green)" fillOpacity="0.12" stroke="var(--accent-green)" />
            <text x="94" y="62" fontSize="10" fill="var(--accent-blue)">A</text>
            <text x="256" y="62" fontSize="10" fill="var(--accent-green)">B</text>
            {SET_LABELS.map((label, index) => {
              const inLeft = sets.left.includes(index + 1)
              const inRight = sets.right.includes(index + 1)
              const x = inLeft && inRight ? 180 : inLeft ? 118 : inRight ? 242 : 180
              const y = 112 + (index % 3) * 22
              return (
                <text key={label} x={x} y={y} textAnchor="middle" fontSize="11" fill="var(--text-secondary)">
                  {label}
                </text>
              )
            })}
            <text x={30} y={252} fontSize="10" fill="var(--text-secondary)">
              {sets.op}: A {sets.left.join(', ') || 'vazio'} | B {sets.right.join(', ') || 'vazio'}
            </text>
            <text x={30} y={270} fontSize="10" fill="var(--accent-blue)">
              resultado {sets.result.join(', ') || 'vazio'}
            </text>
          </>
        )}

        {mode === 'combinations' && (
          <>
            <text x={30} y={30} fontSize="10" fill="var(--accent-blue)">
              C({n}, {k}) = {binomial(n, k)}
            </text>
            {combos.slice(0, 18).map((subset, index) => (
              <text key={index} x={30 + (index % 2) * 165} y={56 + Math.floor(index / 2) * 22} fontSize="10" fill="var(--text-secondary)">
                {'{' + subset.join(', ') + '}'}
              </text>
            ))}
          </>
        )}
      </svg>

      <div className="mt-3 space-y-2">
        <label className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
          <span>Modelo</span>
          <select
            aria-label="Modelo"
            value={mode}
            onChange={(event) => setMode(event.target.value as typeof mode)}
            className="h-7 border border-mathua-border bg-transparent px-1 text-[10px] text-mathua-secondary"
          >
            <option value="truth">Tabela-verdade</option>
            <option value="sets">Operação de conjunto</option>
            <option value="combinations">Combinações</option>
          </select>
        </label>
        {mode === 'truth' && (
          <label className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
            <span>Conectivo</span>
            <select
              aria-label="Conectivo"
              value={op}
              onChange={(event) => setOp(event.target.value as typeof op)}
              className="h-7 border border-mathua-border bg-transparent px-1 text-[10px] text-mathua-secondary"
            >
              <option value="and">P e Q</option>
              <option value="or">P or Q</option>
              <option value="implies">P implica Q</option>
              <option value="xor">P xor Q</option>
            </select>
          </label>
        )}
        {mode === 'sets' && (
          <label className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
            <span>Operação</span>
            <select
              aria-label="Operação de conjunto"
              value={sets.op}
              onChange={(event) => setSetOpValue(event.target.value as SetOp)}
              className="h-7 border border-mathua-border bg-transparent px-1 text-[10px] text-mathua-secondary"
            >
              <option value="union">União</option>
              <option value="intersection">Interseção</option>
              <option value="difference">Diferença</option>
              <option value="symmetric">Diferença simétrica</option>
            </select>
          </label>
        )}
        <div className="grid grid-cols-1 gap-2">
          {mode === 'sets' && (
            <>
              <Slider label="Máscara esquerda" value={leftMask} min={0} max={63} step={1} onChange={setLeftMask} />
              <Slider label="Máscara direita" value={rightMask} min={0} max={63} step={1} onChange={setRightMask} />
            </>
          )}
          {mode === 'combinations' && (
            <>
              <Slider label="n" value={n} min={1} max={8} step={1} onChange={setN} />
              <Slider label="k" value={k} min={0} max={8} step={1} onChange={setK} />
            </>
          )}
        </div>
      </div>
    </FigureFrame>
  )
}
