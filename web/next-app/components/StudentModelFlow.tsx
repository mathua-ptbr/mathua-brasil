'use client'

import FlowDiagram, { type FlowNodeDef, type FlowEdgeDef } from './FlowDiagram'

export default function StudentModelFlow() {
  const nodes: FlowNodeDef[] = [
    { id: 'unseen', label: 'NÃO VISTO' },
    { id: 'learning', label: 'APRENDENDO' },
    { id: 'practicing', label: 'PRATICANDO' },
    { id: 'mastered', label: 'DOMINADO', variant: 'terminal' },
    { id: 'decaying', label: 'DECAINDO', variant: 'error' },
  ]

  // Labels follow internal/mastery/machine.go. Advancement is decided by evidence, so the
  // rungs are named for what the evidence shows, not for a streak. The previous labels were
  // also off by one rung: "first correct" sat on LEARNING -> PRACTICING and "streak reached"
  // on PRACTICING -> MASTERED, which is not the ladder the state diagram draws.
  const edges: FlowEdgeDef[] = [
    { id: 'e-unseen-learning', source: 'unseen', target: 'learning', label: 'primeiro\nacerto', color: 'green', animated: true },
    { id: 'e-learning-practicing', source: 'learning', target: 'practicing', label: 'tentativas\nconsistentes', color: 'green', animated: true },
    { id: 'e-practicing-mastered', source: 'practicing', target: 'mastered', label: 'evidência\natingida', color: 'green', animated: true },
    { id: 'e-mastered-decaying', source: 'mastered', target: 'decaying', label: '14 dias\ninativo', color: 'blue', animated: true },
    { id: 'e-decaying-practicing', source: 'decaying', target: 'practicing', label: 'revisão\ncorreta', dashed: true, color: 'green' },
  ]

  return <FlowDiagram nodes={nodes} edges={edges} direction="TB" height={420} rankSep={150} nodeSep={80} allowZoom />
}
