'use client'

import Header from '../../components/Header'
import Footer from '../../components/Footer'
import BottomTabs from '../../components/BottomTabs'

export default function LicensesLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <Header links={[
        { label: 'Domínios', href: '/domains' },
        { label: 'Documentação', href: '/docs' },
        { label: 'Arquitetura', href: '/docs/architecture' },
        { label: 'Design do sistema', href: '/docs/system-design' },
      ]} />
      <main>{children}</main>
      <Footer />
      <BottomTabs />
    </>
  )
}
