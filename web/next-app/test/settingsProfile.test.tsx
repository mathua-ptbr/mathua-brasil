import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const pushMock = vi.fn()
const getSettingsMock = vi.fn()
const updateSettingsMock = vi.fn()
const updateProfileNameMock = vi.fn()
const changePasswordMock = vi.fn()
const uploadAvatarMock = vi.fn()
const deleteAvatarMock = vi.fn()
const getIdentitiesMock = vi.fn()
const deleteIdentityMock = vi.fn()
const createLinkTokenMock = vi.fn()
const requestEmailVerificationMock = vi.fn()
const startOAuthLoginMock = vi.fn()
const getNotificationPreferencesMock = vi.fn()
const updateNotificationPreferencesMock = vi.fn()
const listPushDevicesMock = vi.fn()

let mockUser: { student_id: string; name: string; username: string } | null = {
  student_id: 's1',
  name: 'Ada',
  username: 'ada',
}
const setUserInfoMock = vi.fn((info: typeof mockUser) => {
  mockUser = info
})

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: pushMock }),
}))

vi.mock('../lib/api', () => ({
  getSettings: (...a: unknown[]) => getSettingsMock(...a),
  updateSettings: (...a: unknown[]) => updateSettingsMock(...a),
  getNotificationPreferences: (...a: unknown[]) => getNotificationPreferencesMock(...a),
  updateNotificationPreferences: (...a: unknown[]) => updateNotificationPreferencesMock(...a),
  listPushDevices: (...a: unknown[]) => listPushDevicesMock(...a),
  revokePushDevice: () => Promise.resolve(),
  updateProfileName: (...a: unknown[]) => updateProfileNameMock(...a),
  changePassword: (...a: unknown[]) => changePasswordMock(...a),
  getIdentities: (...a: unknown[]) => getIdentitiesMock(...a),
  deleteIdentity: (...a: unknown[]) => deleteIdentityMock(...a),
  createLinkToken: (...a: unknown[]) => createLinkTokenMock(...a),
  requestEmailVerification: (...a: unknown[]) => requestEmailVerificationMock(...a),
  uploadAvatar: (...a: unknown[]) => uploadAvatarMock(...a),
  deleteAvatar: (...a: unknown[]) => deleteAvatarMock(...a),
  getConfig: () => Promise.resolve({ providers: ['google', 'github'] }),
  startOAuthLogin: (...a: unknown[]) => startOAuthLoginMock(...a),
  OAUTH_LABELS: { google: 'Google', github: 'GitHub', facebook: 'Facebook', microsoft: 'Microsoft', apple: 'Apple' },
  avatarImageUrl: () => 'https://x/avatar',
  enableShare: vi.fn(),
  disableShare: vi.fn(),
  getScores: () => Promise.resolve({ daily_xp_goal: 10 }),
  getDestinations: () => Promise.resolve([]),
  getEstimate: () => Promise.reject(new Error('offline')),
  savePlan: vi.fn(),
  getCurrentPlan: () => Promise.resolve({ plan: null }),
  getMe: () => Promise.resolve({ student_id: 's1', name: 'A', has_password: true }),
  deleteAccount: vi.fn(),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
  getUserInfo: () => mockUser,
  getGuestId: () => '',
  setUserInfo: (info: typeof mockUser) => setUserInfoMock(info),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import SettingsPage from '../app/settings/page'
import { DICEBEAR_STYLES } from '../lib/dicebear'

const defaultNotificationPrefs = {
  student_id: 's1',
  email_enabled: false,
  in_app_enabled: true,
  reviews_enabled: true,
  study_enabled: false,
  milestones_enabled: true,
  inactivity_enabled: false,
  preferred_time_min: 1080,
  study_days: '',
  study_time_min: 1080,
  timezone: 'UTC',
  quiet_start_min: 1320,
  quiet_end_min: 420,
  paused_until: null,
  created_at: '2026-11-01T00:00:00Z',
  updated_at: '2026-11-01T00:00:00Z',
}

describe('Settings Profile section', () => {
  beforeEach(() => {
    mockUser = { student_id: 's1', name: 'Ada', username: 'ada' }
    getSettingsMock.mockReset().mockResolvedValue({})
    getIdentitiesMock.mockReset().mockResolvedValue([])
    deleteIdentityMock.mockReset().mockResolvedValue(undefined)
    createLinkTokenMock.mockReset().mockResolvedValue('linktok')
    requestEmailVerificationMock.mockReset().mockResolvedValue(undefined)
    startOAuthLoginMock.mockClear()
    updateSettingsMock.mockReset().mockResolvedValue(undefined)
    updateProfileNameMock.mockReset().mockImplementation(async (name: string) => ({ student_id: 's1', name }))
    changePasswordMock.mockReset().mockResolvedValue(undefined)
    uploadAvatarMock.mockReset().mockResolvedValue(undefined)
    deleteAvatarMock.mockReset().mockResolvedValue(undefined)
    getNotificationPreferencesMock.mockReset().mockResolvedValue(defaultNotificationPrefs)
    updateNotificationPreferencesMock.mockReset().mockImplementation(async (prefs: typeof defaultNotificationPrefs) => prefs)
    listPushDevicesMock.mockReset().mockResolvedValue([])
    setUserInfoMock.mockClear()
  })

  // jsdom lacks implicit form submission: clicking a submit button does not
  // fire submit. Submit the enclosing form directly instead.
  const submitForm = (el: HTMLElement) => {
    const form = el.closest('form')
    if (!form) throw new Error('expected a form ancestor')
    fireEvent.submit(form)
  }


  it('says when push is on with no registered device', async () => {
    getNotificationPreferencesMock.mockResolvedValue({
      ...defaultNotificationPrefs,
      push_enabled: true,
      digest: 'immediate',
    })
    render(<SettingsPage />)
    expect(await screen.findByText(/Nenhum dispositivo está registrado para push/)).toBeTruthy()
  })

  it('prefills the display name and saves it', async () => {
    render(<SettingsPage />)
    const input = await screen.findByLabelText('Nome de exibição')
    expect((input as HTMLInputElement).value).toBe('Ada')
    fireEvent.change(input, { target: { value: '  Ada Lovelace  ' } })
    submitForm(screen.getByText('Salvar perfil'))
    await waitFor(() => expect(updateProfileNameMock).toHaveBeenCalledWith('Ada Lovelace', ''))
    expect(setUserInfoMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'Ada Lovelace', username: 'ada' }))
    expect(await screen.findByText('Perfil salvo.')).toBeInTheDocument()
  })

  it('saves recovery email alongside the name', async () => {
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Nome de exibição'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText(/E-mail de recuperação/, { exact: false }), { target: { value: 'ada@example.com' } })
    submitForm(screen.getByText('Salvar perfil'))
    await waitFor(() => expect(updateProfileNameMock).toHaveBeenCalledWith('Ada', 'ada@example.com'))
  })

  it('surfaces a taken-email rejection instead of the generic error', async () => {
    updateProfileNameMock.mockRejectedValue(Object.assign(new Error('Update profile failed: 409: email already in use'), { status: 409, serverMessage: 'email already in use' }))
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Nome de exibição'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText(/E-mail de recuperação/, { exact: false }), { target: { value: 'taken@example.com' } })
    submitForm(screen.getByText('Salvar perfil'))
    expect(await screen.findByText('email already in use')).toBeInTheDocument()
  })

  it('changes the password with current verification', async () => {
    changePasswordMock.mockReset().mockResolvedValue(undefined)
    render(<SettingsPage />)
    fireEvent.change(await screen.findByLabelText('Senha atual'), { target: { value: 'Engine!n1' } })
    fireEvent.change(screen.getByLabelText('Nova senha'), { target: { value: 'N3w!passw' } })
    fireEvent.click(screen.getByRole('button', { name: 'Alterar senha' }))
    await waitFor(() => expect(changePasswordMock).toHaveBeenCalledWith('Engine!n1', 'N3w!passw'))
    expect(await screen.findByText('Senha alterada.')).toBeInTheDocument()
  })

  it('renders one gallery button per curated style', async () => {
    render(<SettingsPage />)
    await screen.findByText('Escolha um personagem')
    for (const style of DICEBEAR_STYLES) {
      expect(screen.getByRole('button', { name: `Escolher personagem ${style}` })).toBeInTheDocument()
    }
  })

  it('Surprise me re-seeds the whole grid to the new character', async () => {
    render(<SettingsPage />)
    await screen.findByText('Escolha um personagem')
    const before = screen.getByRole('button', { name: 'Escolher personagem bottts' }).querySelector('img')!.getAttribute('src')!
    expect(before).toContain('seed=s1')
    fireEvent.click(screen.getByRole('button', { name: /surpreenda-me/i }))
    await screen.findByText(/ainda não salva/)
    const after = screen.getByRole('button', { name: 'Escolher personagem bottts' }).querySelector('img')!.getAttribute('src')!
    expect(after).not.toBe(before)
    // Every tile shows the same new character in a different outfit.
    const seed = new URL(after).searchParams.get('seed')!
    expect(seed.length).toBeGreaterThan(0)
    for (const style of ['pixel-art', 'lorelei', 'micah']) {
      const src = screen.getByRole('button', { name: `Escolher personagem ${style}` }).querySelector('img')!.getAttribute('src')!
      expect(new URL(src).searchParams.get('seed')).toBe(seed)
    }
  })

  it('picking an outfit after Surprise keeps the new character', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: /surpreenda-me/i }))
    await screen.findByText(/ainda não salva/)
    const surpriseSeed = new URL(
      screen.getByRole('button', { name: 'Escolher personagem bottts' }).querySelector('img')!.getAttribute('src')!,
    ).searchParams.get('seed')!
    fireEvent.click(screen.getByRole('button', { name: 'Escolher personagem pixel-art' }))
    fireEvent.click(screen.getByRole('button', { name: 'Salvar imagem' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    expect(updateSettingsMock.mock.calls[0][0].avatar_dicebear).toEqual({ style: 'pixel-art', seed: surpriseSeed })
  })

  it('Surprise me stages a preview without saving, Save image persists it', async () => {
    getSettingsMock.mockResolvedValue({ avatar_preset: 3 })
    render(<SettingsPage />)
    const surprise = await screen.findByRole('button', { name: /surpreenda-me/i })
    // U+1F3B2 as an escape: a literal here would be exactly the emoji this asserts is gone,
    // and the repo's no-emoji guard (test/noEmoji.test.ts) scans test files too.
    expect(surprise.textContent).not.toMatch(/\u{1F3B2}/u)
    expect(surprise.querySelector('svg')).not.toBeNull()
    fireEvent.click(surprise)
    expect(await screen.findByText(/ainda não salva/)).toBeInTheDocument()
    expect(updateSettingsMock).not.toHaveBeenCalled()
    const save = screen.getByRole('button', { name: 'Salvar imagem' })
    expect(save).toBeEnabled()
    fireEvent.click(save)
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    const saved = updateSettingsMock.mock.calls[0][0]
    expect(saved.avatar_dicebear.style).toMatch(/^[a-z0-9-]+$/)
    expect(saved.avatar_dicebear.seed.length).toBeGreaterThan(0)
    expect(saved).not.toHaveProperty('avatar_preset')
    expect(await screen.findByText('Imagem salva.')).toBeInTheDocument()
  })

  it('gallery pick stages without saving until Save image', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Escolher personagem bottts' }))
    expect(await screen.findByText(/ainda não salva/)).toBeInTheDocument()
    expect(updateSettingsMock).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Salvar imagem' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalled())
    expect(updateSettingsMock.mock.calls[0][0].avatar_dicebear.style).toBe('bottts')
  })

  it('Save image is disabled with nothing staged', async () => {
    render(<SettingsPage />)
    await screen.findByText('Escolha um personagem')
    expect(screen.getByRole('button', { name: 'Salvar imagem' })).toBeDisabled()
  })

  it('failed save keeps the staged pick and shows an error', async () => {
    updateSettingsMock.mockRejectedValue(new Error('offline'))
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Escolher personagem bottts' }))
    fireEvent.click(screen.getByRole('button', { name: 'Salvar imagem' }))
    expect(await screen.findByText(/Verifique sua conexão/)).toBeInTheDocument()
    expect(screen.getByText(/ainda não salva/)).toBeInTheDocument()
  })

  it('rejects oversize uploads client-side without calling the API', async () => {
    render(<SettingsPage />)
    await screen.findByText('Escolha um personagem')
    const input = document.querySelector('input[type="file"]') as HTMLInputElement
    const big = new File([new Uint8Array(600 * 1024)], 'big.png', { type: 'image/png' })
    fireEvent.change(input, { target: { files: [big] } })
    expect(await screen.findByText(/no máximo 512 KB/)).toBeInTheDocument()
    expect(uploadAvatarMock).not.toHaveBeenCalled()
  })

  it('shows Remove photo only when a custom photo is set', async () => {
    getSettingsMock.mockResolvedValue({ avatar_custom: true })
    render(<SettingsPage />)
    expect(await screen.findByText('Remover foto')).toBeInTheDocument()
  })

  it('lists connected accounts and disconnects', async () => {
    getIdentitiesMock.mockResolvedValue([{ provider: 'github', email: 'ada@example.com' }])
    render(<SettingsPage />)
    expect(await screen.findByText(/GitHub/)).toBeInTheDocument()
    fireEvent.click(screen.getByText('Desconectar'))
    await waitFor(() => expect(deleteIdentityMock).toHaveBeenCalledWith('github'))
  })

  it('connect starts a link-token OAuth dance', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Conectar GitHub' }))
    await waitFor(() => expect(createLinkTokenMock).toHaveBeenCalled())
    expect(startOAuthLoginMock).toHaveBeenCalledWith('github', { intent: 'link', linkToken: 'linktok' })
  })

  it('prompts email verification for unverified addresses', async () => {
    mockUser = { student_id: 's1', name: 'Ada', username: 'ada', email: 'ada@example.com', email_verified: false } as never
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Verificar e-mail' }))
    await waitFor(() => expect(requestEmailVerificationMock).toHaveBeenCalled())
    expect(await screen.findByText(/verifique sua caixa de entrada/)).toBeInTheDocument()
  })

  // Leaderboard privacy is a three-way choice, not a switch: the middle option
  // exists so a learner can compete without being named. The default must be the
  // behaviour that predates the setting, and the value has to reach the same
  // settings blob the server reads to anonymise the rows.
  it('offers three leaderboard privacy choices with the name shown by default', async () => {
    render(<SettingsPage />)
    const named = await screen.findByRole('button', { name: 'Mostrar meu nome' })
    expect(named).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Mostrar como anônimo' })).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByRole('button', { name: 'Desativar rankings' })).not.toHaveAttribute('aria-pressed')
    // The description names what the middle choice looks like on the board and
    // what the last one costs, rather than leaving three labels to guess at.
    expect(screen.getByText(/O modo anônimo dá a você um nome aleatório/)).toBeInTheDocument()
    expect(screen.getByText(/remove o ranking da navegação/)).toBeInTheDocument()
  })

  it('saves the anonymous choice and keeps the rest of the settings blob', async () => {
    getSettingsMock.mockResolvedValue({ show_timer: true, leaderboard_privacy: 'named' })
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Mostrar como anônimo' }))
    await waitFor(() =>
      expect(updateSettingsMock).toHaveBeenCalledWith({ show_timer: true, leaderboard_privacy: 'anonymous' }),
    )
    expect(screen.getByRole('button', { name: 'Mostrar como anônimo' })).toHaveAttribute('aria-pressed', 'true')
    expect(await screen.findByText('Configurações salvas.')).toBeInTheDocument()
  })

  it('saves the hidden choice, which the server reads to drop the name and the nav entry', async () => {
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Desativar rankings' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalledWith({ leaderboard_privacy: 'hidden' }))
    expect(await screen.findByRole('button', { name: 'Ativar rankings' })).toBeInTheDocument()
  })

  it('turns leaderboards back on from the same control', async () => {
    getSettingsMock.mockResolvedValue({ leaderboard_privacy: 'hidden' })
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Ativar rankings' }))
    await waitFor(() => expect(updateSettingsMock).toHaveBeenCalledWith({ leaderboard_privacy: 'named' }))
    expect(await screen.findByRole('button', { name: 'Mostrar meu nome' })).toHaveAttribute('aria-pressed', 'true')
  })

  // Optimistic UI is only safe if it can be undone. Unlike the timer switch,
  // this value also removes a navigation destination, so a failed save has to
  // put the previous choice back rather than leave the app claiming a state the
  // server never stored.
  it('saves the in-app notification preference through the Phase 1 API', async () => {
    render(<SettingsPage />)
    const toggle = await screen.findByRole('switch', { name: 'Alternar notificações no aplicativo' })
    fireEvent.click(toggle)
    await waitFor(() =>
      expect(updateNotificationPreferencesMock).toHaveBeenCalledWith(
        expect.objectContaining({ student_id: 's1', in_app_enabled: false }),
      ),
    )
  })

  it('reverts the privacy choice when the save fails', async () => {
    updateSettingsMock.mockRejectedValue(new Error('offline'))
    render(<SettingsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Desativar rankings' }))
    expect(await screen.findByText(/Verifique sua conexão/)).toBeInTheDocument()
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Mostrar meu nome' })).toHaveAttribute('aria-pressed', 'true'),
    )
    expect(screen.getByRole('button', { name: 'Desativar rankings' })).not.toHaveAttribute('aria-pressed')
  })
})
