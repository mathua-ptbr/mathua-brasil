import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Eficácia · Documentação Mathua',
  description: 'Como o Mathua mede a aprendizagem: instrumentação de primeira e segunda passagem, retenção e a figura de evidência.',
}

export default function EfficacyLayout({ children }: { children: React.ReactNode }) {
  return children
}
