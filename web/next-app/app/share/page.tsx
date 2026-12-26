'use client'

import { useEffect, useState, Suspense } from 'react'
import { useSearchParams } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import ProfileStats from '../../components/ProfileStats'
import ActivityHeatmap from '../../components/ActivityHeatmap'
import DomainTable from '../../components/DomainTable'
import { concepts } from '../../lib/conceptData'
import { buildDomainRows } from '../../lib/domainRows'
import AttemptList from '../../components/AttemptList'
import { getShareReport, type ShareReport } from '../../lib/api'

function ShareContent() {
  const searchParams = useSearchParams()
  const token = searchParams.get('token') || ''
  const [report, setReport] = useState<ShareReport | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!token) {
      setError('Token de compartilhamento ausente.')
      return
    }
    getShareReport(token)
      .then(r => r ? setReport(r) : setError('Este link de compartilhamento é inválido ou foi desativado.'))
      .catch(() => setError('Não foi possível carregar o relatório compartilhado.'))
  }, [token])

  if (error) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <p className="text-mathua-muted text-sm">{error}</p>
          {!token && (
            <p className="text-mathua-muted text-xs font-mono mt-2">Peça ao estudante para ativar o compartilhamento em Configurações → Compartilhar com responsável / professor.</p>
          )}
          <Link href="/" className="text-mathua-blue text-sm hover:underline mt-4 inline-block">
            ← Voltar ao início
          </Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (!report) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <Loading label="CARREGANDO RELATÓRIO" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <SectionHeader label="Relatório somente leitura" title={`Progresso de ${report.name}`} />
          <p className="text-mathua-muted text-xs font-mono text-center mt-3">
            Compartilhado pelo estudante para acompanhamento de responsável / professor
          </p>

          <div className="mx-auto w-full max-w-[820px] min-w-0 px-0 sm:px-4 py-8 overflow-hidden">
            <ProfileStats name={report.name} scores={report.scores} />

            <section className="mt-8 flex min-w-0 flex-col items-stretch">
              <h2 className="font-serif text-[1.05rem] font-normal text-mathua-primary mb-4 w-full">
                Atividade
              </h2>
              <div className="w-full max-w-full min-w-0 flex justify-center overflow-hidden">
                <div className="w-full max-w-full min-w-0">
                  <ActivityHeatmap data={report.activity} />
                </div>
              </div>
            </section>

            <section className="mt-8 min-w-0">
              {/* No links and no expand: this is a shared read-only snapshot, so /learn is not
                  the viewer's to be sent to and there is nothing behind a concept here. */}
              <DomainTable rows={buildDomainRows(concepts, report.progress)} links={false} />
            </section>

            {(report.attempts?.length ?? 0) > 0 && (
              <section className="mt-8 min-w-0">
                <h2 className="font-serif text-[1.05rem] font-normal text-mathua-primary mb-4 w-full">
                  Cartão de progresso
                </h2>
                <AttemptList attempts={(report.attempts ?? []).slice(0, 100)} />
                {(report.attempts ?? []).length > 100 && (
                  <p className="font-mono text-[11px] text-mathua-muted mt-3 text-center">
                    Mostrando as 100 mais recentes de {(report.attempts ?? []).length}
                  </p>
                )}
              </section>
            )}
          </div>
        </section>
      </div>

      <Footer />
    </AppShell>
  )
}

export default function SharePage() {
  return (
    <Suspense fallback={
      <AppShell><div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0"><Loading label="CARREGANDO RELATÓRIO" /></div></AppShell>
    }>
      <ShareContent />
    </Suspense>
  )
}
