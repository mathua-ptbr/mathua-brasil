'use client'

import { useState, useEffect, useCallback } from 'react'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import AttemptList from '../../components/AttemptList'
import { getAttempts, type AttemptRecord } from '../../lib/api'

const PAGE_SIZE = 50

const SOURCES = ['all', 'diagnostic', 'quiz', 'practice', 'review'] as const

const SOURCE_LABELS: Record<(typeof SOURCES)[number], string> = {
  all: 'Todos',
  diagnostic: 'Diagnóstico',
  quiz: 'Quiz',
  practice: 'Prática',
  review: 'Revisão',
}

export default function HistoryPage() {
  const [incorrectOnly, setIncorrectOnly] = useState(true)
  const [source, setSource] = useState<(typeof SOURCES)[number]>('all')
  const [attempts, setAttempts] = useState<AttemptRecord[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(async (offset: number, append: boolean) => {
    if (append) setLoadingMore(true)
    else setLoading(true)
    setError('')
    try {
      const res = await getAttempts({
        source: source === 'all' ? undefined : source,
        incorrect_only: incorrectOnly || undefined,
        limit: PAGE_SIZE,
        offset: offset || undefined,
      })
      setTotal(res.total)
      setAttempts(prev => (append ? [...prev, ...res.attempts] : res.attempts))
    } catch {
      setError('Não foi possível carregar seu histórico. Entre para ver as respostas vinculadas à sua conta.')
    } finally {
      setLoading(false)
      setLoadingMore(false)
    }
  }, [source, incorrectOnly])

  useEffect(() => {
    void load(0, false)
  }, [load])

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <span className="flex mb-4">
            <Link href="/profile" className="text-mathua-secondary text-sm hover:text-mathua-primary">
              ← Voltar
            </Link>
          </span>
          <SectionHeader label="Histórico" title="Todas as questões que você respondeu" />
          <p className="text-mathua-secondary text-sm text-center max-w-[600px] mx-auto mt-2 mb-6 px-2">
            Cada questão que você respondeu, com sua resposta ao lado da correta e a resolução comentada. Filtre pelas que você errou para ver o que vale revisar.
          </p>

          <div className="max-w-2xl mx-auto min-w-0">
            <div className="flex gap-2 flex-wrap mb-2">
              {(['incorrect', 'all'] as const).map(m => {
                const active = (m === 'incorrect') === incorrectOnly
                return (
                  <button
                    key={m}
                    type="button"
                    onClick={() => setIncorrectOnly(m === 'incorrect')}
                    className={`px-3 h-8 font-mono text-[11px] uppercase tracking-wider border transition-colors ${
                      active
                        ? 'border-mathua-blue text-mathua-blue'
                        : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
                    }`}
                  >
                    {m === 'incorrect' ? 'Erradas' : 'Todas'}
                  </button>
                )
              })}
            </div>
            <div className="flex gap-2 flex-wrap mb-6 items-center">
              <span className="font-mono text-[10px] text-mathua-muted uppercase tracking-wider">Origem:</span>
              {SOURCES.map(s => (
                <button
                  key={s}
                  type="button"
                  onClick={() => setSource(s)}
                  className={`px-3 h-8 font-mono text-[11px] uppercase tracking-wider border transition-colors ${
                    source === s
                      ? 'border-mathua-blue text-mathua-blue'
                      : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
                  }`}
                >
                  {SOURCE_LABELS[s]}
                </button>
              ))}
            </div>

            {loading ? (
              <div className="text-center py-8">
                <Loading label="CARREGANDO HISTÓRICO" />
              </div>
            ) : error ? (
              <div className="text-center py-8">
                <p className="text-mathua-muted text-sm">{error}</p>
                <Link href="/login" className="text-mathua-blue text-sm hover:underline mt-4 inline-block">
                  Entrar →
                </Link>
              </div>
            ) : (
              <>
                <p className="font-mono text-[11px] text-mathua-muted mb-3">
                  Mostrando {attempts.length} de {total}
                </p>
                <AttemptList attempts={attempts} />
                {attempts.length < total && (
                  <div className="text-center mt-6">
                    <button
                      type="button"
                      onClick={() => { void load(attempts.length, true) }}
                      disabled={loadingMore}
                      className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 h-11 font-mono text-xs disabled:opacity-50"
                    >
                      {loadingMore ? 'Carregando…' : 'Carregar mais'}
                    </button>
                  </div>
                )}
              </>
            )}
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
