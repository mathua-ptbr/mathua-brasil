'use client'

import { Component, useEffect, useMemo, useState, type ReactNode } from 'react'
import dynamic from 'next/dynamic'
import FigureFrame from '../FigureFrame'
import { Slider, Toggle } from '../Controls'
import { solid3dSchema } from '../schemas'
import { lateralArea, radius, volume } from '../math/solid'
import { fmt } from '../format'
import type { TemplateProps } from '../types'

// The renderers are separate chunks on purpose: the Three.js scene is roughly
// 120 KB gzipped and a lesson without a 3D step must not pay for it. The
// dispatcher below decides which one to load, and never loads both.
const SolidWebGL = dynamic(() => import('./solid/SolidWebGL'), { ssr: false })
const SolidWireframe = dynamic(() => import('./solid/SolidWireframe'), { ssr: false })

/** Exported so the choice can be tested without a browser. */
export function pickRenderer(webgl: boolean, forceFallback = false): 'webgl' | 'wireframe' {
  return webgl && !forceFallback ? 'webgl' : 'wireframe'
}

class RendererBoundary extends Component<{ fallback: ReactNode; children: ReactNode }, { failed: boolean }> {
  state = { failed: false }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children
  }
}

export default function Solid3D({ params, title, caption }: TemplateProps) {
  const defaults = useMemo(() => solid3dSchema.parse(params), [params])
  const [theta, setTheta] = useState(0.6)
  const [phi, setPhi] = useState(0.35)
  const [cut, setCut] = useState(defaults.cut)
  const [showCut, setShowCut] = useState(defaults.showCut)
  const [webgl, setWebgl] = useState<boolean | null>(null)

  // Capability is checked after mount: reading it during render would make the
  // server and client disagree about which renderer to draw.
  useEffect(() => {
    let supported = false
    try {
      const canvas = document.createElement('canvas')
      supported = Boolean(canvas.getContext('webgl2') ?? canvas.getContext('webgl'))
    } catch {
      supported = false
    }
    setWebgl(supported)
  }, [])

  const reset = () => {
    setTheta(0.6)
    setPhi(0.35)
    setCut(defaults.cut)
    setShowCut(defaults.showCut)
  }

  const orbit = (dTheta: number, dPhi: number) => {
    setTheta((value) => value + dTheta)
    setPhi((value) => Math.max(-1.2, Math.min(1.2, value + dPhi)))
  }

  const view = { theta, phi, cut, showCut, onOrbit: orbit }
  const wireframe = <SolidWireframe {...view} />
  const choice = webgl === null ? null : pickRenderer(webgl)

  return (
    <FigureFrame
      title={title ?? 'Um sólido de revolução, cortado em qualquer lugar'}
      hint="Arraste para girar o sólido, ou use os controles deslizantes de ângulo. Mova o corte para ler o disco que ele forma."
      caption={
        caption ??
        'O corpo é a superfície de revolução de r(x) = 1 + 0.35 sen(1.6x) em torno do eixo x. O disco verde-azulado é a seção transversal no corte, e o volume é a integral de sua área.'
      }
      onReset={reset}
      readout={[
        { label: 'r(corte)', value: fmt(radius(cut), 3) },
        { label: 'seção transversal', value: fmt(Math.PI * radius(cut) ** 2, 3) },
        { label: 'volume', value: fmt(volume(), 3) },
        { label: 'área lateral', value: fmt(lateralArea(), 3) },
        { label: 'corte', value: fmt(cut, 2) },
        { label: 'renderizador', value: choice ?? 'verificando' },
      ]}
    >
      <div className="rounded-none border border-mathua-border bg-mathua-bg" style={{ minHeight: 320 }}>
        {choice === null ? (
          <div className="h-[320px] w-full bg-mathua-surface" aria-hidden="true" />
        ) : choice === 'webgl' ? (
          <RendererBoundary fallback={wireframe}>
            <SolidWebGL {...view} />
          </RendererBoundary>
        ) : (
          wireframe
        )}
      </div>

      <div className="mt-3 space-y-2">
        <Slider label="giro" value={Math.round((theta * 180) / Math.PI)} min={-180} max={180} step={1} onChange={(v) => setTheta((v * Math.PI) / 180)} suffix="°" />
        <Slider label="inclinação" value={Math.round((phi * 180) / Math.PI)} min={-60} max={60} step={1} onChange={(v) => setPhi((v * Math.PI) / 180)} suffix="°" />
        <Slider label="corte" value={cut} min={0} max={4} step={0.05} onChange={setCut} />
        <Toggle label="Mostrar a seção transversal" checked={showCut} onChange={setShowCut} />
      </div>
    </FigureFrame>
  )
}
