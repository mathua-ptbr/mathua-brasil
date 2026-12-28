import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Grafo de conhecimento \u00b7 Mathua',
  description: 'Explore o mapa de conceitos do Mathua · acompanhe seu progresso em todo o currículo.',
}

export default function GraphLayout({ children }: { children: React.ReactNode }) {
  return children
}
