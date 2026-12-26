import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Classificação \u00b7 Mathua',
  description: 'Classificação semanal no Mathua · pratique, evolua e suba nas ligas.',
}

export default function LeaderboardLayout({ children }: { children: React.ReactNode }) {
  return children
}
