import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { sinusoidSchema } from '../components/visual/schemas'
import { sinusoid, sinusoidValue } from '../components/visual/math/sinusoid'

const REPO_ROOT = join(__dirname, '../../..')
const readJson = (path: string): unknown => JSON.parse(readFileSync(join(REPO_ROOT, path), 'utf8'))
const shard = (id: string) => readJson(join('data', 'lessons', 'kp', `${id}.json`)) as Step[]

interface Step {
  label?: string
  visual?: {
    type: string
    title?: string
    caption?: string
    params?: Record<string, unknown>
    predict?: { question: string; options: string[]; answer: number; explain: string }
  }
}

const ids = [
  'trig.graph.sin',
  'trig.graph.cos',
  'trig.graph.amplitude',
  'trig.graph.period',
  'trig.graph.frequency',
  'trig.graph.phase_shift',
  'trig.graph.transformations',
  'trig.graph.sinusoidal_model',
  'trig.graph.harmonic_motion',
  'precalc.trig.graphs',
]

const attached = (id: string) => {
  const step = shard(id).find((item) => item.visual)
  if (!step?.visual) throw new Error(`${id} has no attached visual`)
  return step
}
const waveOf = (id: string) => sinusoid(sinusoidSchema.parse(attached(id).visual!.params))

