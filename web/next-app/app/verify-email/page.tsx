'use client'

import { Suspense, useEffect, useState } from 'react'
import { useSearchParams } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import { verifyEmail } from '../../lib/api'
import { getUserInfo, setUserInfo } from '../../lib/auth'

function VerifyEmailInner() {
  const searchParams = useSearchParams()
  const [status, setStatus] = useState<'working' | 'done' | 'error'>('working')
  const [message, setMessage] = useState('')

  useEffect(() => {
    const token = searchParams.get('token')
    if (!token) {
      setStatus('error')
      setMessage('Este link de verificação está sem o token.')
      return
    }
    verifyEmail(token)
      .then(() => {
        const info = getUserInfo()
        if (info) setUserInfo({ ...info, email_verified: true })
        setStatus('done')
      })
      .catch((e) => {
        setStatus('error')
        setMessage(e instanceof Error ? e.message : 'Não foi possível verificar o e-mail; o link pode ter expirado.')
      })
  }, [searchParams])

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 max-w-md mx-auto mt-8 sm:mt-12 min-w-0 overflow-hidden text-center">
          <SectionHeader label="E-mail" title="Verificar e-mail" />
          <div className="mt-6">
            {status === 'working' && <Loading label="VERIFICANDO" />}
            {status === 'done' && (
              <>
                <p className="font-mono text-sm text-mathua-green">E-mail verificado.</p>
                <p className="text-mathua-secondary text-sm mt-2">Seus logins agora se unem em uma única conta.</p>
                <Link href="/profile" className="inline-block mt-6 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px]">
                  Continuar para o perfil →
                </Link>
              </>
            )}
            {status === 'error' && <p className="font-mono text-sm text-mathua-red">{message}</p>}
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}

export default function VerifyEmailPage() {
  return (
    <Suspense fallback={<div style={{ background: 'var(--bg)', minHeight: '100vh' }} />}>
      <VerifyEmailInner />
    </Suspense>
  )
}
