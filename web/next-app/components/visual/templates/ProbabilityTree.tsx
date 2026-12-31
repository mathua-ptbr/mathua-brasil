'use client'

import { useMemo, useState } from 'react'
import FigureFrame from '../FigureFrame'
import { Slider } from '../Controls'
import { probabilityTreeSchema } from '../schemas'
import { probabilityTree } from '../math/probability'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

const W = 360
const H = 300

export default function ProbabilityTree({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => probabilityTreeSchema.parse(params), [params])
  const [prior, setPrior] = useState(defaults.prior)
  const [sensitivity, setSensitivity] = useState(defaults.sensitivity)
  const [specificity, setSpecificity] = useState(defaults.specificity)

  const tree = probabilityTree(prior, sensitivity, specificity)
  const reset = () => {
    setPrior(defaults.prior)
    setSensitivity(defaults.sensitivity)
    setSpecificity(defaults.specificity)
  }

  if (!tree) {
    return (
      <FigureFrame
        title={title ?? 'Um resultado de teste atualiza uma priori'}
        readout={[{ label: 'status', value: 'probabilidades inválidas' }]}
      >
        <p className="font-mono text-[10px] text-mathua-muted">As probabilidades devem ser números finitos.</p>
      </FigureFrame>
    )
  }

  const branch = (x1: number, y1: number, x2: number, y2: number, key: string) => (
    <line key={key} x1={x1} y1={y1} x2={x2} y2={y2} stroke="var(--text-muted)" strokeWidth="1" />
  )
  const node = (x: number, y: number, key: string, fill = 'var(--bg)') => (
    <circle key={key} cx={x} cy={y} r="2.5" fill={fill} stroke="var(--text-muted)" strokeWidth="1" />
  )
  const label = (x: number, y: number, text: string, key: string, anchor: 'start' | 'middle' | 'end' = 'start') => (
    <text key={key} x={x} y={y} textAnchor={anchor} fontSize="8" fill="var(--text-primary)">
      {text}
    </text>
  )

  return (
    <FigureFrame
      title={title ?? 'Um resultado de teste atualiza uma priori'}
      hint="Mude a priori, a sensibilidade ou a especificidade. As quatro folhas são as probabilidades conjuntas, e a posterior é lida a partir das folhas positivas."
      caption={
        caption ??
        'A árvore é o espaço amostral dividido primeiro pelo estado da doença e depois pelo resultado do teste. Cada folha é um produto dos ramos acima dela. P(D | +) é a folha doença-positivo dividida por todas as folhas positivas, então uma doença rara pode continuar rara após um teste positivo.'
      }
      onReset={reset}
      readout={[
        { label: 'prior P(D)', value: fmt(tree.prior, 4) },
        { label: 'sensibilidade P(+|D)', value: fmt(tree.sensitivity, 4) },
        { label: 'especificidade P(−|¬D)', value: fmt(tree.specificity, 4) },
        { label: 'P(+)', value: fmt(tree.positive, 4) },
        { label: 'P(D∩+)', value: fmt(tree.diseasePositive, 4) },
        { label: 'P(¬D∩+)', value: fmt(tree.healthyPositive, 4) },
        { label: 'P(D∩−)', value: fmt(tree.diseaseNegative, 4) },
        { label: 'P(¬D∩−)', value: fmt(tree.healthyNegative, 4) },
        { label: 'P(D|+)', value: fmt(tree.diseaseGivenPositive, 4) },
        { label: 'P(¬D|+)', value: fmt(tree.healthyGivenPositive, 4) },
        { label: 'P(D|−)', value: fmt(tree.diseaseGivenNegative, 4) },
        { label: 'deixa soma', value: fmt(tree.positive + tree.negative, 4) },
      ]}
    >
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mx-auto block h-auto w-full max-w-[420px] font-mono"
        role="img"
        aria-label={`Árvore de probabilidade com priori ${fmt(tree.prior, 3)}, sensibilidade ${fmt(tree.sensitivity, 3)} e especificidade ${fmt(tree.specificity, 3)}`}
      >
        {branch(34, 150, 132, 78, 'raiz-doente')}
        {branch(34, 150, 132, 222, 'raiz-saudável')}
        {branch(132, 78, 238, 42, 'doença-positivo')}
        {branch(132, 78, 238, 114, 'doença-negativo')}
        {branch(132, 222, 238, 186, 'saudável-positivo')}
        {branch(132, 222, 238, 258, 'saudável-negativo')}

        {node(34, 150, 'raiz')}
        {node(132, 78, 'doença')}
        {node(132, 222, 'saudável')}
        {node(238, 42, 'nó-doença-positivo', 'var(--accent-blue)')}
        {node(238, 114, 'nó-doença-negativo')}
        {node(238, 186, 'nó saudável-positivo', 'var(--accent-blue)')}
        {node(238, 258, 'nó saudável-negativo')}

        {label(8, 146, 'início', 'rótulo inicial')}
        {label(70, 106, `D ${fmt(tree.disease, 3)}`, 'rótulo-doença')}
        {label(70, 212, `¬D ${fmt(tree.healthy, 3)}`, 'rótulo saudável')}
        {label(164, 52, `+ ${fmt(tree.positiveGivenDisease, 3)}`, 'rótulo-doença-positivo')}
        {label(164, 112, `− ${fmt(tree.negativeGivenDisease, 3)}`, 'rótulo-doença-negativo')}
        {label(164, 196, `+ ${fmt(tree.positiveGivenHealthy, 3)}`, 'rótulo saudável-positivo')}
        {label(164, 258, `− ${fmt(tree.negativeGivenHealthy, 3)}`, 'rótulo saudável-negativo')}

        {label(244, 38, `D∩+ ${fmt(tree.diseasePositive, 4)}`, 'folha-doença-positivo')}
        {label(244, 110, `D∩− ${fmt(tree.diseaseNegative, 4)}`, 'folha-doença-negativo')}
        {label(244, 182, `¬D∩+ ${fmt(tree.healthyPositive, 4)}`, 'folha saudável-positiva')}
        {label(244, 254, `¬D∩− ${fmt(tree.healthyNegative, 4)}`, 'folha saudável-negativa')}

        <text x={244} y={286} fontSize="8" fill="var(--accent-blue)">
          P(+) = {fmt(tree.positive, 4)}
        </text>
      </svg>

      <div className="mt-3 grid grid-cols-1 gap-1.5">
        <Slider label="Priori" value={prior} min={0} max={1} step={0.01} onChange={setPrior} />
        <Slider
          label="Sensibilidade"
          value={sensitivity}
          min={0}
          max={1}
          step={0.01}
          onChange={setSensitivity}
        />
        <Slider
          label="Especificidade"
          value={specificity}
          min={0}
          max={1}
          step={0.01}
          onChange={setSpecificity}
        />
      </div>
    </FigureFrame>
  )
}
