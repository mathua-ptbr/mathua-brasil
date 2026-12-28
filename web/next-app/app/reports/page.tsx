'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import Link from 'next/link'
import AppShell from '@/components/app-shell'
import Footer from '@/components/Footer'
import SectionHeader from '@/components/SectionHeader'
import { getLearnerReport, getLearnerReportHistory } from '@/lib/api'
import { DOMAIN_ORDER, SHOW_UNIVERSITY, domainLabel } from '@/lib/graphDomains'
import type {
  LearnerAssessment,
  LearnerDomainSummary,
  LearnerHistoryEvent,
  LearnerMasteryRow,
  LearnerReport,
} from '@/lib/api'

const VISIBLE_DOMAINS = new Set<string>(DOMAIN_ORDER)

const PERIODS = [
  { days: 7, label: 'Últimos 7 dias' },
  { days: 30, label: 'Últimos 30 dias' },
  { days: 90, label: 'Últimos 90 dias' },
  { days: 0, label: 'Todo o histórico' },
]

const TABS = [
  { id: 'overview', label: 'Visão geral' },
  { id: 'mastery', label: 'Domínio' },
  { id: 'assessments', label: 'Avaliações' },
  { id: 'history', label: 'Histórico de estudo' },
] as const

type TabID = (typeof TABS)[number]['id']

function fmtDate(value?: string): string {
  if (!value) return 'Não registrado'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return 'Não registrado'
  return d.toLocaleDateString('pt-BR', { year: 'numeric', month: 'short', day: 'numeric' })
}

