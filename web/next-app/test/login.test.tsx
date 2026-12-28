import { describe, it, expect, beforeEach, beforeAll, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

beforeAll(() => {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: () => {},
      removeListener: () => {},
      addEventListener: () => {},
      removeEventListener: () => {},
      dispatchEvent: () => false,
    }),
  })
})

const pushMock = vi.fn()
const signupMock = vi.fn()
const loginMock = vi.fn()
const validateTokenMock = vi.fn()
const getConfigMock = vi.fn()
const requestResetMock = vi.fn()
const completeResetMock = vi.fn()

// Mutable because one test needs a `?reset=` link, and the mock factory is
// hoisted above the test body.
const paramsRef = vi.hoisted(() => ({ current: new URLSearchParams() }))

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: pushMock }),
  usePathname: () => '/login',
  useSearchParams: () => paramsRef.current,
}))

vi.mock('../lib/api', () => ({
  signup: (...a: unknown[]) => signupMock(...a),
  login: (...a: unknown[]) => loginMock(...a),
  validateToken: (...a: unknown[]) => validateTokenMock(...a),
  requestPasswordReset: (...a: unknown[]) => requestResetMock(...a),
  completePasswordReset: (...a: unknown[]) => completeResetMock(...a),
  startOAuthLogin: vi.fn(),
  OAUTH_LABELS: { google: 'Google', github: 'GitHub', facebook: 'Facebook', microsoft: 'Microsoft', discord: 'Discord', apple: 'Apple' },
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  // BottomTabs (rendered by the page) pulls these via lib/dicebear.
  getSettings: vi.fn(() => Promise.resolve({})),
  updateSettings: vi.fn(() => Promise.resolve(undefined)),
  avatarImageUrl: vi.fn(() => ''),
  API_BASE: '',
}))

// The login page renders no Header, Footer or BottomTabs, so neither is mocked
// here. Those mocks existed to keep app chrome out of the assertions; with the
// chrome gone from the page they would mock modules the page no longer imports,
// which passes for the wrong reason and hides a reintroduced import.

import LoginPage from '../app/login/page'

