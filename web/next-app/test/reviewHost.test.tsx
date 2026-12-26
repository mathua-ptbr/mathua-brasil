import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import ReviewHost from '../app/review/ReviewHost'
import { startReviewSession, submitReviewAnswer } from '../lib/api'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, startReviewSession: vi.fn(), submitReviewAnswer: vi.fn() }
})

const Q1 = {
  concept_id: 'arith.add.single',
  concept_name: 'Single-digit addition',
  question: '2 + 3 = ?',
  is_review: true,
  attempt_id: 'a1',
}

const Q2 = {
  concept_id: 'arith.sub.single',
  concept_name: 'Single-digit subtraction',
  question: '8 - 3 = ?',
  is_review: true,
  attempt_id: 'a2',
}

function result(correct: boolean, xp: number) {
  return {
    correct,
    feedback: correct ? 'Correct!' : 'Not quite.',
    new_status: 'PRACTICING',
    // Always present on a graded answer: the server sends the authoritative evidence score
    // and band so no client has to compute its own.
    evidence_score: 0.42,
    evidence_band: 'building',
    explanation: '',
    streak: 1,
    required_streak: 2,
    xp,
    expected_answer: '5',
  }
}

beforeEach(() => {
  vi.mocked(startReviewSession).mockResolvedValue({ student_id: 's1', session_id: 'r1', question: Q1 })
  vi.mocked(submitReviewAnswer).mockReset()
})

describe('ReviewHost', () => {
  it('starts a review run and shows the first question', async () => {
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Iniciar revisão/ }))
    expect(await screen.findByText('2 + 3 = ?')).toBeTruthy()
    expect(screen.getByText('Questão de revisão 1')).toBeTruthy()
    const lesson = screen.getByRole('link', { name: /Ler a lição/ })
    expect(lesson.getAttribute('href')).toBe('/learn?concept=arith.add.single')
  })

  it('answers, advances manually, then completes with a score', async () => {
    vi.mocked(submitReviewAnswer)
      .mockResolvedValueOnce({ result: result(true, 5), next_question: Q2, done: false })
      .mockResolvedValueOnce({ result: result(true, 5), next_question: null, done: true })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Iniciar revisão/ }))
    await screen.findByText('2 + 3 = ?')

    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Verificar resposta' }))
    expect(await screen.findByText('✓ Correto!')).toBeTruthy()

    // Manual advance: staged next question reveals on Next.
    fireEvent.click(screen.getByRole('button', { name: 'Próxima →' }))
    expect(await screen.findByText('8 - 3 = ?')).toBeTruthy()
    expect(screen.getByText('Questão de revisão 2')).toBeTruthy()

    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Verificar resposta' }))
    expect(await screen.findByText('Revisão concluída', {}, { timeout: 3000 })).toBeTruthy()
    expect(screen.getByText('2/2 corretas')).toBeTruthy()
    expect(submitReviewAnswer).toHaveBeenCalledTimes(2)
    // attempt_id rides along for grading.
    expect(vi.mocked(submitReviewAnswer).mock.calls[0][3]).toBe('a1')
    expect(vi.mocked(submitReviewAnswer).mock.calls[1][3]).toBe('a2')
  })

  it('shows the caught-up empty state when nothing is due', async () => {
    vi.mocked(startReviewSession).mockResolvedValue({ student_id: 's1', session_id: 'r1', question: null })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Iniciar revisão/ }))
    expect(await screen.findByText('Tudo em dia')).toBeTruthy()
  })

  it('surfaces submit failures with retry', async () => {
    vi.mocked(submitReviewAnswer).mockRejectedValueOnce(Object.assign(new Error('boom'), { status: 503 }))
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Iniciar revisão/ }))
    await screen.findByText('2 + 3 = ?')
    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Verificar resposta' }))
    expect(await screen.findByText(/The server is restarting/)).toBeTruthy()
  })

  it('tells the learner to restart when the review session is gone', async () => {
    vi.mocked(submitReviewAnswer).mockRejectedValueOnce(
      Object.assign(new Error('review session is no longer active; restart the review'), { status: 409 }),
    )
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Iniciar revisão/ }))
    await screen.findByText('2 + 3 = ?')
    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Verificar resposta' }))

    expect(await screen.findByText('Esta sessão de revisão não está mais ativa.')).toBeTruthy()
    expect(screen.getByText(/O servidor não registrou esta resposta/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Reiniciar revisão' })).toBeTruthy()
  })
})