function fmtDateTime(value?: string): string {
  if (!value) return 'Não registrado'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return 'Não registrado'
  return d.toLocaleString('pt-BR', { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function stateLabel(row: LearnerMasteryRow): string {
  if (row.decaying) return 'Revisão pendente'
  switch (row.state) {
    case 'mastered':
      return 'Dominado'
    case 'due_for_review':
      return 'Revisão pendente'
    case 'in_progress':
      return 'Em andamento'
    case 'unlocked':
      return 'Acessível'
    case 'upcoming':
      return 'Ainda não acessível'
    case 'locked':
      return 'Bloqueado'
    default:
      return row.state || 'Desconhecido'
  }
}

function stateTone(row: LearnerMasteryRow): string {
  if (row.decaying || row.state === 'due_for_review') return 'border-[var(--accent-red)]/40 text-[var(--accent-red)]'
  switch (row.state) {
    case 'mastered':
      return 'border-[var(--accent-green)]/40 text-[var(--accent-green)]'
    case 'in_progress':
      return 'border-[var(--accent-blue)]/40 text-[var(--accent-blue)]'
    default:
      return 'border-[var(--border)] text-mathua-secondary'
  }
}

function Metric({ label, value, note }: { label: string; value: string; note: string }) {
  return (
    <div className="border border-[var(--border)] rounded-none p-4 min-w-0">
      <div className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</div>
      <div className="text-2xl font-semibold mt-1 tabular-nums">{value}</div>
      <p className="text-xs text-mathua-secondary mt-1 leading-snug">{note}</p>
    </div>
  )
}

export default function ReportsPage() {
  const [tab, setTab] = useState<TabID>('overview')
  const [days, setDays] = useState(30)
  const [domain, setDomain] = useState('')
  const [domainOptions, setDomainOptions] = useState<LearnerDomainSummary[]>([])
  const [report, setReport] = useState<LearnerReport | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [visibleMastery, setVisibleMastery] = useState(100)
  const [history, setHistory] = useState<LearnerHistoryEvent[]>([])
  const [historyTotal, setHistoryTotal] = useState(0)
  const [historyLoading, setHistoryLoading] = useState(false)

  const load = useCallback(async (nextDays: number, nextDomain: string) => {
    setLoading(true)
    setError('')
    try {
      const data = await getLearnerReport({ days: nextDays, domain: nextDomain || undefined })
      setReport(data)
      setHistory(data.history ?? [])
      setHistoryTotal(data.history_total)
      setVisibleMastery(100)
      if (!nextDomain) setDomainOptions((data.domains ?? []).filter((d) => SHOW_UNIVERSITY || VISIBLE_DOMAINS.has(d.id)))
    } catch (err) {
      const msg = err instanceof Error ? err.message : ''
      if (msg.endsWith(': 404')) {
        setError('Nenhum relatório disponível ainda. Conclua uma atividade ou entre na sua conta para registrar seu progresso.')
      } else {
        setError(msg || 'Não foi possível carregar o relatório.')
      }
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load(days, domain)
  }, [days, domain, load])

  const loadMoreHistory = useCallback(async () => {
    if (!report || historyLoading || history.length >= historyTotal) return
    setHistoryLoading(true)
    try {
      const page = await getLearnerReportHistory({ limit: 25, offset: history.length })
      setHistory((current) => {
        const seen = new Set(current.map((e) => `${e.kind}:${e.id}`))
        return [...current, ...page.events.filter((e) => !seen.has(`${e.kind}:${e.id}`))]
      })
      setHistoryTotal(page.total)
    } catch {
      setError('Não foi possível carregar mais histórico.')
    } finally {
      setHistoryLoading(false)
    }
  }, [history.length, historyLoading, historyTotal, report])

  const activity = useMemo(() => (report?.activity ?? []).slice(-90), [report])
  const maxQuestions = useMemo(() => activity.reduce((max, day) => Math.max(max, day.questions), 1), [activity])
  const visibleDomains = useMemo(
    () => (report?.domains ?? []).filter((d) => SHOW_UNIVERSITY || VISIBLE_DOMAINS.has(d.id)),
    [report],
  )
  const mastery = useMemo(
    () => (report?.mastery ?? []).filter((r) => SHOW_UNIVERSITY || VISIBLE_DOMAINS.has(r.domain)),
    [report],
  )
  const periodLabel = PERIODS.find((p) => p.days === days)?.label ?? report?.period.label ?? ''
  const overviewTotals = useMemo(() => {
    if (!report) return null
    if (!SHOW_UNIVERSITY && !domain && visibleDomains.length > 0) {
      const total = visibleDomains.reduce((s, d) => s + d.conceptCount, 0)
      const mastered = visibleDomains.reduce((s, d) => s + d.masteredCount, 0)
      const in_progress = visibleDomains.reduce((s, d) => s + d.inProgressCount, 0)
      const unlocked = visibleDomains.reduce((s, d) => s + d.unlockedCount, 0)
      const locked = Math.max(0, total - mastered - in_progress - unlocked)
      return { total, mastered, in_progress, unlocked, locked }
    }
    return report.overview
  }, [domain, report, visibleDomains])
  const assessments = report?.assessments ?? []

  return (
    <AppShell>
      <main className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <div className="print-report">
          <section className="pt-8 min-w-0 overflow-hidden">
            <div className="flex flex-wrap items-start justify-between gap-4 report-no-print">
              <div className="min-w-0">
                <h1 className="text-2xl font-semibold">Relatórios</h1>
                <p className="text-sm text-mathua-secondary mt-1 max-w-2xl">
                  Um registro do que você aprendeu, das evidências por trás disso e do que você tentou. Ele é construído
                  a partir do progresso, das respostas e das conclusões registradas, não de estimativas.
                </p>
              </div>
              <button
                type="button"
                onClick={() => window.print()}
                disabled={!report || loading}
                className="h-9 px-4 font-mono text-[11px] uppercase tracking-wider border border-[var(--border)] rounded-none hover:bg-[var(--surface)] disabled:opacity-50"
              >
                Imprimir relatório
              </button>
            </div>

            {report && (
              <p className="text-xs text-mathua-muted mt-3">
                {report.learner.name || 'Estudante'} · gerado em {fmtDateTime(report.generated_at)} · {periodLabel}
              </p>
            )}

            <div className="flex flex-wrap gap-2 mt-5 report-no-print" role="group" aria-label="Período do relatório">
              {PERIODS.map((p) => (
                <button
                  key={p.days}
                  type="button"
                  onClick={() => setDays(p.days)}
                  aria-pressed={days === p.days}
                  className={`px-3 h-8 font-mono text-[11px] uppercase tracking-wider border rounded-none transition-colors ${
                    days === p.days
                      ? 'border-mathua-blue bg-mathua-blue text-white'
                      : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                  }`}
                >
                  {p.label}
                </button>
              ))}
              <label className="sr-only" htmlFor="report-domain">
                Domínio
              </label>
              <select
                id="report-domain"
                value={domain}
                onChange={(event) => setDomain(event.target.value)}
                className="h-8 px-2 border border-[var(--border)] rounded-none bg-[var(--bg)] font-mono text-[11px] uppercase tracking-wider"
              >
                <option value="">Todos os domínios</option>
                {domainOptions.map((d) => (
                  <option key={d.id} value={d.id}>
                    {domainLabel(d.id)}
                  </option>
                ))}
              </select>
            </div>

            {error && (
              <div className="mt-5 border border-[var(--accent-red)]/40 rounded-none p-4" role="alert">
                <p className="text-sm">{error}</p>
                <button
                  type="button"
                  onClick={() => void load(days, domain)}
                  className="mt-2 text-sm underline underline-offset-4"
                >
                  Tentar novamente
                </button>
              </div>
            )}

            {loading && !report && (
              <div className="mt-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4" aria-busy="true" aria-label="Carregando relatório">
                {[0, 1, 2, 3].map((i) => (
                  <div key={i} className="h-28 rounded-none border border-[var(--border)] bg-[var(--surface)] animate-pulse" />
                ))}
              </div>
            )}

            {report && (
              <>
                <div className="flex flex-wrap gap-2 mt-6 report-no-print" role="tablist" aria-label="Seções do relatório">
                  {TABS.map((t) => (
                    <button
                      key={t.id}
                      type="button"
                      role="tab"
                      aria-selected={tab === t.id}
                      aria-controls={`panel-${t.id}`}
                      id={`tab-${t.id}`}
                      onClick={() => setTab(t.id)}
                      className={`px-3 py-2 text-sm border rounded-none transition-colors ${
                        tab === t.id
                          ? 'border-mathua-blue bg-mathua-blue text-white font-medium'
                          : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                      }`}
                    >
                      {t.label}
                    </button>
                  ))}
                </div>

                <div
                  id="panel-overview"
                  role="tabpanel"
                  aria-labelledby="tab-overview"
                  data-report-panel
                  className={`pt-6 ${tab === 'overview' ? '' : 'hidden'}`}
                >
                  <SectionHeader title="Visão geral" />
                  <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                    <Metric
                      label="Dominados"
                      value={(overviewTotals?.mastered ?? 0).toLocaleString('pt-BR')}
                      note={`de ${(overviewTotals?.total ?? 0).toLocaleString('pt-BR')} conceitos em exibição (${overviewTotals?.total ? Math.round((overviewTotals.mastered / overviewTotals.total) * 100) : 0}%). Apenas dominados, não visualizados ou desbloqueados.`}
                    />
                    <Metric
                      label="Em andamento"
                      value={(overviewTotals?.in_progress ?? 0).toLocaleString('pt-BR')}
                      note="Conceitos iniciados com evidências abaixo do limiar de domínio."
                    />
                    <Metric
                      label="Acessíveis"
                      value={(overviewTotals?.unlocked ?? 0).toLocaleString('pt-BR')}
                      note="Desbloqueados pelos pré-requisitos e ainda não dominados ou em andamento."
                    />
                    <Metric
                      label="Bloqueados"
                      value={(overviewTotals?.locked ?? 0).toLocaleString('pt-BR')}
                      note="Os pré-requisitos ainda não foram cumpridos. Bloqueio indica alcançabilidade, não julgamento de capacidade."
                    />
                    <Metric
                      label="XP total"
                      value={report.overview.xp_lifetime.toLocaleString('pt-BR')}
                      note="O total acumulado no registro. Não muda com o filtro de período."
                    />
                    <Metric
                      label="XP no período"
                      value={report.overview.xp_period.toLocaleString('pt-BR')}
                      note={`Registros de ${periodLabel.toLowerCase()}.`}
                    />
                    <Metric
                      label="Dias ativos"
                      value={report.overview.activity_days.toLocaleString('pt-BR')}
                      note="Dias com pelo menos uma resposta registrada no período. Dias sem registro não são contados como atividade zero."
                    />
                    <Metric
                      label="Respostas"
                      value={`${report.overview.correct.toLocaleString('pt-BR')}/${report.overview.questions.toLocaleString('pt-BR')}`}
                      note="Respostas corretas sobre o total de respostas registradas no período, em todas as atividades."
                    />
                  </div>

                  <h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-muted mt-8 mb-2">Progresso por domínio</h3>
                  {visibleDomains.length === 0 ? (
                    <p className="text-sm text-mathua-secondary">Nenhum domínio disponível para este filtro.</p>
                  ) : (
                    <div className="overflow-x-auto border border-[var(--border)] rounded-none">
                      <table className="w-full text-sm">
                        <thead>
                          <tr className="text-left font-mono text-[10px] uppercase tracking-wider text-mathua-muted border-b border-[var(--border)]">
                            <th className="px-3 py-2">Domínio</th>
                            <th className="px-3 py-2 text-right">Dominados</th>
                            <th className="px-3 py-2 text-right">Em andamento</th>
                            <th className="px-3 py-2 text-right">Acessíveis</th>
                            <th className="px-3 py-2 text-right">Conceitos</th>
                          </tr>
                        </thead>
                        <tbody>
                          {visibleDomains.map((d) => (
                            <tr key={d.id} className="border-b border-[var(--border)] last:border-0">
                              <td className="px-3 py-2">{domainLabel(d.id)}</td>
                              <td className="px-3 py-2 text-right tabular-nums">{d.masteredCount.toLocaleString('pt-BR')}</td>
                              <td className="px-3 py-2 text-right tabular-nums">{d.inProgressCount.toLocaleString('pt-BR')}</td>
                              <td className="px-3 py-2 text-right tabular-nums">{d.unlockedCount.toLocaleString('pt-BR')}</td>
                              <td className="px-3 py-2 text-right tabular-nums">{d.conceptCount.toLocaleString('pt-BR')}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}

                  <h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-muted mt-8 mb-2">Atividade de estudo</h3>
                  {activity.length === 0 ? (
                    <p className="text-sm text-mathua-secondary">
                      Nenhuma atividade registrada neste período. Isso indica ausência de registros, não prova de que não houve
                      aprendizado.
                    </p>
                  ) : (
                    <figure className="border border-[var(--border)] rounded-none p-4">
                      <figcaption className="text-xs text-mathua-secondary mb-3">
                        Respostas registradas por dia ativo. Mostrando os {activity.length} dias ativos mais recentes no
                        período, não um calendário contínuo.
                      </figcaption>
                      <div className="flex items-end gap-1 h-32" aria-hidden="true">
                        {activity.map((day) => (
                          <div
                            key={day.date}
                            className="flex-1 min-w-[3px] bg-[var(--accent-blue)]/60 rounded-none"
                            style={{ height: `${Math.max(4, (day.questions / maxQuestions) * 100)}%` }}
                            title={`${day.date}: ${day.questions} respostas, ${day.correct} corretas`}
                          />
                        ))}
                      </div>
                      <table className="sr-only">
                        <caption>Respostas por dia ativo</caption>
                        <thead>
                          <tr><th>Data</th><th>Respostas</th><th>Corretas</th></tr>
                        </thead>
                        <tbody>
                          {activity.map((day) => (
                            <tr key={day.date}><td>{day.date}</td><td>{day.questions}</td><td>{day.correct}</td></tr>
                          ))}
                        </tbody>
                      </table>
                    </figure>
                  )}

                  <div className="mt-8 border border-[var(--border)] rounded-none p-4">
                    <h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-muted">O que este relatório pode e não pode dizer</h3>
                    <ul className="mt-2 text-xs text-mathua-secondary space-y-1 list-disc pl-5">
                      {(report.limitations ?? []).map((item) => <li key={item}>{item}</li>)}
                    </ul>
                  </div>
                </div>

                <div
                  id="panel-mastery"
                  role="tabpanel"
                  aria-labelledby="tab-mastery"
                  data-report-panel
                  className={`pt-6 ${tab === 'mastery' ? '' : 'hidden'}`}
                >
                  <SectionHeader title="Domínio" />
                  <p className="text-sm text-mathua-secondary mb-4 max-w-3xl">
                    O estado abaixo vem das mesmas regras de elegibilidade e domínio que o restante do Mathua usa. Um conceito
                    só é considerado dominado quando seu progresso registrado indica isso, não por ter sido aberto,
                    desbloqueado ou avaliado no diagnóstico.
                  </p>
                  {mastery.length === 0 ? (
                    <p className="text-sm text-mathua-secondary">Nenhum conceito corresponde a este domínio.</p>
                  ) : (
                    <>
                      <div className="hidden md:block overflow-x-auto border border-[var(--border)] rounded-none">
                        <table className="w-full text-sm">
                          <thead>
                            <tr className="text-left font-mono text-[10px] uppercase tracking-wider text-mathua-muted border-b border-[var(--border)]">
                              <th className="px-3 py-2">Conceito</th>
                              <th className="px-3 py-2">Domínio</th>
                              <th className="px-3 py-2">Estado</th>
                              <th className="px-3 py-2 text-right">Domínio</th>
                              <th className="px-3 py-2">Evidências</th>
                            </tr>
                          </thead>
                          <tbody>
                            {mastery.slice(0, visibleMastery).map((row) => (
                              <tr key={row.concept_id} className="border-b border-[var(--border)] last:border-0 align-top">
                                <td className="px-3 py-2">
                                  <Link href={row.href} className="hover:underline underline-offset-4">{row.label}</Link>
                                  <div className="text-[11px] text-mathua-muted font-mono">{row.concept_id}</div>
                                </td>
                                <td className="px-3 py-2 text-mathua-secondary">{domainLabel(row.domain)}</td>
                                <td className="px-3 py-2">
                                  <span className={`inline-block px-2 py-0.5 rounded-none border text-[11px] ${stateTone(row)}`}>
                                    {stateLabel(row)}
                                  </span>
                                  {row.placement_seeded && (
                                    <div className="text-[11px] text-mathua-muted mt-1">Definido pelo diagnóstico</div>
                                  )}
                                </td>
                                <td className="px-3 py-2 text-right tabular-nums">{Math.round(row.mastery_pct * 100)}%</td>
                                <td className="px-3 py-2 text-xs text-mathua-secondary">
                                  <div>{row.mastered_at ? `Dominado em ${fmtDate(row.mastered_at)}` : 'Sem data de domínio registrada'}</div>
                                  <div>{row.attempts} tentativas, sequência {row.streak}</div>
                                  {row.next_review && <div>Revisão em {fmtDate(row.next_review)}</div>}
                                  {(row.prerequisite_gaps ?? []).length > 0 && (
                                    <div className="mt-1">
                                      Lacunas: {(row.prerequisite_gaps ?? []).map((g) => g.label).join(', ')}
                                    </div>
                                  )}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                      <div className="md:hidden space-y-3">
                        {mastery.slice(0, visibleMastery).map((row) => (
                          <div key={row.concept_id} className="border border-[var(--border)] rounded-none p-3">
                            <div className="flex items-start justify-between gap-3">
                              <Link href={row.href} className="font-medium hover:underline underline-offset-4">{row.label}</Link>
                              <span className={`shrink-0 px-2 py-0.5 rounded-none border text-[11px] ${stateTone(row)}`}>{stateLabel(row)}</span>
                            </div>
                            <div className="text-[11px] text-mathua-muted font-mono mt-0.5">{domainLabel(row.domain)} · {row.concept_id}</div>
                            <div className="text-xs text-mathua-secondary mt-2">
                              <div>{Math.round(row.mastery_pct * 100)}% de domínio · {row.attempts} tentativas · sequência {row.streak}</div>
                              <div>{row.mastered_at ? `Dominado em ${fmtDate(row.mastered_at)}` : 'Sem data de domínio registrada'}</div>
                              {row.next_review && <div>Revisão em {fmtDate(row.next_review)}</div>}
                              {(row.prerequisite_gaps ?? []).length > 0 && (
                                <div className="mt-1">Lacunas: {(row.prerequisite_gaps ?? []).map((g) => g.label).join(', ')}</div>
                              )}
                            </div>
                          </div>
                        ))}
                      </div>
                      {visibleMastery < mastery.length && (
                        <button
                          type="button"
                          onClick={() => setVisibleMastery((n) => n + 100)}
                          className="mt-4 h-8 px-3 font-mono text-[11px] uppercase tracking-wider border border-[var(--border)] rounded-none report-no-print"
                        >
                          Mostrar mais 100 ({mastery.length - visibleMastery} restantes)
                        </button>
                      )}
                    </>
                  )}
                </div>

                <div
                  id="panel-assessments"
                  role="tabpanel"
                  aria-labelledby="tab-assessments"
                  data-report-panel
                  className={`pt-6 ${tab === 'assessments' ? '' : 'hidden'}`}
                >
                  <SectionHeader title="Avaliações" />
                  <p className="text-sm text-mathua-secondary mb-4 max-w-3xl">
                    Quizzes e diagnóstico, conforme registrados. Um quiz não armazena pontuação por questão, portanto seu
                    estado vem da sessão registrada e da conclusão, em vez de uma porcentagem inventada.
                  </p>
                  {assessments.length === 0 ? (
                    <p className="text-sm text-mathua-secondary">Nenhuma avaliação foi registrada.</p>
                  ) : (
                    <div className="space-y-3">
                      {assessments.map((a: LearnerAssessment) => (
                        <div key={`${a.type}:${a.id}`} className="border border-[var(--border)] rounded-none p-4">
                          <div className="flex flex-wrap items-start justify-between gap-3">
                            <div className="min-w-0">
                              <div className="text-[11px] font-mono uppercase tracking-wider text-mathua-muted">{a.type === 'quiz' ? 'Verificação de domínio' : 'Diagnóstico'}</div>
                              <h3 className="font-medium">{a.title}</h3>
                            </div>
                            <span className="shrink-0 px-2 py-0.5 rounded-none border border-[var(--border)] text-[11px]">{a.status}</span>
                          </div>
                          <div className="text-xs text-mathua-secondary mt-2 space-y-1">
                            <div>
                              {a.completed_at ? `Concluído em ${fmtDateTime(a.completed_at)}` : a.started_at ? `Iniciado em ${fmtDateTime(a.started_at)}` : 'Horário não registrado'}
                            </div>
                            <div>
                              {a.questions} respostas, {a.correct} corretas
                              {typeof a.accuracy === 'number' ? ` (${Math.round(a.accuracy * 100)}%)` : ''}
                            </div>
                            {(a.findings ?? []).length > 0 && (
                              <div>Conceitos respondidos incorretamente: {(a.findings ?? []).map((f) => f.label).join(', ')}</div>
                            )}
                            {a.note && <div>{a.note}</div>}
                          </div>
                          {a.href && (
                            <Link href={a.href} className="inline-block mt-3 text-sm underline underline-offset-4">Abrir avaliação</Link>
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </div>

                <div
                  id="panel-history"
                  role="tabpanel"
                  aria-labelledby="tab-history"
                  data-report-panel
                  className={`pt-6 ${tab === 'history' ? '' : 'hidden'}`}
                >
                  <SectionHeader title="Histórico de estudo" />
                  <p className="text-sm text-mathua-secondary mb-4 max-w-3xl">
                    Respostas, transições de domínio, conclusões de quizzes e conclusão do diagnóstico. Esta lista é
                    paginada, da mais recente para a mais antiga, e contém apenas eventos armazenados pelo sistema.
                  </p>
                  {history.length === 0 ? (
                    <p className="text-sm text-mathua-secondary">Nada foi registrado ainda.</p>
                  ) : (
                    <ol className="border border-[var(--border)] rounded-none divide-y divide-[var(--border)]">
                      {history.map((event) => (
                        <li key={`${event.kind}:${event.id}`} className="p-3 flex flex-wrap items-start justify-between gap-2">
                          <div className="min-w-0">
                            <div className="text-sm">
                              {event.href ? <Link href={event.href} className="hover:underline underline-offset-4">{event.title}</Link> : event.title}
                            </div>
                            <div className="text-[11px] text-mathua-muted font-mono uppercase tracking-wider">{event.kind}{event.source ? ` · ${event.source}` : ''}</div>
                            {event.detail && <div className="text-xs text-mathua-secondary mt-0.5">{event.detail}</div>}
                          </div>
                          <div className="text-right text-xs text-mathua-secondary shrink-0">
                            <div>{fmtDateTime(event.at)}</div>
                            {typeof event.xp === 'number' && event.xp !== 0 && <div>{event.xp > 0 ? '+' : ''}{event.xp} XP</div>}
                          </div>
                        </li>
                      ))}
                    </ol>
                  )}
                  {history.length < historyTotal && (
                    <button
                      type="button"
                      onClick={() => void loadMoreHistory()}
                      disabled={historyLoading}
                      className="mt-4 h-8 px-3 font-mono text-[11px] uppercase tracking-wider border border-[var(--border)] rounded-none disabled:opacity-50 report-no-print"
                    >
                      {historyLoading ? 'Carregando' : `Carregar mais (${historyTotal - history.length} restantes)`}
                    </button>
                  )}
                </div>
              </>
            )}
          </section>
        </div>
      </main>
      <Footer />
    </AppShell>
  )
}
