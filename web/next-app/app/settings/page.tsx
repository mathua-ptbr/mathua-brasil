'use client'

import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import DangerZone from '../../components/DangerZone'
import DeleteAccount from '../../components/DeleteAccount'
import DailyGoalControl from '../../components/DailyGoalControl'
import PlanEditor from '../../components/PlanEditor'
import { Input } from '@/components/ui/input'
import Footer from '../../components/Footer'
import { getSettings, getScores, updateSettings, updateProfileName, changePassword, uploadAvatar, deleteAvatar, avatarImageUrl, getIdentities, deleteIdentity, createLinkToken, requestEmailVerification, startOAuthLogin, getConfig, OAUTH_LABELS, type OAuthProvider, enableShare, disableShare, type UserSettings, getNotificationPreferences, updateNotificationPreferences, listPushDevices, revokePushDevice, type NotificationPreferences, type NotificationDevice } from '../../lib/api'
import { browserPushSupported, subscribeBrowserPush, unsubscribeBrowserPush } from '../../lib/push'
import { isLoggedIn, getUserInfo, setUserInfo } from '../../lib/auth'
import { DICEBEAR_STYLES, dicebearUrl, randomDicebear, type DicebearPick } from '../../lib/dicebear'
import { Switch } from '../../components/ui/switch'
import { Dices } from '../../components/icons'
import Loading from '../../components/Loading'
import Avatar from '../../components/Avatar'

type LeaderboardPrivacy = NonNullable<UserSettings['leaderboard_privacy']>
type FriendsVisibility = NonNullable<UserSettings['friends_visibility']>

const FRIENDS_VISIBILITY_CHOICES: { value: FriendsVisibility; label: string }[] = [
  { value: 'friends', label: 'Visível para amigos' },
  { value: 'nobody', label: 'Desativar amigos' },
]

// Three explicit choices, because the middle one is the point: a learner who
// wants to compete but not be named should not have to disappear from the board
// to get that. `named` is first so the default reads as the normal state.
const LEADERBOARD_PRIVACY_CHOICES: { value: LeaderboardPrivacy; label: string }[] = [
  { value: 'named', label: 'Mostrar meu nome' },
  { value: 'anonymous', label: 'Mostrar como anônimo' },
  { value: 'hidden', label: 'Desativar rankings' },
]

const STUDY_DAYS = [
  { value: 'mon', label: 'Seg' },
  { value: 'tue', label: 'Ter' },
  { value: 'wed', label: 'Qua' },
  { value: 'thu', label: 'Qui' },
  { value: 'fri', label: 'Sex' },
  { value: 'sat', label: 'Sáb' },
  { value: 'sun', label: 'Dom' },
]

function minuteToClock(min: number): string {
  const hour = Math.floor(min / 60)
  const minute = min % 60
  return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
}

function clockToMinute(value: string): number {
  const [hour, minute] = value.split(':').map(Number)
  if (!Number.isFinite(hour) || !Number.isFinite(minute)) return 0
  return Math.max(0, Math.min(1439, hour * 60 + minute))
}

function toggleStudyDay(days: string, day: string): string {
  const current = new Set(days.split(',').map(d => d.trim()).filter(Boolean))
  if (current.has(day)) current.delete(day)
  else current.add(day)
  return STUDY_DAYS.map(d => d.value).filter(d => current.has(d)).join(',')
}

