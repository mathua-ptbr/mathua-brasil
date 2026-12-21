'use client'

import { useState } from 'react'
import Link from 'next/link'
import type { GoalPlanRes } from '../lib/api'
import { domainLabel } from '../lib/graphDomains'


interface Props {
  plan: GoalPlanRes
  onStartPractice?: () => void
}

export default function DiagnosticResults({ plan, onStartPractice }: Props) {
  const [expanded, setExpanded] = useState<string | null>(null)

  const domains = new Set([...Object.keys(plan.weak_areas), ...Object.keys(plan.strong_areas)])
  // One deliberate route into instruction. The per-question link was removed
  // from the assessment, so the results screen has to name the first gap rather
  // than bury every weak topic inside a collapsed domain.
  const firstWeak = Array.from(domains).flatMap((domain) => plan.weak_areas[domain] ?? [])[0]
  const readinessPct = Math.round(plan.readiness * 100)
  const estimates = plan.completion_estimates ? Object.entries(plan.completion_estimates).sort((a, b) => Number(a[0]) - Number(b[0])) : []

  return (
    <div className="max-w-3xl mx-auto">
{/* Translate diagnostic placement summary strings to pt-BR */}
      {(plan.frontier_label || plan.placement_course_id) && (
        <div className="border border-mathua-blue bg-mathua-surface p-4 mb-6 text-center">
          {plan.frontier_label && (
            <p className="font-serif text-lg text-mathua-primary">
              Comece aqui: {plan.frontier_label}
              {plan.frontier_conditional && <span className="font-mono text-xs text-mathua-muted"> (provisório)</span>}
            </p>
          )}
          {plan.placement_course_id && (
            <p className="font-mono text-xs text-mathua-secondary mt-1">Curso sugerido: {plan.placement_course_id}</p>
          )}
          {estimates.length > 0 && (
            <p className="font-mono text-[11px] text-mathua-muted mt-2">
              Previsão de conclusão: {estimates.map(([xp, when]) => `${xp} XP → ${when}`).join(' · ')}
            </p>
          )}
          <p className="font-mono text-[10px] text-mathua-muted mt-2">
            “Comece aqui” indica a primeira lacuna no caminho de pré-requisitos até o seu objetivo. Ele pode ficar abaixo do curso escolhido porque esse curso depende dele.
          </p>
          <p className="font-mono text-[10px] text-mathua-muted mt-2">
            Avaliado por fluência, sem limite de tempo. Respostas lentas contam como pontos para reforçar, não como erros.
          </p>
          {plan.conditionally_completed && plan.conditionally_completed.length > 0 && (
            <p className="font-mono text-[10px] text-mathua-muted mt-1">
              Provisório: {plan.conditionally_completed.length} {plan.conditionally_completed.length === 1 ? 'tópico considerado dominado' : 'tópicos considerados dominados'}; voltamos a ele se houver dificuldade.
            </p>
          )}
        </div>
      )}
      <div className="text-center mb-8">
        <div className="relative inline-flex items-center justify-center">
          <svg width="140" height="140" className="-rotate-90">
            <circle cx="70" cy="70" r="60" fill="none" stroke="var(--code-bg)" strokeWidth="10" />
            <circle cx="70" cy="70" r="60" fill="none" stroke="var(--accent-blue)" strokeWidth="10" strokeLinecap="round" strokeDasharray={`${2 * Math.PI * 60}`} strokeDashoffset={`${2 * Math.PI * 60 * (1 - plan.readiness)}`} className="transition-all duration-1000" />
          </svg>
          <span className="absolute text-3xl font-mono font-light text-mathua-primary">{readinessPct}%</span>
        </div>
        <p className="text-mathua-secondary text-sm mt-2">nota do diagnóstico {plan.total_tested > 0 && `(${plan.correct_count}/${plan.total_tested} acertos)`}</p>	
      </div>

      <div className="space-y-3 mb-8">
        {Array.from(domains).sort().map((domain) => {
          const label = domainLabel(domain)
          const weak = plan.weak_areas[domain] || []
          const strong = plan.strong_areas[domain] || []
          const total = weak.length + strong.length
          const weakPct = total > 0 ? Math.round((weak.length / total) * 100) : 0
          const isExpanded = expanded === domain
          return (
            <div key={domain} className="border border-mathua-border bg-mathua-surface">
              <button type="button" onClick={() => setExpanded(isExpanded ? null : domain)} aria-expanded={isExpanded} className="w-full flex items-center justify-between p-3 text-left">
{/* Translate per-domain diagnostic breakdown labels to pt-BR */}
                <span className="font-mono text-xs text-mathua-primary">{label}</span>
                <span className="font-mono text-[11px] text-mathua-muted">{weak.length} para revisar · {strong.length} {strong.length === 1 ? 'dominado' : 'dominados'}</span>
              </button>
              <div className="px-3 pb-2">
                <div className="h-1.5 bg-mathua-code overflow-hidden">
                  <div className="h-full bg-mathua-blue transition-all" style={{ width: `${weakPct}%` }} />
                </div>
              </div>
              {isExpanded && (
                <div className="px-3 pb-3 border-t border-mathua-border mt-1 pt-2">
                  {weak.length > 0 && (
                    <div className="mb-2">
                      <p className="font-mono text-[10px] uppercase text-mathua-red mb-1">Precisa revisar</p>
                      <div className="flex flex-wrap gap-1.5">
                        {weak.map((c) => (
                          <Link key={c.id} href={`/learn?concept=${encodeURIComponent(c.id)}`} className="text-xs font-mono border border-mathua-border px-2 py-1 hover:border-mathua-blue hover:text-mathua-blue">
                            {c.label}
                          </Link>
                        ))}
                      </div>
                    </div>
                  )}
                  {strong.length > 0 && (
                    <div>
                      <p className="font-mono text-[10px] uppercase text-mathua-green mb-1">Dominado</p>
                      <p className="font-mono text-xs text-mathua-secondary">{strong.join(', ')}</p>
                    </div>
                  )}
                </div>
              )}	      
            </div>
          )
        })}
      </div>

      {(firstWeak || onStartPractice) && (
        <div className="text-center">
          <div className="flex flex-wrap items-center justify-center gap-3">
            {firstWeak && (
              <Link
                href={`/learn?concept=${encodeURIComponent(firstWeak.id)}`}
                className="inline-flex h-12 items-center border border-mathua-blue px-8 font-mono text-sm text-mathua-blue hover:bg-mathua-blue-faint"
              >
{/* Translate diagnostic action links and buttons to pt-BR */}
                Aprender {firstWeak.label} →
              </Link>
            )}
            {onStartPractice && (
              <button type="button" onClick={onStartPractice} className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue px-10 h-12 font-mono text-sm">
                Começar a praticar →
              </button>
            )}
          </div>
          <div className="mt-3">
            <Link href="/history" className="font-mono text-xs text-mathua-muted hover:text-mathua-primary">
              Todas as questões que você respondeu →
            </Link>
          </div>	      
        </div>
      )}
    </div>
  )
}
