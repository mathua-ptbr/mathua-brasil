'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider } from '../Controls'
import { groupSchema } from '../schemas'
import { elementOrder, generatedSubgroup, groupById, inverseOf, isAbelian } from '../math/group'
import type { TemplateProps } from '../types'

const W = 360
const H = 300

export default function GroupTable({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => groupSchema.parse(params), [params])
  const [groupId, setGroupId] = useState(defaults.group)
  const [element, setElement] = useState(defaults.element)
  const group = groupById(groupId)
  const index = Math.min(element, group.elements.length - 1)
  const order = elementOrder(group, index)
  const inverse = inverseOf(group, index)
  const subgroup = generatedSubgroup(group, index)
  const cell = Math.min(38, 260 / group.elements.length)

  const reset = () => {
    setGroupId(defaults.group)
    setElement(defaults.element)
  }

  return (
    <FigureFrame
      title={title ?? 'A tabela de operações é o grupo'}
      hint="Escolha um elemento. Suas potências, ordem e inversa vêm da tabela, não de uma analogia geométrica."
      caption={caption ?? 'Um grupo é um conjunto com uma operação associativa, um elemento neutro e inversos. A tabela lista todos os produtos. Um subgrupo gerado por um elemento é o conjunto de suas potências.'}
      onReset={reset}
      readout={[
        { label: 'grupo', value: `${group.label} (${group.description})` },
        { label: 'elemento', value: group.elements[index] },
        { label: 'ordem', value: String(order) },
        { label: 'inversa', value: group.elements[inverse] },
        { label: 'subgrupo gerado', value: subgroup.map((i) => group.elements[i]).join(', ') },
        { label: 'abeliano', value: isAbelian(group) ? 'sim' : 'não' },
        { label: 'cíclico', value: group.cyclic ? 'sim' : 'não' },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`Tabela de operação para ${group.label}`}
      >
        <text x={40} y={18} fontSize="10" fill="var(--text-secondary)">
          {group.label}
        </text>
        {group.elements.map((label, col) => (
          <text key={`h${col}`} x={40 + col * cell + cell / 2} y={38} textAnchor="middle" fontSize="9" fill="var(--text-muted)">
            {label}
          </text>
        ))}
        {group.elements.map((label, row) => (
          <g key={`r${row}`}>
            <text x={34} y={52 + row * cell + cell / 2} textAnchor="end" fontSize="9" fill="var(--text-muted)">
              {label}
            </text>
            {group.elements.map((_col, col) => {
              const value = group.table[row][col]
              const highlight = row === index || col === index
              const inSubgroup = subgroup.includes(value)
              return (
                <g key={`${row}-${col}`}>
                  <rect
                    x={40 + col * cell}
                    y={44 + row * cell}
                    width={cell}
                    height={cell}
                    fill={highlight ? 'var(--accent-blue)' : inSubgroup ? 'var(--chart-2)' : 'transparent'}
                    fillOpacity={highlight ? 0.18 : inSubgroup ? 0.1 : 0}
                    stroke="var(--text-muted)"
                    strokeWidth="0.5"
                  />
                  <text
                    x={40 + col * cell + cell / 2}
                    y={44 + row * cell + cell / 2 + 3}
                    textAnchor="middle"
                    fontSize="9"
                    fill={inSubgroup ? 'var(--accent-blue)' : 'var(--text-secondary)'}
                  >
                    {group.elements[value]}
                  </text>
                </g>
              )
            })}
          </g>
        ))}
        <text x={40} y={44 + group.elements.length * cell + 18} fontSize="10" fill="var(--text-secondary)">
          selecionado {group.elements[index]}: ordem {order}, inversa {group.elements[inverse]}
        </text>
      </svg>

      <div className="mt-3 space-y-2">
        <label className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
          <span>Grupo</span>
          <select
            aria-label="Grupo"
            value={groupId}
            onChange={(event) => {
              setGroupId(event.target.value as typeof groupId)
              setElement(0)
            }}
            className="h-7 border border-mathua-border bg-transparent px-1 text-[10px] text-mathua-secondary"
          >
            <option value="z4">Z4, adição módulo 4</option>
            <option value="z5">Z5, adição módulo 5</option>
            <option value="s3">S3, simetrias do triângulo</option>
          </select>
        </label>
        <div className="grid grid-cols-1 gap-2">
          <Slider
            label="Elemento"
            value={index}
            min={0}
            max={group.elements.length - 1}
            step={1}
            onChange={setElement}
          />
        </div>
      </div>
    </FigureFrame>
  )
}
