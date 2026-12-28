import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Metas \u00b7 Mathua',
  description: 'Defina metas de estudo e faça um diagnóstico para montar um plano personalizado.',
}

export default function GoalsLayout({ children }: { children: React.ReactNode }) {
  return children
}
