import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Entrar \u00b7 Mathua',
  description: 'Entre ou crie uma conta para acompanhar seu progresso no mapa de conceitos.',
}

export default function LoginLayout({ children }: { children: React.ReactNode }) {
  return children
}
