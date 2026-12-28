import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Avaliação diagnóstica \u00b7 Mathua',
  description: 'Sessão de Teste Adaptativo Computadorizado que identifica sua posição no grafo de conceitos.',
}

export default function DiagnoseLayout({ children }: { children: React.ReactNode }) {
  return children
}