describe('sinusoid shards agree with the wave engine', () => {
  it('attaches trig.sinusoid to step one only in ten lessons', () => {
    for (const id of ids) {
      const steps = shard(id)
      expect(steps[0].visual?.type).toBe('trig.sinusoid')
      expect(steps.filter((step) => step.visual)).toHaveLength(1)
    }
  })

  it('parses every attached param set and gives finite geometry', () => {
    for (const id of ids) {
      const params = sinusoidSchema.parse(attached(id).visual!.params)
      const wave = sinusoid(params)
      expect(Number.isFinite(wave.peak)).toBe(true)
      expect(Number.isFinite(wave.period)).toBe(true)
      expect(Number.isFinite(wave.max)).toBe(true)
      expect(Number.isFinite(wave.min)).toBe(true)
      expect(Number.isFinite(sinusoidValue(wave, 0.7))).toBe(true)
    }
  })

  it('derives the amplitude, period, shift and midline each lesson claims', () => {
    const sine = waveOf('trig.graph.sin')
    expect(sine.peak).toBeCloseTo(1, 12)
    expect(sinusoidValue(sine, Math.PI / 2)).toBeCloseTo(1, 12)

    const cosine = waveOf('trig.graph.cos')
    expect(cosine.form).toBe('cos')
    expect(sinusoidValue(cosine, 0)).toBeCloseTo(1, 12)

    const amplitude = waveOf('trig.graph.amplitude')
    expect(amplitude.peak).toBeCloseTo(3, 12)
    expect(amplitude.midline).toBeCloseTo(1, 12)
    expect(amplitude.max).toBeCloseTo(4, 12)
    expect(amplitude.min).toBeCloseTo(-2, 12)

    expect(waveOf('trig.graph.period').period).toBeCloseTo(Math.PI, 12)
    expect(waveOf('trig.graph.frequency').frequency).toBeCloseTo(3, 12)

    const phase = waveOf('trig.graph.phase_shift')
    expect(phase.phase).toBeCloseTo(Math.PI / 2, 12)
    expect(sinusoidValue(phase, Math.PI / 2)).toBeCloseTo(0, 12)

    const all = waveOf('trig.graph.transformations')
    expect(all.peak).toBeCloseTo(2, 12)
    expect(all.period).toBeCloseTo(Math.PI, 12)
    expect(all.phase).toBeCloseTo(Math.PI / 2, 12)
    expect(all.midline).toBeCloseTo(1, 12)
    expect(all.max).toBeCloseTo(3, 12)

    const model = waveOf('trig.graph.sinusoidal_model')
    expect(model.midline).toBeCloseTo(6, 12)
    expect(model.peak).toBeCloseTo(3, 12)
    expect(model.max).toBeCloseTo(9, 12)
    expect(model.min).toBeCloseTo(3, 12)

    const harmonic = waveOf('trig.graph.harmonic_motion')
    expect(harmonic.form).toBe('cos')
    expect(harmonic.period).toBeCloseTo(Math.PI, 12)

    const precalc = waveOf('precalc.trig.graphs')
    expect(precalc.peak).toBeCloseTo(2, 12)
    expect(precalc.period).toBeCloseTo((2 * Math.PI) / 3, 12)
    expect(precalc.phase).toBeCloseTo(-Math.PI / 4, 12)
    expect(precalc.midline).toBeCloseTo(-1, 12)
  })

  it('keeps every prediction, answer and explanation tied to the drawn wave', () => {
    const expected: Record<string, { question: string; options: string[]; answer: number; explain: string }> = {
      'trig.graph.sin': {
        question: 'Para y = sen x, qual é o valor de y em x = π/2?',
        options: ['1', '0', '−1'],
        answer: 0,
        explain: 'Um quarto de volta é π/2. Nesse ângulo, o ponto no círculo trigonométrico é (0, 1), então a altura e, portanto, sen(π/2) é 1.',
      },
      'trig.graph.cos': {
        question: 'Para y = cos x, qual é o valor de y em x = 0?',
        options: ['0', '1', '−1'],
        answer: 1,
        explain: 'No ângulo 0 o ponto do círculo trigonométrico é (1, 0), então a coordenada x e cos 0 são 1.',
      },
      'trig.graph.amplitude': {
        question: 'Para y = 3 sin x + 1, quais são a linha média e a amplitude?',
        options: ['Linha média 1, amplitude 3', 'Linha média 3, amplitude 1', 'Linha média 0, amplitude 4'],
        answer: 0,
        explain: 'A constante somada 1 desloca a linha média para y = 1. O coeficiente 3 dá um pico 3 unidades acima dessa linha média, então a amplitude é 3 e os valores vão de −2 a 4.',
      },
      'trig.graph.period': {
        question: 'Para y = sin(2x), qual é o período?',
        options: ['4π', 'π', '2π'],
        answer: 1,
        explain: 'O período é 2π dividido por |B|. Com B = 2, o período é 2π/2 = π, então a onda se repete duas vezes mais rápido que sin x.',
      },
      'trig.graph.frequency': {
        question: 'Quantos ciclos completos y = sin(3x) completa em 0 ≤ x ≤ 2π?',
        options: ['3', '1/3', '6'],
        answer: 0,
        explain: 'Um ciclo leva 2π/3, e três deles cabem em 2π. O coeficiente 3 multiplica o número de ciclos, não o período diretamente.',
      },
      'trig.graph.phase_shift': {
        question: 'Como y = sin(x − π/2) desloca o gráfico de y = sin x?',
        options: ['Para a direita em π/2', 'Para a esquerda em π/2', 'Para cima em π/2'],
        answer: 0,
        explain: 'A expressão interna é zero quando x = π/2, então o ciclo começa aí. Uma subtração dentro da função desloca o gráfico para a direita em π/2.',
      },
      'trig.graph.transformations': {
        question: 'Para y = 2 sin(2(x − π/2)) + 1, qual descrição está correta?',
        options: ['Amplitude 1, período 2π, deslocamento para a esquerda π/2', 'Amplitude 2, período 2π, deslocamento para a direita 1', 'Amplitude 2, período π, deslocamento para a direita π/2'],
        answer: 2,
        explain: 'O coeficiente externo 2 é a amplitude. O coeficiente interno 2 faz o período ser 2π/2 = π. Subtrair π/2 dentro desloca o gráfico para a direita em π/2, e o +1 externo move a linha média.',
      },
      'trig.graph.sinusoidal_model': {
        question: 'Uma onda senoidal vai de um mínimo de 3 a um máximo de 9. Quais são a sua linha média e a sua amplitude?',
        options: ['Linha média 6, amplitude 3', 'Linha média 3, amplitude 6', 'Linha média 12, amplitude 3'],
        answer: 0,
        explain: 'A linha média é a média entre o máximo e o mínimo: (9 + 3)/2 = 6. A amplitude é metade da distância entre eles: (9 − 3)/2 = 3.',
      },
      'trig.graph.harmonic_motion': {
        question: 'Para d = 2 cos(2t), qual é o período?',
        options: ['π/2', 'π', '2π'],
        answer: 1,
        explain: 'O período é 2π dividido pela frequência angular. Com ω = 2 o período é 2π/2 = π, então o movimento se repete a cada π unidades de tempo.',
      },
      'precalc.trig.graphs': {
        question: 'Para y = 2 sin(3(x + π/4)) − 1, qual é o deslocamento de fase?',
        options: ['π/4 para a esquerda', 'π/4 para a direita', 'π/12 para a esquerda'],
        answer: 0,
        explain: 'O interior é 3(x + π/4), que é 3(x − (−π/4)). O deslocamento de fase é C = −π/4, então o gráfico se move π/4 para a esquerda; o 3 altera o período, não o tamanho do deslocamento.',
      },
    }

    for (const id of ids) {
      const predict = attached(id).visual!.predict!
      expect(predict).toEqual(expected[id])
      expect(predict.answer).toBeGreaterThanOrEqual(0)
      expect(predict.answer).toBeLessThan(predict.options.length)
    }
  })

  it('keeps the coverage ledger at 31 topics and records the new template as supplementary', () => {
    const coverage = readJson('data/visualizations/coverage.json') as {
      topics: unknown[]
      supplementary: Array<{ id: string; reason: string }>
    }
    expect(coverage.topics).toHaveLength(31)
    const entry = coverage.supplementary.find((item) => item.id === 'trig.sinusoid')
    expect(entry).toBeTruthy()
    expect(entry!.reason).toContain('amplitude')
    expect(entry!.reason).toContain('unit-circle')
  })
})
