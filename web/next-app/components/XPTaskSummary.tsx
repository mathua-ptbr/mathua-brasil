'use client'

import XPAdjustmentNote from './XPAdjustmentNote'

type Props = {
  answerXP: number
  adjustment: number
  note?: string
  source?: 'performance' | 'effort' | 'legacy' | string
  className?: string
}

function adjustmentLabel(source?: string): string {
  if (source === 'performance') return 'Ajuste de desempenho'
  if (source === 'effort') return 'Ajuste de esforço'
  if (source === 'legacy') return 'Regra de resposta rápida'
  return 'Ajuste da tarefa'
}

function signed(value: number): string {
  return `${value > 0 ? '+' : ''}${value.toLocaleString('pt-BR')} XP`
}

function tone(value: number): string {
  return value < 0 ? 'text-mathua-red' : value > 0 ? 'text-mathua-green' : 'text-mathua-muted'
}

/**
 * The task-level accounting view: what the answers earned, what the actual
 * accountability adjustment was, and the resulting net. The adjustment is the
 * server's applied amount, never a client-side estimate.
 */
export default function XPTaskSummary({ answerXP, adjustment, note, source, className = '' }: Props) {
  const net = answerXP + adjustment
  return (
    <div className={`border border-mathua-border bg-mathua-surface p-4 ${className}`} role="group" aria-label="Resumo de XP da tarefa">
      <p className="font-mono text-[11px] uppercase tracking-[0.16em] text-mathua-muted">Resumo de XP da tarefa</p>
      <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">XP das respostas</p>
          <p className={`mt-1 font-mono text-sm ${tone(answerXP)}`}>{signed(answerXP)}</p>
        </div>
        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{adjustmentLabel(source)}</p>
          <p className={`mt-1 font-mono text-sm ${tone(adjustment)}`}>{signed(adjustment)}</p>
        </div>
        <div>
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">XP líquido</p>
          <p className={`mt-1 font-mono text-sm ${tone(net)}`}>{signed(net)}</p>
        </div>
      </div>
      {note ? (
        <XPAdjustmentNote adjustment={adjustment} note={note} source={source} className="mt-3" />
      ) : adjustment === 0 ? (
        <p className="mt-3 font-mono text-[11px] text-mathua-muted">Sem ajuste de responsabilidade nesta tarefa.</p>
      ) : null}
    </div>
  )
}
