import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Glossário matemático | Mathua',
  description:
    'Referência pesquisável de símbolos matemáticos, letras gregas, notação e terminologia, da aritmética à matemática universitária.',
}

export default function GlossaryLayout({ children }: { children: React.ReactNode }) {
  return children
}
