'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider } from '../Controls'
import { modularSchema } from '../schemas'
import { congruence, euclid, factorize, modPow } from '../math/modular'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

const W = 360
const H = 300
const PAD = 30

export default function ModularLab({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => modularSchema.parse(params), [params])
  const [mode, setMode] = useState(defaults.mode)
  const [a, setA] = useState(defaults.a)
  const [n, setN] = useState(defaults.n)
  const [base, setBase] = useState(defaults.base)
  const [exponent, setExponent] = useState(defaults.exponent)
  const [b, setB] = useState(defaults.b)

  const reset = () => {
    setMode(defaults.mode)
    setA(defaults.a)
    setN(defaults.n)
    setBase(defaults.base)
    setExponent(defaults.exponent)
    setB(defaults.b)
  }

  const cong = congruence(a, n)
  const power = modPow(base, exponent, n)
  const gcd = euclid(a, b)
  const fact = factorize(a)

  const circle = Array.from({ length: Math.max(1, n) }, (_v, index) => {
    const angle = (index / Math.max(1, n)) * Math.PI * 2 - Math.PI / 2
    return { index, x: 180 + 78 * Math.cos(angle), y: 128 + 78 * Math.sin(angle) }
  })
  const selected = cong?.residue ?? -1

  return (
    <FigureFrame
      title={title ?? 'Aritmética inteira exata'}
      hint="Escolha um modelo, depois mude os inteiros. Cada resíduo, quociente e resto é calculado, não esboçado."
      caption={caption ?? 'A aritmética modular mantém o resto. A exponenciação por quadrados reduz a base a cada passo. Euclides substitui o par pelo divisor e o resto, e a fatoração em primos para quando o quociente é primo.'}
      onReset={reset}
      readout={[
        { label: 'modelo', value: mode },
        { label: 'a', value: String(a) },
        { label: 'módulo n', value: String(n) },
        {
          label: 'a = qn + r',
          value: cong ? `${a} = ${cong.quotient}·${n} + ${cong.residue}` : '—',
        },
        {
          label: 'resto',
          value: cong ? String(cong.residue) : '—',
        },
        {
          label: 'potência modular',
          value: power ? `${base}^${exponent} ≡ ${power.value} (mod ${n})` : '—',
        },
        {
          label: 'gcd',
          value: gcd ? `gcd(${Math.abs(a)}, ${Math.abs(b)}) = ${gcd.gcd}` : '—',
        },
        {
          label: 'fatoração',
          value: fact ? `${a} = ${fact.factors.join(' × ')}` : '—',
        },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`${mode} modelo para ${a} módulo ${n}`}
      >
        {mode === 'residue' && (
          <>
            <circle cx="180" cy="128" r="78" fill="none" stroke="var(--text-muted)" strokeWidth="1" />
            {circle.map((point) => (
              <g key={point.index}>
                <circle
                  cx={point.x}
                  cy={point.y}
                  r={point.index === selected ? 5 : 2.5}
                  fill={point.index === selected ? 'var(--accent-blue)' : 'var(--text-muted)'}
                />
                <text x={point.x} y={point.y - 7} textAnchor="middle" fontSize="9" fill="var(--text-secondary)">
                  {point.index}
                </text>
              </g>
            ))}
            <text x="90" y="238" fontSize="10" fill="var(--text-secondary)">
              resíduos mod {n}
            </text>
            <text x="90" y="254" fontSize="10" fill="var(--accent-blue)">
              {a} cai em {selected}
            </text>
          </>
        )}

        {(mode === 'euclid' || mode === 'factor') && (
          <>
            <text x={PAD} y={PAD + 8} fontSize="10" fill="var(--accent-blue)">
              {mode === 'euclid' ? `gcd(${Math.abs(a)}, ${Math.abs(b)})` : `fator ${a}`}
            </text>
            {mode === 'euclid'
              ? (gcd?.steps ?? []).slice(0, 11).map((step, index) => (
                  <text key={index} x={PAD} y={PAD + 28 + index * 18} fontSize="10" fill="var(--text-secondary)">
                    {step.a} = {step.quotient}·{step.b} + {step.remainder}
                  </text>
                ))
              : (fact?.tree ?? []).slice(0, 11).map((line, index) => (
                  <text key={index} x={PAD} y={PAD + 28 + index * 18} fontSize="10" fill="var(--text-secondary)">
                    {line}
                  </text>
                ))}
            {mode === 'euclid' && gcd ? (
              <text x={PAD} y={PAD + 28 + gcd.steps.length * 18} fontSize="10" fill="var(--accent-green)">
                gcd = {gcd.gcd}
              </text>
            ) : null}
            {mode === 'factor' && fact ? (
              <text x={PAD} y={PAD + 28 + fact.tree.length * 18} fontSize="10" fill="var(--accent-green)">
                {fact.factors.join(' × ')}
              </text>
            ) : null}
          </>
        )}

        {mode === 'power' && power && (
          <>
            <text x={PAD} y={PAD + 8} fontSize="10" fill="var(--accent-blue)">
              quadrado repetido mod {n}
            </text>
            <text x={PAD} y={PAD + 30} fontSize="9" fill="var(--text-muted)">
              e
            </text>
            <text x={PAD + 80} y={PAD + 30} fontSize="9" fill="var(--text-muted)">
              base
            </text>
            <text x={PAD + 190} y={PAD + 30} fontSize="9" fill="var(--text-muted)">
              resultado
            </text>
            {power.steps.slice(0, 8).map((step, index) => (
              <g key={index}>
                <text x={PAD} y={PAD + 48 + index * 18} fontSize="10" fill="var(--text-secondary)">
                  {step.exponent}
                </text>
                <text x={PAD + 80} y={PAD + 48 + index * 18} fontSize="10" fill="var(--text-secondary)">
                  {step.base}
                </text>
                <text x={PAD + 190} y={PAD + 48 + index * 18} fontSize="10" fill="var(--text-secondary)">
                  {step.result}
                </text>
              </g>
            ))}
            <text
              x={PAD}
              y={PAD + 48 + Math.min(power.steps.length, 8) * 18 + 8}
              fontSize="10"
              fill="var(--accent-green)"
            >
              {base}^{exponent} ≡ {power.value} (mod {n})
            </text>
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
            <option value="residue">Resíduo</option>
            <option value="power">Quadrado repetido</option>
            <option value="euclid">Euclides</option>
            <option value="factor">Fatoração</option>
          </select>
        </label>
        <div className="grid grid-cols-1 gap-2">
          <Slider label="a" value={a} min={-50} max={100} step={1} onChange={setA} />
          <Slider label="módulo n" value={n} min={2} max={12} step={1} onChange={setN} />
          <Slider label="base" value={base} min={1} max={12} step={1} onChange={setBase} />
          <Slider label="expoente" value={exponent} min={1} max={30} step={1} onChange={setExponent} />
          <Slider label="b" value={b} min={1} max={100} step={1} onChange={setB} />
        </div>
      </div>
    </FigureFrame>
  )
}
