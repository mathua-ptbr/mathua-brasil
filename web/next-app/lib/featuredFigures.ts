import type { VisualSpec } from '@/components/visual/types'

// Três figuras interativas de Ensino Fundamental e Médio exibidas na página
// inicial e em /announcements ("Em números").
export const FEATURED_FIGURES: VisualSpec[] = [
  {
    type: 'trig.unitcircle',
    title: 'O círculo unitário e a onda senoidal',
    caption: 'Gire o ângulo e a altura do ponto é o seno. A onda ao lado é essa mesma altura, desenrolada.',
    params: { angle: 45, showSin: true, showCos: true },
  },
  {
    type: 'arith.line',
    title: 'Porcentagem é parte de um todo',
    caption: 'Altere a porcentagem ou a base e veja na barra e na leitura quanto o valor aumenta ou diminui.',
    params: { mode: 'percent', percent: 25, base: 80 },
  },
  {
    type: 'frac.line',
    title: 'A mesma quantidade, de duas formas',
    caption: 'Compare duas frações na reta numérica e em barras do mesmo tamanho para ver equivalência e soma.',
    params: { numerator: 3, denominator: 4, otherNumerator: 1, otherDenominator: 2 },
  },
]
