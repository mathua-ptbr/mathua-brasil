import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Primeiros passos \u00b7 Mathua',
  description: 'Escolha o que deseja aprender e deixe o Mathua montar um plano de estudos personalizado.',
}

export default function OnboardLayout({ children }: { children: React.ReactNode }) {
  return children
}
