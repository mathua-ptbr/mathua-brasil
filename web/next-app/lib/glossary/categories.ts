import type { GlossaryCategoryId } from './types'

export interface GlossaryCategory {
  id: GlossaryCategoryId
  label: string
  description: string
}

/** As nove categorias da especificação (A-I), em ordem de apresentação. */
export const GLOSSARY_CATEGORIES: GlossaryCategory[] = [
  {
    id: 'greek',
    label: 'Letras gregas',
    description: 'As 24 letras gregas, suas formas e usos matemáticos comuns. Os significados variam conforme o contexto.',
  },
  {
    id: 'arithmetic',
    label: 'Aritmética',
    description: 'Operações elementares, comparação, frações, potências, raízes e notação básica.',
  },
  {
    id: 'algebra',
    label: 'Álgebra e funções',
    description: 'Variáveis, equações, funções, exponenciais, logaritmos, somas e sequências.',
  },
  {
    id: 'logic-sets',
    label: 'Conjuntos, lógica e demonstrações',
    description: 'Notação de conjuntos, quantificadores, conectivos lógicos e linguagem de demonstração.',
  },
  {
    id: 'geometry-trig',
    label: 'Geometria e trigonometria',
    description: 'Ângulos, figuras, congruência, coordenadas e funções trigonométricas.',
  },
  {
    id: 'calculus',
    label: 'Cálculo e análise',
    description: 'Limites, derivadas, integrais, séries e linguagem épsilon-delta.',
  },
  {
    id: 'linear-discrete',
    label: 'Álgebra linear e matemática discreta',
    description: 'Vetores, matrizes, autovalores, combinatória, grafos e aritmética modular.',
  },
  {
    id: 'probability',
    label: 'Probabilidade e estatística',
    description: 'Eventos, variáveis aleatórias, esperança, distribuições e inferência.',
  },
  {
    id: 'advanced',
    label: 'Teoria dos números e matemática avançada',
    description: 'Conjuntos numéricos, números complexos, álgebra abstrata, topologia e transformadas.',
  },
]

export const categoryLabel = (id: GlossaryCategoryId): string =>
  GLOSSARY_CATEGORIES.find(c => c.id === id)?.label ?? id