export default function SettingsPage() {
  const { push } = useRouter()
  const [settings, setSettings] = useState<UserSettings>({})
  const [dailyGoal, setDailyGoal] = useState(10)
  const [saved, setSaved] = useState(false)
  const [loading, setLoading] = useState(true)
  const [, setShareToken] = useState('')
  const [shareUrl, setShareUrl] = useState('')
  const [shareBusy, setShareBusy] = useState(false)
  const [restricted, setRestricted] = useState(false)
  const [copied, setCopied] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [nameBusy, setNameBusy] = useState(false)
  const [nameMsg, setNameMsg] = useState('')
  const [photoBusy, setPhotoBusy] = useState(false)
  const [photoMsg, setPhotoMsg] = useState('')
  const [photoVersion, setPhotoVersion] = useState<number | null>(null)
  const [pendingDice, setPendingDice] = useState<{ style: DicebearPick['style']; seed: string } | null>(null)
  const [imageBusy, setImageBusy] = useState(false)
  const [imageMsg, setImageMsg] = useState('')
  const [recoveryEmail, setRecoveryEmail] = useState('')
  const [cpCurrent, setCpCurrent] = useState('')
  const [cpNew, setCpNew] = useState('')
  const [cpBusy, setCpBusy] = useState(false)
  const [cpMsg, setCpMsg] = useState('')
  const [identities, setIdentities] = useState<{ provider: string; email: string }[]>([])
  const [idBusy, setIdBusy] = useState(false)
  const [idMsg, setIdMsg] = useState('')
  const [providers, setProviders] = useState<OAuthProvider[]>([])
  const [friendsEnabled, setFriendsEnabled] = useState(false)
  const [verifyMsg, setVerifyMsg] = useState('')
  const [verifyBusy, setVerifyBusy] = useState(false)
  const [notificationPrefs, setNotificationPrefs] = useState<NotificationPreferences | null>(null)
  const [notificationPrefsBusy, setNotificationPrefsBusy] = useState(false)
  const [notificationPrefsMsg, setNotificationPrefsMsg] = useState('')
  const [notificationTimezoneDraft, setNotificationTimezoneDraft] = useState('')
  const [pushSupported, setPushSupported] = useState<boolean | null>(null)
  const [pushDevices, setPushDevices] = useState<NotificationDevice[]>([])
  const [revokingDevice, setRevokingDevice] = useState('')

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getSettings().then(s => {
      setSettings(s)
      setLoading(false)
    }).catch((e) => {
      console.error('getSettings failed:', e)
      setLoading(false)
    })
    getIdentities().then(setIdentities).catch(() => {})
    const info = getUserInfo()
    if (info?.student_id) {
      getScores(info.student_id).then(s => setDailyGoal(s.daily_xp_goal)).catch(() => {})
    }
    getConfig().then(cfg => {
      setFriendsEnabled(cfg?.friends_enabled === true)
      if (cfg && Array.isArray(cfg.providers)) {
        setProviders(cfg.providers.filter((p): p is OAuthProvider => p in OAUTH_LABELS))
      }
    }).catch(() => {})
    getNotificationPreferences()
      .then(prefs => {
        setNotificationPrefs(prefs)
        setNotificationTimezoneDraft(prefs.timezone)
        if (prefs.push_enabled) {
          listPushDevices()
            .then(setPushDevices)
            .catch(() => setNotificationPrefsMsg('Não foi possível carregar os dispositivos de notificação push.'))
        }
      })
      .catch(() => setNotificationPrefsMsg('Não foi possível carregar as preferências de notificação.'))
    setPushSupported(browserPushSupported())
    setDisplayName(getUserInfo()?.name ?? '')
    setRecoveryEmail(getUserInfo()?.email ?? '')
    try {
      const savedShare = localStorage.getItem('mathua_share_url')
      if (savedShare) setShareUrl(savedShare)
    } catch { /* private mode, share link just won't persist */ }
  }, [])

  const handleCheckedChange = async (checked: boolean) => {
    const next = { ...settings, show_timer: checked }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      // Keep optimistic state so the toggle still works when the API is
      // unreachable (e.g. static preview). Persist will apply on next save.
      console.error('updateSettings failed')
      setSaveError('Não foi possível salvar. Verifique sua conexão e tente novamente.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const handlePause = async (days: number | null) => {
    const next: UserSettings = { ...settings }
    if (days === null) {
      next.pause_until = null
    } else {
      const d = new Date()
      d.setUTCDate(d.getUTCDate() + days)
      next.pause_until = d.toISOString().slice(0, 10)
    }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
    }
  }

  // The privacy handler reverts on failure, unlike the timer switch, because the
  // navigation itself follows this value: leaving a hidden learner with a visible
  // Leaderboard rail would disagree with the server, which has already withheld
  // their name.
  const handleLeaderboardPrivacy = async (value: LeaderboardPrivacy) => {
    const previous = settings.leaderboard_privacy ?? 'named'
    if (previous === value) return
    const next: UserSettings = { ...settings, leaderboard_privacy: value }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      window.dispatchEvent(new Event('settings-changed'))
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
      setSettings(current => ({ ...current, leaderboard_privacy: previous }))
      setSaveError('Não foi possível salvar. Verifique sua conexão e tente novamente.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const leaderboardPrivacy = settings.leaderboard_privacy ?? 'named'

  // Friends visibility is the same shape of decision as leaderboard privacy:
  // the server reads the stored key on every friend read, so the control reverts
  // if the save fails rather than leaving the UI claiming a state the server
  // never accepted.
  const handleFriendsVisibility = async (value: FriendsVisibility) => {
    const previous = settings.friends_visibility ?? 'friends'
    if (previous === value) return
    const next: UserSettings = { ...settings, friends_visibility: value }
    setSettings(next)
    setSaved(false)
    try {
      await updateSettings(next)
      setSaved(true)
      window.dispatchEvent(new Event('settings-changed'))
      setTimeout(() => setSaved(false), 2000)
    } catch {
      console.error('updateSettings failed')
      setSettings(current => ({ ...current, friends_visibility: previous }))
      setSaveError('Não foi possível salvar. Verifique sua conexão e tente novamente.')
      setTimeout(() => setSaveError(''), 3000)
    }
  }

  const friendsVisibility = settings.friends_visibility ?? 'friends'

  const saveNotificationPrefs = async (next: NotificationPreferences) => {
    const previous = notificationPrefs
    setNotificationPrefs(next)
    setNotificationPrefsBusy(true)
    setNotificationPrefsMsg('')
    try {
      const saved = await updateNotificationPreferences(next)
      setNotificationPrefs(saved)
      setNotificationTimezoneDraft(saved.timezone)
      setNotificationPrefsMsg('Saved.')
      window.dispatchEvent(new Event('notifications-changed'))
      setTimeout(() => setNotificationPrefsMsg(''), 2000)
    } catch (e) {
      setNotificationPrefs(previous)
      setNotificationPrefsMsg(e instanceof Error ? e.message : 'Não foi possível salvar as preferências de notificação.')
      setTimeout(() => setNotificationPrefsMsg(''), 4000)
    } finally {
      setNotificationPrefsBusy(false)
    }
  }

  const patchNotificationPrefs = (patch: Partial<NotificationPreferences>) => {
    if (!notificationPrefs || notificationPrefsBusy) return
    void saveNotificationPrefs({ ...notificationPrefs, ...patch })
  }

  // The browser owns the subscription and the server owns the preference. Both
  // must agree, so this subscribes first and records the preference only after
  // the endpoint is stored; unsubscribing does the reverse.
  const toggleBrowserPush = async (checked: boolean) => {
    if (!notificationPrefs || notificationPrefsBusy) return
    setNotificationPrefsBusy(true)
    setNotificationPrefsMsg('')
    try {
      if (checked) {
        const result = await subscribeBrowserPush()
        if (result === 'subscribed') {
          await saveNotificationPrefs({ ...notificationPrefs, push_enabled: true })
        } else if (result === 'unavailable') {
          setNotificationPrefsMsg('O push no navegador não está configurado neste servidor.')
        } else if (result === 'denied') {
          setNotificationPrefsMsg('As notificações estão bloqueadas neste navegador. Permita-as nas configurações do site e tente novamente.')
        } else {
          setNotificationPrefsMsg('Este navegador não suporta mensagens push.')
        }
      } else {
        await unsubscribeBrowserPush()
        await saveNotificationPrefs({ ...notificationPrefs, push_enabled: false })
        setPushDevices([])
      }
      listPushDevices()
        .then(setPushDevices)
        .catch(() => setNotificationPrefsMsg('Não foi possível carregar os dispositivos de notificação push.'))
    } catch (e) {
      setNotificationPrefsMsg(e instanceof Error ? e.message : 'Não foi possível alterar o push no navegador.')
    } finally {
      setNotificationPrefsBusy(false)
    }
  }

  const paused = !!settings.pause_until
  const pausedLabel = (() => {
    if (!settings.pause_until) return ''
    const d = new Date(settings.pause_until + 'T00:00:00Z')
    return isNaN(d.getTime()) ? settings.pause_until : d.toLocaleDateString('pt-BR', { year: 'numeric', month: 'short', day: 'numeric' })
  })()

  const handleShare = async (enable: boolean) => {
    setShareBusy(true)
    try {
      if (enable) {
        const res = await enableShare()
        setShareToken(res.token)
        const url = `${window.location.origin}/share?token=${res.token}`
        setShareUrl(url)
        try { localStorage.setItem('mathua_share_url', url) } catch { /* ignore */ }
      } else {
        await disableShare()
        setShareToken('')
        setShareUrl('')
        try { localStorage.removeItem('mathua_share_url') } catch { /* ignore */ }
      }
    } catch {
      console.error('share toggle failed')
    } finally {
      setShareBusy(false)
    }
  }

  // Profile helpers: every save strips the legacy avatar_preset key (quiet
  // migration to the DiceBear model, presets are no longer offered).
  const stripPreset = (s: UserSettings): UserSettings => {
    const next = { ...s }
    delete next.avatar_preset
    return next
  }

  const gallerySeed = (typeof window !== 'undefined' ? getUserInfo()?.student_id : undefined) ?? 'guest'

  // One effective seed everywhere: a staged surprise re-seeds the whole
  // grid (new character, different outfits); otherwise the saved pick's
  // seed; otherwise the stable per-user seed. After Save, pending clears
  // and the grid falls back to the just-saved seed, no visual jump.
  const gridSeed = pendingDice?.seed ?? settings.avatar_dicebear?.seed ?? gallerySeed

  const handleSaveName = async () => {
    const name = displayName.trim()
    if (!name) {
      setNameMsg('O nome não pode ficar em branco.')
      return
    }
    setNameBusy(true)
    setNameMsg('')
    try {
      const res = await updateProfileName(name, recoveryEmail.trim())
      const info = getUserInfo()
      if (info) setUserInfo({ ...info, name: res.name, email: res.email || info.email })
      setDisplayName(res.name)
      setNameMsg('Perfil salvo.')
    } catch (e) {
      // Surface friendly server messages (e.g. "email already in use");
      // fall back to the generic notice for network failures.
      const serverMessage = (e as { serverMessage?: string })?.serverMessage
      setNameMsg(serverMessage || 'Não foi possível salvar. Verifique sua conexão e tente novamente.')
    } finally {
      setNameBusy(false)
    }
  }

  // Gallery picks and Surprise only stage a preview, Save image persists.
  const handlePickStyle = (style: DicebearPick['style']) => {
    const seed = pendingDice?.seed ?? settings.avatar_dicebear?.seed ?? gallerySeed
    setPendingDice({ style, seed })
    setImageMsg('')
  }

  const handleSurprise = () => {
    const pick = randomDicebear()
    setPendingDice({ style: pick.style, seed: pick.seed })
    setImageMsg('')
  }

  const pendingDiffers =
    pendingDice !== null &&
    (pendingDice.style !== settings.avatar_dicebear?.style ||
      pendingDice.seed !== settings.avatar_dicebear?.seed ||
      settings.avatar_custom === true)

  const handleSaveImage = async () => {
    if (!pendingDice) return
    setImageBusy(true)
    setImageMsg('')
    try {
      const next = stripPreset({ ...settings, avatar_custom: false, avatar_dicebear: { style: pendingDice.style, seed: pendingDice.seed } })
      setSettings(next)
      await updateSettings(next)
      if (settings.avatar_custom) await deleteAvatar().catch(() => {})
      setPhotoVersion(null)
      setPendingDice(null)
      setImageMsg('Imagem salva.')
      // Broadcast so the Header picture refreshes in-tab (same object, 
      // setUserInfo always dispatches auth-changed).
      const savedInfo = getUserInfo()
      if (savedInfo) setUserInfo({ ...savedInfo })
    } catch {
      setImageMsg('Não foi possível salvar. Verifique sua conexão e tente novamente.')
    } finally {
      setImageBusy(false)
    }
  }

  const handleUpload = async (file: File | undefined) => {
    if (!file) return
    if (file.size > 512 * 1024) {
      setPhotoMsg('A foto deve ter no máximo 512 KB.')
      return
    }
    setPhotoBusy(true)
    setPhotoMsg('')
    try {
      await uploadAvatar(file)
      const next = stripPreset({ ...settings, avatar_custom: true, avatar_version: Date.now() })
      setSettings(next)
      setPendingDice(null)
      setPhotoVersion(Date.now())
      setPhotoMsg('Foto atualizada.')
      const uploadedInfo = getUserInfo()
      if (uploadedInfo) setUserInfo({ ...uploadedInfo })
    } catch {
      setPhotoMsg('Falha no envio; use PNG, JPEG, GIF ou WebP de até 512 KB.')
    } finally {
      setPhotoBusy(false)
    }
  }

  const handleRemovePhoto = async () => {
    setPhotoBusy(true)
    try {
      await deleteAvatar()
      const next = stripPreset({ ...settings, avatar_custom: false, avatar_version: Date.now() })
      setSettings(next)
      setPendingDice(null)
      setPhotoVersion(null)
      const removedInfo = getUserInfo()
      if (removedInfo) setUserInfo({ ...removedInfo })
    } catch { console.error('deleteAvatar failed') }
    finally { setPhotoBusy(false) }
  }

  const handleChangePassword = async () => {
    if (!cpCurrent || !cpNew) {
      setCpMsg('Digite sua senha atual e uma nova senha.')
      return
    }
    setCpBusy(true)
    setCpMsg('')
    try {
      await changePassword(cpCurrent, cpNew)
      setCpCurrent('')
      setCpNew('')
      setCpMsg('Senha alterada.')
    } catch (e: unknown) {
      setCpMsg(e instanceof Error ? e.message : 'Não foi possível alterar a senha. Tente novamente.')
    } finally {
      setCpBusy(false)
    }
  }

  const currentPhotoUrl = settings.avatar_custom ? avatarImageUrl(photoVersion ?? undefined) : undefined
  const currentDice = settings.avatar_dicebear

  const refreshIdentities = () => {
    getIdentities().then(setIdentities).catch(() => {})
  }

  const handleVerifyEmail = async () => {
    setVerifyBusy(true)
    setVerifyMsg('')
    try {
      await requestEmailVerification()
      setVerifyMsg('Link de verificação enviado; verifique sua caixa de entrada.')
      const info = getUserInfo()
      if (info) setUserInfo({ ...info })
    } catch (e: unknown) {
      setVerifyMsg(e instanceof Error ? e.message : 'Falha na solicitação. Tente novamente.')
    } finally {
      setVerifyBusy(false)
    }
  }

  const handleConnect = async (provider: string) => {
    setIdBusy(true)
    setIdMsg('')
    try {
      const linkToken = await createLinkToken()
      startOAuthLogin(provider, { intent: 'link', linkToken })
    } catch {
      setIdMsg('Não foi possível iniciar a conexão. Tente novamente.')
      setIdBusy(false)
    }
  }

  const handleDisconnect = async (provider: string) => {
    setIdBusy(true)
    setIdMsg('')
    try {
      await deleteIdentity(provider)
      refreshIdentities()
    } catch (e: unknown) {
      setIdMsg(e instanceof Error ? e.message : 'Não foi possível desconectar. Tente novamente.')
    } finally {
      setIdBusy(false)
    }
  }

  // Single-pass lookup for the connect-button list below.
  const connectedSet = new Set(identities.map(id => id.provider))

  const userEmail = typeof window !== 'undefined' ? getUserInfo()?.email ?? '' : ''
  const userEmailVerified = typeof window !== 'undefined' ? getUserInfo()?.email_verified ?? false : false

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">As configurações exigem uma conta: suas preferências são salvas por conta.</p>
          <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Entrar</Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <Loading label="CARREGANDO CONFIGURAÇÕES" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <span className="flex justify-between items-center mb-4">
            <button type="button" onClick={() => { if (window.history.length > 1) window.history.back(); else push('/profile') }} className="text-mathua-secondary text-sm hover:text-mathua-primary">
              ← Voltar
            </button>
          </span>

          <div className="max-w-lg mx-auto mt-8 sm:mt-12 w-full max-w-full min-w-0 px-2 sm:px-0">
            <SectionHeader label="Configurações" title="Preferências" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              Personalize sua experiência de estudo.
            </p>

            <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 space-y-6 w-full max-w-full min-w-0 overflow-hidden">
              <div className="flex items-center justify-between gap-4 min-w-0">
                <div className="min-w-0 flex-1">
                  <span className="font-mono text-sm text-mathua-primary">Mostrar cronômetro de resposta</span>
                  <p className="text-mathua-muted text-xs mt-1">
                    Exibe o tempo decorrido ao responder às questões.
                  </p>
                </div>
                <Switch
                  checked={!!settings.show_timer}
                  onCheckedChange={handleCheckedChange}
                  aria-label="Alternar cronômetro de resposta"
                />
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Meta diária de XP</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Quanto você pretende ganhar por dia. Veja estimativas de conclusão em <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">Plano</Link>.
                </p>
                <div className="mt-3">
                  <DailyGoalControl current={dailyGoal} onSaved={setDailyGoal} bare />
                </div>
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Plano de estudos</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Objetivo, ritmo e dias de descanso. As estimativas completas ficam em <Link href="/plan" className="text-mathua-blue hover:text-mathua-blue-hover">Plano</Link>.
                </p>
                <div className="mt-2">
                  <PlanEditor compact />
                </div>
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Pausar estudos</span>
                <p className="text-mathua-muted text-xs mt-1">
                  {paused
                    ? `Pausado até ${pausedLabel}. As revisões pendentes ficam ocultas durante a pausa. Escolha outra duração para alterar ou retome.`
                    : 'Faça uma pausa de 30, 60 ou 90 dias. As revisões pendentes ficam ocultas durante a pausa.'}
                </p>
                <div className="flex flex-wrap gap-2 mt-3">
                  {[30, 60, 90].map(d => (
                    <button
                      type="button"
                      key={d}
                      onClick={() => handlePause(d)}
                      className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                    >
                      Pausar {d} dias
                    </button>
                  ))}
                  {paused && (
                    <button
                      type="button"
                      onClick={() => handlePause(null)}
                      className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono"
                    >
                      Retomar agora
                    </button>
                  )}
                </div>
              </div>

              <div id="notifications" className="border-t border-mathua-border pt-6 min-w-0 scroll-mt-24">
                <span className="font-mono text-sm text-mathua-primary">Notificações</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Escolha sobre o que o Mathua pode lembrar você. Os avisos no aplicativo aparecem na sua central de notificações. O e-mail exige um endereço verificado e fica desativado até você ativá-lo.
                </p>
                {!notificationPrefs ? (
                  <p className="mt-3 font-mono text-[11px] text-mathua-muted">
                    {notificationPrefsMsg || 'Carregando preferências de notificação.'}
                  </p>
                ) : (
                  <div className="mt-3 space-y-3">
                    <div className="flex items-center justify-between gap-4 min-w-0">
                      <div className="min-w-0">
                        <span className="font-mono text-xs text-mathua-primary">Notificações no aplicativo</span>
                        <p className="text-mathua-muted text-[11px] mt-0.5">Lembretes e atualizações na sua central de notificações.</p>
                      </div>
                      <Switch
                        checked={notificationPrefs.in_app_enabled}
                        disabled={notificationPrefsBusy}
                        onCheckedChange={checked => patchNotificationPrefs({ in_app_enabled: checked })}
                        aria-label="Alternar notificações no aplicativo"
                      />
                    </div>

                    <div className="flex items-center justify-between gap-4 min-w-0">
                      <div className="min-w-0">
                        <span className="font-mono text-xs text-mathua-primary">Revisões pendentes</span>
                        <p className="text-mathua-muted text-[11px] mt-0.5">Um aviso quando houver revisão espaçada aguardando.</p>
                      </div>
                      <Switch
                        checked={notificationPrefs.reviews_enabled}
                        disabled={notificationPrefsBusy}
                        onCheckedChange={checked => patchNotificationPrefs({ reviews_enabled: checked })}
                        aria-label="Alternar lembretes de revisão"
                      />
                    </div>

                    <div className="flex items-center justify-between gap-4 min-w-0">
                      <div className="min-w-0">
                        <span className="font-mono text-xs text-mathua-primary">Marcos</span>
                        <p className="text-mathua-muted text-[11px] mt-0.5">Limiares de domínio e conclusão de metas.</p>
                      </div>
                      <Switch
                        checked={notificationPrefs.milestones_enabled}
                        disabled={notificationPrefsBusy}
                        onCheckedChange={checked => patchNotificationPrefs({ milestones_enabled: checked })}
                        aria-label="Alternar notificações de marcos"
                      />
                    </div>

                    <div className="flex items-center justify-between gap-4 min-w-0">
                      <div className="min-w-0">
                        <span className="font-mono text-xs text-mathua-primary">Inatividade</span>
                        <p className="text-mathua-muted text-[11px] mt-0.5">Um lembrete de retorno após alguns dias sem atividade.</p>
                      </div>
                      <Switch
                        checked={notificationPrefs.inactivity_enabled}
                        disabled={notificationPrefsBusy}
                        onCheckedChange={checked => patchNotificationPrefs({ inactivity_enabled: checked })}
                        aria-label="Alternar notificações de inatividade"
                      />
                    </div>

                    <div className="border-t border-mathua-border pt-3">
                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">Lembretes de estudo</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">Um lembrete nos dias que você escolher.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.study_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({
                            study_enabled: checked,
                            ...(checked && !notificationPrefs.study_days ? { study_days: 'mon,tue,wed,thu,fri' } : {}),
                          })}
                          aria-label="Alternar lembretes de estudo"
                        />
                      </div>
                      {notificationPrefs.study_enabled && (
                        <div className="mt-3 space-y-3">
                          <div>
                            <span className="font-mono text-[11px] text-mathua-muted">Dias</span>
                            <div className="mt-1 flex flex-wrap gap-1.5">
                              {STUDY_DAYS.map(day => {
                                const selected = notificationPrefs.study_days.split(',').includes(day.value)
                                return (
                                  <button
                                    key={day.value}
                                    type="button"
                                    aria-pressed={selected}
                                    disabled={notificationPrefsBusy}
                                    onClick={() => patchNotificationPrefs({ study_days: toggleStudyDay(notificationPrefs.study_days, day.value) })}
                                    className={`border px-2.5 h-8 font-mono text-[11px] disabled:opacity-50 ${selected ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint' : 'border-mathua-border text-mathua-secondary'}`}
                                  >
                                    {day.label}
                                  </button>
                                )
                              })}
                            </div>
                          </div>
                          <label className="flex items-center justify-between gap-4 min-w-0">
                            <span className="font-mono text-xs text-mathua-secondary">Horário de estudo</span>
                            <input
                              type="time"
                              value={minuteToClock(notificationPrefs.study_time_min)}
                              disabled={notificationPrefsBusy}
                              onChange={e => patchNotificationPrefs({ study_time_min: clockToMinute(e.target.value) })}
                              className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                            />
                          </label>
                        </div>
                      )}
                    </div>

                    <div className="border-t border-mathua-border pt-3 space-y-3">
                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">E-mail</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">Exige um e-mail verificado. Os lembretes de revisão chegam no horário abaixo.</p>
                        </div>
                        <Switch
                          checked={notificationPrefs.email_enabled}
                          disabled={notificationPrefsBusy}
                          onCheckedChange={checked => patchNotificationPrefs({ email_enabled: checked })}
                          aria-label="Alternar notificações por e-mail"
                        />
                      </div>
                      <label className="flex items-center justify-between gap-4 min-w-0">
                        <span className="font-mono text-xs text-mathua-secondary">Horário do lembrete de revisão</span>
                        <input
                          type="time"
                          value={minuteToClock(notificationPrefs.preferred_time_min)}
                          disabled={notificationPrefsBusy}
                          onChange={e => patchNotificationPrefs({ preferred_time_min: clockToMinute(e.target.value) })}
                          className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                        />
                      </label>
                      <label className="flex items-center justify-between gap-4 min-w-0">
                        <span className="font-mono text-xs text-mathua-secondary">Resumo por e-mail e push</span>
                        <select
                          value={notificationPrefs.digest || 'immediate'}
                          disabled={notificationPrefsBusy}
                          onChange={e => patchNotificationPrefs({ digest: e.target.value })}
                          className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                        >
                          <option value="immediate">Enviar cada um</option>
                          <option value="daily">Um resumo diário</option>
                          <option value="weekly">Um resumo semanal</option>
                        </select>
                      </label>
                      <div className="flex flex-wrap items-center justify-between gap-3 min-w-0">
                        <span className="font-mono text-xs text-mathua-secondary">Horário de silêncio</span>
                        <div className="flex items-center gap-2">
                          <input
                            type="time"
                            aria-label="Início do horário de silêncio"
                            value={minuteToClock(notificationPrefs.quiet_start_min)}
                            disabled={notificationPrefsBusy}
                            onChange={e => patchNotificationPrefs({ quiet_start_min: clockToMinute(e.target.value) })}
                            className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                          />
                          <span className="font-mono text-[11px] text-mathua-muted">até</span>
                          <input
                            type="time"
                            aria-label="Fim do horário de silêncio"
                            value={minuteToClock(notificationPrefs.quiet_end_min)}
                            disabled={notificationPrefsBusy}
                            onChange={e => patchNotificationPrefs({ quiet_end_min: clockToMinute(e.target.value) })}
                            className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                          />
                        </div>
                      </div>
                      <label className="block min-w-0">
                        <span className="font-mono text-xs text-mathua-secondary">Fuso horário</span>
                        <input
                          type="text"
                          value={notificationTimezoneDraft}
                          disabled={notificationPrefsBusy}
                          onChange={e => setNotificationTimezoneDraft(e.target.value)}
                          onBlur={() => {
                            if (notificationTimezoneDraft.trim() && notificationTimezoneDraft !== notificationPrefs.timezone) {
                              patchNotificationPrefs({ timezone: notificationTimezoneDraft.trim() })
                            }
                          }}
                          placeholder="America/Sao_Paulo"
                          className="mt-1 w-full bg-mathua-code border border-mathua-border h-9 px-3 font-mono text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue disabled:opacity-50"
                        />
                      </label>
                      <label className="flex items-center justify-between gap-4 min-w-0">
                        <span className="font-mono text-xs text-mathua-secondary">Pausar notificações até</span>
                        <input
                          type="date"
                          value={notificationPrefs.paused_until ? notificationPrefs.paused_until.slice(0, 10) : ''}
                          disabled={notificationPrefsBusy}
                          onChange={e => patchNotificationPrefs({
                            paused_until: e.target.value ? `${e.target.value}T23:59:00Z` : null,
                          })}
                          className="bg-mathua-code border border-mathua-border h-9 px-2 font-mono text-xs text-mathua-primary disabled:opacity-50"
                        />
                      </label>
                      {notificationPrefs.paused_until && (
                        <button
                          type="button"
                          disabled={notificationPrefsBusy}
                          onClick={() => patchNotificationPrefs({ paused_until: null })}
                          className="font-mono text-[11px] text-mathua-muted underline underline-offset-2 hover:text-mathua-blue disabled:opacity-50"
                        >
                          Retomar notificações agora
                        </button>
                      )}
                    </div>

                    <div className="border-t border-mathua-border pt-3">
                      <div className="flex items-center justify-between gap-4 min-w-0">
                        <div className="min-w-0">
                          <span className="font-mono text-xs text-mathua-primary">Push no navegador</span>
                          <p className="text-mathua-muted text-[11px] mt-0.5">
                            {pushSupported === false
                              ? 'Este navegador não suporta mensagens push.'
                              : 'Os mesmos lembretes neste dispositivo, mesmo quando o Mathua estiver fechado.'}
                          </p>
                        </div>
                        <Switch
                          checked={notificationPrefs.push_enabled}
                          disabled={notificationPrefsBusy || pushSupported === false}
                          onCheckedChange={checked => void toggleBrowserPush(checked)}
                          aria-label="Alternar push no navegador"
                        />
                      </div>
                      {notificationPrefs.push_enabled && pushDevices.length === 0 && (
                        <p className="mt-3 font-mono text-[10px] text-mathua-muted">
                          Nenhum dispositivo está registrado para push nesta conta.
                        </p>
                      )}
                      {pushDevices.length > 0 && (
                        <ul className="mt-3 space-y-2">
                          {pushDevices.map(device => (
                            <li key={device.id} className="flex items-center justify-between gap-3 border border-mathua-border bg-mathua-code px-3 py-2">
                              <div className="min-w-0">
                                <p className="font-mono text-[11px] text-mathua-primary truncate">
                                  {device.user_agent || 'Navegador desconhecido'}
                                </p>
                                <p className="font-mono text-[10px] text-mathua-muted">
                                  Adicionado em {device.created_at.slice(0, 10)}
                                  {device.last_success_at ? ` · Último uso ${device.last_success_at.slice(0, 10)}` : ''}
                                  {device.failures > 0 ? ` · ${device.failures} falhas de envio` : ''}
                                </p>
                              </div>
                              <button
                                type="button"
                                disabled={revokingDevice === device.id}
                                onClick={() => {
                                  setNotificationPrefsMsg('')
                                  setRevokingDevice(device.id)
                                  revokePushDevice(device.id)
                                    .then(() => {
                                      setPushDevices(current => current.filter(row => row.id !== device.id))
                                      setNotificationPrefsMsg('Dispositivo revogado.')
                                    })
                                    .catch(e => setNotificationPrefsMsg(e instanceof Error ? e.message : 'Não foi possível revogar o dispositivo.'))
                                    .finally(() => setRevokingDevice(''))
                                }}
                                className="shrink-0 border border-mathua-border px-2 h-8 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                              >
                                Revogar
                              </button>
                            </li>
                          ))}
                        </ul>
                      )}
                    </div>
                  </div>
                )}
                {notificationPrefsMsg && (
                  <p className="mt-3 font-mono text-[11px] text-mathua-secondary">{notificationPrefsMsg}</p>
                )}
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span id="leaderboard-privacy-label" className="font-mono text-sm text-mathua-primary">Privacidade no ranking</span>
                <p id="leaderboard-privacy-help" className="text-mathua-muted text-xs mt-1">
                  O modo anônimo dá a você um nome aleatório no ranking público. Desativar os rankings também remove o ranking da navegação. Você pode reativá-los aqui a qualquer momento.
                </p>
                <div
                  role="group"
                  aria-labelledby="leaderboard-privacy-label"
                  aria-describedby="leaderboard-privacy-help"
                  className="flex flex-wrap gap-2 mt-3"
                >
                  {LEADERBOARD_PRIVACY_CHOICES.map(choice => {
                    const selected = leaderboardPrivacy === choice.value
                    const isOffToggle = choice.value === 'hidden'
                    const label = isOffToggle && selected ? 'Ativar rankings' : choice.label
                    const nextValue = isOffToggle && selected ? 'named' : choice.value
                    return (
                      <button
                        key={choice.value}
                        type="button"
                        aria-pressed={isOffToggle ? undefined : selected}
                        onClick={() => handleLeaderboardPrivacy(nextValue)}
                        className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                          selected
                            ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                            : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                        }`}
                      >
                        {label}
                      </button>
                    )
                  })}
                </div>
              </div>

              {friendsEnabled && (
                <div className="border-t border-mathua-border pt-6 min-w-0">
                  <span id="friends-visibility-label" className="font-mono text-sm text-mathua-primary">Amigos</span>
                  <p id="friends-visibility-help" className="text-mathua-muted text-xs mt-1">
                    Amigos veem seu nome e uma visão compartilhada dos conceitos dominados. Desativar amigos oculta você das listas deles e interrompe novas solicitações. Nada sobre respostas, tentativas ou dificuldades é compartilhado em nenhum dos casos.
                  </p>
                  <div
                    role="group"
                    aria-labelledby="friends-visibility-label"
                    aria-describedby="friends-visibility-help"
                    className="flex flex-wrap gap-2 mt-3"
                  >
                    {FRIENDS_VISIBILITY_CHOICES.map(choice => {
                      const selected = friendsVisibility === choice.value
                      return (
                        <button
                          key={choice.value}
                          type="button"
                          aria-pressed={selected}
                          onClick={() => handleFriendsVisibility(choice.value)}
                          className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                            selected
                              ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                              : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                          }`}
                        >
                          {choice.label}
                        </button>
                      )
                    })}
                  </div>
                </div>
              )}

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Perfil</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Seu nome de exibição e foto de perfil. O nome de usuário permanece o mesmo.
                </p>
                <label htmlFor="display-name" className="font-mono text-[11px] uppercase text-mathua-muted mt-4 block">Nome de exibição</label>
                <form onSubmit={e => { e.preventDefault(); handleSaveName() }} className="flex flex-col sm:flex-row gap-2 mt-2">
                  <Input
                    id="display-name"
                    type="text"
                    value={displayName}
                    maxLength={50}
                    onChange={(e) => setDisplayName(e.target.value)}
                    placeholder="Seu nome"
                    enterKeyHint="done"
                    className="flex-1 h-14"
                  />
                  <button
                    type="submit"
                    disabled={nameBusy}
                    className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 shrink-0 inline-flex items-center gap-2"
                  >
                    {nameBusy ? (<><Loading inline size={11} /> Salvando…</>) : 'Salvar perfil'}
                  </button>
                </form>
                {nameMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{nameMsg}</p>}

                <label htmlFor="recovery-email" className="font-mono text-[11px] uppercase text-mathua-muted mt-4 block">E-mail de recuperação (opcional)</label>
                <p className="text-mathua-muted text-xs mt-1">Usado apenas para redefinição de senha. Deixar vazio limpa o campo.</p>
                <div className="flex flex-col sm:flex-row gap-2 mt-2">
                  <Input
                    id="recovery-email"
                    type="email"
                    value={recoveryEmail}
                    onChange={(e) => setRecoveryEmail(e.target.value)}
                    placeholder="voce@exemplo.com"
                    autoComplete="email"
                    className="flex-1 h-14"
                  />
                </div>
                {userEmail !== '' && !userEmailVerified && (
                  <div className="mt-2 flex flex-wrap items-center gap-2">
                    <span className="font-mono text-[11px] text-mathua-muted">E-mail não verificado: os logins não serão unidos até você verificar.</span>
                    <button
                      type="button"
                      onClick={handleVerifyEmail}
                      disabled={verifyBusy}
                      className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-3 h-8 text-[11px] font-mono disabled:opacity-50"
                    >
                      {verifyBusy ? 'Enviando…' : 'Verificar e-mail'}
                    </button>
                  </div>
                )}
                {verifyMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{verifyMsg}</p>}

                <div className="flex items-center gap-4 mt-6">
                  <Avatar
                    seed={gridSeed}
                    name={displayName || 'Você'}
                    size={56}
                    url={pendingDice ? dicebearUrl(pendingDice.style, pendingDice.seed) : currentPhotoUrl ?? (currentDice ? dicebearUrl(currentDice.style as DicebearPick['style'], currentDice.seed) : undefined)}
                  />
                  <div className="min-w-0">
                    <p className="font-mono text-[11px] uppercase text-mathua-muted">Imagem atual</p>
                    <p className="text-mathua-muted text-xs mt-1 break-words">
                      {pendingDice
                        ? 'Nova prévia, ainda não salva.'
                        : settings.avatar_custom ? 'Sua foto enviada.' : currentDice ? 'Seu personagem DiceBear.' : 'Automático; escolha um personagem ou envie uma foto.'}
                    </p>
                  </div>
                </div>

                <p className="font-mono text-[11px] uppercase text-mathua-muted mt-6 mb-2">Escolha um personagem</p>
                <div className="grid grid-cols-4 sm:grid-cols-6 gap-2">
                  {DICEBEAR_STYLES.map((style) => {
                    const shown = pendingDice ?? currentDice
                    const selected = !settings.avatar_custom && shown?.style === style
                    return (
                      <button
                        type="button"
                        key={style}
                        onClick={() => handlePickStyle(style)}
                        title={style}
                        aria-label={`Escolher personagem ${style}`}
                        className={`p-1 border rounded-none transition-colors bg-mathua-code ${selected ? 'border-mathua-blue' : 'border-transparent hover:border-mathua-border'}`}
                      >
                        {/* eslint-disable-next-line @next/next/no-img-element */}
                        <img src={dicebearUrl(style, gridSeed)} alt={`Avatar ${style}`} width={64} height={64} loading="lazy" className="w-full h-auto" />
                      </button>
                    )
                  })}
                </div>
                <div className="flex flex-wrap gap-2 mt-3">
                  <button
                    type="button"
                    onClick={handleSurprise}
                    className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono inline-flex items-center gap-2"
                  >
                    <Dices className="size-4" aria-hidden />
                    Surpreenda-me
                  </button>
                  <button
                    type="button"
                    onClick={handleSaveImage}
                    disabled={!pendingDiffers || imageBusy}
                    className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
                  >
                    {imageBusy ? (<><Loading inline size={11} /> Salvando…</>) : 'Salvar imagem'}
                  </button>
                  <label className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono inline-flex items-center gap-2 cursor-pointer focus-within:border-mathua-blue focus-within:text-mathua-blue">
                    {photoBusy ? (<><Loading inline size={11} /> Enviando…</>) : 'Enviar foto'}
                    <input
                      type="file"
                      accept="image/png,image/jpeg,image/gif,image/webp"
                      aria-label="Enviar foto de perfil"
                      aria-describedby="photo-limits"
                      className="hidden"
                      disabled={photoBusy}
                      onChange={(e) => { handleUpload(e.target.files?.[0]); e.target.value = '' }}
                    />
                  </label>
                  {settings.avatar_custom && (
                    <button
                      type="button"
                      onClick={handleRemovePhoto}
                      disabled={photoBusy}
                      className="border border-mathua-border text-mathua-secondary hover:border-mathua-red hover:text-mathua-red rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                    >
                      Remover foto
                    </button>
                  )}
                </div>
                {photoMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{photoMsg}</p>}
                {imageMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{imageMsg}</p>}
                <p id="photo-limits" className="text-mathua-muted text-[11px] mt-3">
                  Personagens por <a href="https://www.dicebear.com" target="_blank" rel="noreferrer" className="text-mathua-blue hover:text-mathua-blue-hover">DiceBear</a>. Fotos de até 512 KB.
                </p>
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Alterar senha</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Exige sua senha atual. Esqueceu? Saia e use “Esqueci minha senha?” na página de login.
                </p>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 mt-3">
                  <input
                    type="password"
                    value={cpCurrent}
                    onChange={(e) => setCpCurrent(e.target.value)}
                    placeholder="Senha atual"
                    autoComplete="current-password"
                    aria-label="Senha atual"
                    className="min-w-0 bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
                  />
                  <input
                    type="password"
                    value={cpNew}
                    onChange={(e) => setCpNew(e.target.value)}
                    placeholder="Nova senha"
                    autoComplete="new-password"
                    aria-label="Nova senha"
                    className="min-w-0 bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-sm text-mathua-primary placeholder:text-mathua-muted focus:outline-none focus:border-mathua-blue"
                  />
                </div>
                <button
                  type="button"
                  onClick={handleChangePassword}
                  disabled={cpBusy}
                  className="mt-3 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50 inline-flex items-center gap-2"
                >
                  {cpBusy ? (<><Loading inline size={11} /> Salvando…</>) : 'Alterar senha'}
                </button>
                {cpMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{cpMsg}</p>}
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Contas conectadas</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Entre com qualquer uma delas: e-mails verificados são unidos a esta conta, nunca a uma nova.
                </p>
                <div className="mt-3 space-y-2">
                  {identities.map(id => (
                    <div key={id.provider} className="flex items-center justify-between gap-3 border border-mathua-border px-3 h-10 min-w-0">
                      <span className="font-mono text-xs text-mathua-primary truncate">
                        {OAUTH_LABELS[id.provider as OAuthProvider] ?? id.provider}
                        {id.email && <span className="text-mathua-muted"> · {id.email}</span>}
                      </span>
                      <button
                        type="button"
                        onClick={() => handleDisconnect(id.provider)}
                        disabled={idBusy}
                        className="shrink-0 font-mono text-[11px] text-mathua-muted hover:text-mathua-red disabled:opacity-50"
                      >
                        Desconectar
                      </button>
                    </div>
                  ))}
                  {providers.flatMap(p => connectedSet.has(p) ? [] : [
                    <button
                      type="button"
                      key={p}
                      onClick={() => handleConnect(p)}
                      disabled={idBusy}
                      className="w-full border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-10 text-xs font-mono disabled:opacity-50"
                    >
                      Conectar {OAUTH_LABELS[p]}
                    </button>
                  ])}
                  {providers.length === 0 && (
                    <p className="font-mono text-[11px] text-mathua-muted">Nenhum serviço de login externo configurado neste servidor.</p>
                  )}
                </div>
                {idMsg && <p className="font-mono text-[11px] text-mathua-secondary mt-2">{idMsg}</p>}
              </div>

              <div className="border-t border-mathua-border pt-6 min-w-0">
                <span className="font-mono text-sm text-mathua-primary">Compartilhar com responsável / professor</span>
                <p className="text-mathua-muted text-xs mt-1">
                  Gere um link somente leitura para o progresso, a atividade e os pontos fracos deste estudante.
                </p>
                {shareUrl ? (
                  <div className="mt-3 min-w-0">
                    <input
                      readOnly
                      value={shareUrl}
                      aria-label="Link de compartilhamento"
                      onFocus={e => e.currentTarget.select()}
                      className="w-full bg-mathua-code border border-mathua-border rounded-none h-10 px-3 font-mono text-xs text-mathua-primary focus:outline-none focus:border-mathua-blue min-w-0"
                    />
                    <div className="flex gap-2 mt-2">
                      <button
                        type="button"
                        onClick={() => {
                          const done = () => { setCopied(true); setTimeout(() => setCopied(false), 2000) }
                          if (navigator.clipboard?.writeText) {
                            navigator.clipboard.writeText(shareUrl).then(done).catch(() => done())
                          } else { done() }
                        }}
                        className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono"
                      >
                        {copied ? 'Copiado!' : 'Copiar link'}
                      </button>
                      <button
                        type="button"
                        onClick={() => handleShare(false)}
                        disabled={shareBusy}
                        className="border border-mathua-red text-mathua-red hover:bg-mathua-red hover:text-white rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                      >
                        Desativar compartilhamento
                      </button>
                    </div>
                  </div>
                ) : (
                  <button
                    type="button"
                    onClick={() => handleShare(true)}
                    disabled={shareBusy}
                    className="mt-3 border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none px-4 h-9 text-xs font-mono disabled:opacity-50"
                  >
                    {shareBusy ? 'Gerando…' : 'Ativar link de compartilhamento'}
                  </button>
                )}
              </div>
            </div>

            {saved && (
              <p className="text-mathua-green text-xs text-center mt-4 font-mono">
                Configurações salvas.
              </p>
            )}
            {saveError && (
              <p className="text-mathua-red text-xs text-center mt-4 font-mono">
                {saveError}
              </p>
            )}
          </div>

          <div className="mt-8">
            <DangerZone />
          </div>

          <div className="mt-4">
            <DeleteAccount />
          </div>
        </section>
      </div>

      <Footer />
    </AppShell>
  )
}
