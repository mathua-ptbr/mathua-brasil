import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Arquitetura · Documentação Mathua',
  description: 'Como o motor, o agendador, os geradores, os avaliadores e a camada de armazenamento formam um único binário Go.',
}

export default function ArchitectureLayout({ children }: { children: React.ReactNode }) {
  return children
}
