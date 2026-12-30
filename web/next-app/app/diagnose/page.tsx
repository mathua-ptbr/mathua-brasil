'use client'

import dynamic from 'next/dynamic'
import { useTheme } from '../../hooks/useTheme'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'

const DiagnosticFlow = dynamic(() => import('../../components/DiagnosticFlow'), {
  ssr: false,
  loading: () => (
    <div style={{
      height: 420, border: '0.5px solid var(--border)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      color: 'var(--text-muted)', fontFamily: "var(--font-jetbrains-mono), 'JetBrains Mono', monospace", fontSize: '13px',
    }}>
      <Loading label="CARREGANDO DIAGNÓSTICO" />
    </div>
  ),
})

export default function DiagnosePage() {
  const { mounted } = useTheme()

  if (!mounted) return <div style={{ background: 'var(--bg)', minHeight: '100vh' }} />

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
      <section className="pt-8 min-w-0 overflow-hidden">
        <span className="flex mb-4">
          <Link href="/" className="text-mathua-secondary text-sm hover:text-mathua-blue">
            ← Voltar
          </Link>
        </span>

        <SectionHeader label="Teste diagnóstico" title="Encontre seu ponto de partida" />

        <p className="text-mathua-secondary text-sm leading-relaxed text-center max-w-[600px] mx-auto mt-4">
          Um teste diagnóstico que identifica sua posição no grafo de conceitos
          usando o menor número possível de questões.
        </p>
      </section>


      {/* How it works */}
      <section className="py-20 max-sm:py-12">
        <SectionHeader label="Método" title="Como o diagnóstico funciona" />

        <div className="flex justify-center mt-8">
          <DiagnosticFlow />
        </div>

        <ul className="max-w-[600px] mx-auto mt-8 space-y-3 list-none">
           {[
             'O grafo de conceitos é ordenado topologicamente: o diagnóstico começa no ponto intermediário.',
             'Cada conceito é avaliado com múltiplas questões de dificuldade variada para obter uma estimativa confiável.',
             'Respostas corretas dentro do limite de tempo avançam a avaliação para conceitos mais difíceis.',
             'Respostas incorretas ou lentas recuam em direção aos conteúdos de base.',
             'O diagnóstico registra uma estimativa de domínio para cada conceito percorrido.',
           ].map((step) => (
            <li
              key={step}
              className="text-mathua-secondary text-[0.95rem] leading-[1.7] pl-9 relative before:content-[counter(step)] before:absolute before:left-0 before:text-mathua-blue before:font-mono before:text-[13px]"
              style={{ counterIncrement: 'step-counter 1' }}
            >
              {step}
            </li>
          ))}
        </ul>
        <style>{`ul { counter-reset: step-counter; }`}</style>
      </section>


      {/* Actions */}
      <section className="py-20 max-sm:py-12 text-center">
        <SectionHeader label="Pronto" title="Inicie seu diagnóstico" />

        <p className="text-mathua-secondary text-sm leading-relaxed max-w-[500px] mx-auto mt-4 mb-8">
          Você pode refazer o teste diagnóstico a qualquer momento: refazê-lo nunca
          apaga seu progresso, e o Mathua mantém sempre a estimativa mais otimista.
        </p>

        <div className="flex gap-3 justify-center max-sm:flex-col max-sm:items-center min-w-0">
          <Link
            href="/onboard"
            className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-10 min-h-[36px] px-6 text-[13px] font-medium transition-colors flex items-center justify-center w-full sm:w-auto max-w-[280px]"
          >
            Iniciar teste diagnóstico
          </Link>
          <Link
            href="/docs/system-design#cat-diagnostic"
            className="border border-mathua-border-strong text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-10 min-h-[36px] px-6 text-[13px] font-medium transition-colors flex items-center justify-center w-full sm:w-auto max-w-[280px]"
          >
            Ler o algoritmo completo
          </Link>
        </div>
      </section>

    </div>

    <Footer />
    </AppShell>
  )
}
