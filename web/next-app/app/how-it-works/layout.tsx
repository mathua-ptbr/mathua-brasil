import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Como o Mathua Brasil funciona · Grafo de conceitos, agendador e pontuação',
  description: 'Explicação técnica do grafo de conceitos, modelo do estudante, algoritmo diagnóstico, seleção de tarefas e sistema de pontuação.',
}

export default function HowItWorksLayout({ children }: { children: React.ReactNode }) {
  return children
}
