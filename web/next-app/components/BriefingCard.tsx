'use client'

export interface BriefingItem {
  title: string
  detail: string
}

// Pre-test expectations, MA-grounded: diagnostics run 25–45 adaptive
// questions (~30–45 min per engine bounds), quizzes are closed-book with a
// slow-answer threshold. Stated once up front so the test stays distraction-free.
export const DIAGNOSTIC_BRIEFING: BriefingItem[] = [
  {
    title: '25–45 questões · cerca de 30–45 minutos',
    detail: 'O teste se adapta a você. Respostas claras significam menos questões.',
  },
  {
    title: 'Responda com o que você sabe, sem pesquisar',
    detail: 'Respostas honestas colocam você no ponto de partida certo. Respostas pesquisadas colocam você no lugar errado.',
  },
  {
    title: 'A velocidade conta',
    detail: 'Respostas certas e rápidas mostram domínio e encurtam o teste.',
  },
  {
    title: 'Pause quando quiser',
    detail: 'Saia e retome de onde parou.',
  },
]

export const QUIZ_BRIEFING: BriefingItem[] = [
  {
    title: 'Até 5 questões · sem consulta',
    detail: 'Não há cronômetro visível. Mesmo respostas lentas são corrigidas. Mantenha livros e anotações fechados.',
  },
  {
    title: 'Cobre o que você ainda está aprendendo',
    detail: 'As questões vêm de conceitos que você já estudou, mas ainda não dominou.',
  },
  {
    title: 'Uma resposta errada aponta para o conceito',
    detail: 'O feedback fica curto durante a verificação. Os conceitos que valem revisão aparecem no final e abrem em Aprender com a explicação completa.',
  },
  {
    title: 'XP por cada acerto · refaça quando estiver disponível',
    detail: 'Uma nova tentativa abre assim que você ganhar XP suficiente para a próxima verificação.',
  },
]

export const REVIEW_BRIEFING: BriefingItem[] = [
  {
    title: 'Apenas o que está pendente de revisão',
    detail: 'As questões vêm de conceitos que estão começando a ser esquecidos.',
  },
  {
    title: 'Responda com o que você lembra, sem pesquisar',
    detail: 'Respostas honestas recalibram sua próxima data de revisão.',
  },
  {
    title: 'A velocidade conta',
    detail: 'Respostas certas e rápidas mostram que o conteúdo está consolidado.',
  },
  {
    title: 'XP por cada acerto',
    detail: 'As revisões registram progresso e XP como na prática.',
  },
]

export default function BriefingCard({ eyebrow, items }: { eyebrow: string; items: BriefingItem[] }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4 text-left">
      <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted mb-3">
        {eyebrow}
      </p>
      <ul className="space-y-3">
        {items.map(item => (
          <li key={item.title} className="min-w-0">
            <p className="font-mono text-xs text-mathua-primary">{item.title}</p>
            <p className="font-mono text-[11px] text-mathua-muted mt-0.5 break-words [overflow-wrap:anywhere]">
              {item.detail}
            </p>
          </li>
        ))}
      </ul>
    </div>
  )
}
