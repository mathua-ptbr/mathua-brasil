'use client'

import FlowDiagram, { type FlowNodeDef, type FlowEdgeDef } from './FlowDiagram'

export default function SchedulerFlow() {
  const nodes: FlowNodeDef[] = [
    { id: 'submit', label: 'Questão\nenviada' },
    { id: 'score', label: 'Calcular prioridade\nde cada conceito' },
    { id: 'enforce', label: 'Aplicar\nregras rígidas', variant: 'decision' },
    { id: 'r1', label: 'Pré-requisitos\nDOMINADOS' },
    { id: 'r2', label: 'Nunca repetir o\nmesmo conceito' },
    { id: 'r3', label: '70% prática\n30% revisão' },
    { id: 'select', label: 'Selecionar conceito\nde maior prioridade', variant: 'terminal' },
  ]

  const edges: FlowEdgeDef[] = [
    { id: 'e-submit-score', source: 'submit', target: 'score', animated: true },
    { id: 'e-score-enforce', source: 'score', target: 'enforce', animated: true },
    { id: 'e-enforce-r1', source: 'enforce', target: 'r1' },
    { id: 'e-enforce-r2', source: 'enforce', target: 'r2' },
    { id: 'e-enforce-r3', source: 'enforce', target: 'r3' },
    { id: 'e-r1-select', source: 'r1', target: 'select', animated: true },
    { id: 'e-r2-select', source: 'r2', target: 'select', animated: true },
    { id: 'e-r3-select', source: 'r3', target: 'select', animated: true },
  ]

  return <FlowDiagram nodes={nodes} edges={edges} direction="TB" height={320} />
}