describe('LoginPage', () => {
  beforeEach(() => {
    localStorage.clear()
    paramsRef.current = new URLSearchParams()
    pushMock.mockClear()
    signupMock.mockClear()
    loginMock.mockClear()
    validateTokenMock.mockClear()
    requestResetMock.mockReset().mockResolvedValue(undefined)
    completeResetMock.mockReset()
    getConfigMock.mockReset().mockResolvedValue({ auth_enabled: true })
  })

  // jsdom lacks implicit form submission: clicking a submit button does not
  // fire submit. Submit the enclosing form directly instead.
  const submitForm = (el: HTMLElement) => {
    const form = el.closest('form')
    if (!form) throw new Error('expected a form ancestor')
    fireEvent.submit(form)
  }

  it('requires username and password on login and does not call the API', () => {
    render(<LoginPage />)
    submitForm(screen.getByTestId("auth-submit"))
    expect(screen.getByText('Informe o nome de usuário')).toBeInTheDocument()
    expect(screen.getByText('Informe a senha')).toBeInTheDocument()
    expect(loginMock).not.toHaveBeenCalled()
  })

  it('rejects a weak signup password with the policy message', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'abc' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(
      screen.getByText('A senha precisa de pelo menos 8 caracteres, um número, um caractere especial')
    ).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('clears field errors live after a failed attempt', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'abc' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText('A senha precisa de pelo menos 8 caracteres, um número, um caractere especial')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    expect(screen.queryByText(/Password needs/)).not.toBeInTheDocument()
  })

  it('submits a valid signup with trimmed values', () => {
    signupMock.mockResolvedValue({ token: 't', student_id: 's1', name: 'Ada', diagnostic_completed: true })
    validateTokenMock.mockResolvedValue({ valid: true })
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: '  Ada  ' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: '  ada  ' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: '  Ada@Example.com  ' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(signupMock).toHaveBeenCalledWith('Ada', 'ada', 'Engine!n1', 'Ada@Example.com', undefined, '')
  })

  it('passes the guest id to signup and clears the guest identity', async () => {
    localStorage.setItem('mathua_guest_id', 'guest_abc')
    localStorage.setItem('mathua_guest_token', 'guest-token')
    signupMock.mockResolvedValue({ token: 't', student_id: 'guest_abc', name: 'Ada', diagnostic_completed: true })
    validateTokenMock.mockResolvedValue({ valid: true })
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    await waitFor(() => expect(signupMock).toHaveBeenCalledWith('Ada', 'ada', 'Engine!n1', 'ada@example.com', 'guest_abc', ''))
    expect(localStorage.getItem('mathua_guest_id')).toBeNull()
    expect(localStorage.getItem('mathua_guest_token')).toBeNull()
  })

  it('requires an email on signup', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText('Informe seu e-mail')).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('rejects a malformed signup email', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'not-an-email' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText('Informe um e-mail válido')).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('toggles password visibility with the eye button', () => {
    render(<LoginPage />)
    const pw = screen.getByLabelText('Senha') as HTMLInputElement
    expect(pw.type).toBe('password')
    fireEvent.click(screen.getByRole('button', { name: 'Mostrar senha' }))
    expect(pw.type).toBe('text')
    fireEvent.click(screen.getByRole('button', { name: 'Ocultar senha' }))
    expect(pw.type).toBe('password')
  })

  it('rejects passwords whose only special is a non-ASCII letter (server parity)', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'abcdé123' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText(/um caractere especial/)).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('rejects overlong passwords at the bcrypt boundary', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: `${'a1!'.repeat(25)}` } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText(/no máximo 72 caracteres/)).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('rejects invalid usernames on signup', () => {
    render(<LoginPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Cadastrar' }))
    fireEvent.change(screen.getByLabelText('Nome'), { target: { value: 'Ada' } })
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ab' } })
    fireEvent.change(screen.getByLabelText('E-mail'), { target: { value: 'ada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText('O nome de usuário deve ter entre 3 e 20 caracteres')).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'bad name!' } })
    submitForm(screen.getByRole('button', { name: 'Criar conta' }))
    expect(screen.getByText(/pode conter apenas letras/)).toBeInTheDocument()
    expect(signupMock).not.toHaveBeenCalled()
  })

  it('routes to profile after a valid login', async () => {
    loginMock.mockResolvedValue({ token: 't', student_id: 's1', name: 'Ada', diagnostic_completed: true })
    validateTokenMock.mockResolvedValue({ valid: true })
    render(<LoginPage />)
    fireEvent.change(screen.getByLabelText('Nome de usuário'), { target: { value: 'ada' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'Engine!n1' } })
    submitForm(screen.getByTestId('auth-submit'))
    await waitFor(() => expect(pushMock).toHaveBeenCalledWith('/profile'))
  })

  it('shows a disabled notice when the server has auth disabled', async () => {
    getConfigMock.mockResolvedValue({ auth_enabled: false })
    render(<LoginPage />)
    expect(await screen.findByText(/As contas estão desativadas neste servidor/)).toBeInTheDocument()
    expect(screen.getByTestId('auth-submit')).toBeDisabled()
  })

  it('forgot flow sends a reset request with anti-enumeration copy', async () => {
    render(<LoginPage />)
    fireEvent.click(await screen.findByText('Esqueceu a senha?'))
    fireEvent.change(screen.getByLabelText('Nome de usuário ou e-mail'), { target: { value: 'ada' } })
    submitForm(screen.getByText('Enviar link de redefinição'))
    await waitFor(() => expect(requestResetMock).toHaveBeenCalledWith('ada'))
    expect(await screen.findByText(/link de redefinição foi enviado/)).toBeInTheDocument()
  })

  it('renders one button per configured provider and hides Apple', async () => {
    getConfigMock.mockResolvedValue({ auth_enabled: true, providers: ['google', 'github', 'facebook', 'discord', 'apple'] })
    render(<LoginPage />)
    // Google shares the grid with the others; it is not a separate branch.
    expect(await screen.findByRole('button', { name: 'Continuar com Google' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Continuar com GitHub' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Continuar com Facebook' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Continuar com Discord' })).toBeInTheDocument()
    // Apple is not offered, so a config that lists it still must not render it.
    expect(screen.queryByRole('button', { name: 'Continuar com Apple' })).toBeNull()
  })

  it('shows the reset form even when a session is already stored', async () => {
    // A reset link opened in a browser that already holds a token used to be
    // redirected to the profile, leaving the password unchanged.
    paramsRef.current = new URLSearchParams('reset=abc123')
    localStorage.setItem('mathua_token', 'existing-session')
    validateTokenMock.mockResolvedValue({ valid: true })
    render(<LoginPage />)
    expect(await screen.findByLabelText('Nova senha')).toBeInTheDocument()
    expect(validateTokenMock).not.toHaveBeenCalled()
    expect(pushMock).not.toHaveBeenCalled()
  })
})
