// Expected-answer-form microcopy for typed inputs. The server passes the
// concept's grading_type alongside every question; this table turns it into
// a one-line hint plus the right mobile keyboard. Unknown types fall back
// to a generic line, never blank, never a guess at the format.

export interface AnswerFormat {
  hint: string
  inputMode: 'numeric' | 'text'
}

// The server sends the hint and input mode the generator itself declared,
// because the grading type describes the grader and not the answer: "5 R 2",
// "2 sqrt(5)", "4:7", "(0, -2)" and "[[1,2],[3,4]]" are all numeric concepts,
// and a digits-only keypad cannot produce any of them. The type is the
// fallback for payloads that predate the declaration.
export interface QuestionFormatFields {
  grading_type?: string
  answer_hint?: string
  answer_input_mode?: string
}

export function formatForQuestion(q: QuestionFormatFields): AnswerFormat {
  const fallback = formatForGradingType(q.grading_type)
  const hint = q.answer_hint?.trim()
  const mode =
    q.answer_input_mode === 'numeric' || q.answer_input_mode === 'text'
      ? q.answer_input_mode
      : fallback.inputMode
  return { hint: hint || fallback.hint, inputMode: mode }
}

export function formatForGradingType(gradingType?: string): AnswerFormat {
  switch (gradingType) {
    case 'numeric':
      return { hint: 'Responda com um número, fração ou número misto (ex.: 4 1/10)', inputMode: 'numeric' }
    case 'expression':
    case 'polynomial':
      return { hint: 'Responda como uma expressão', inputMode: 'text' }
    case 'symbolic':
      return { hint: 'Responda na forma mais simples', inputMode: 'text' }
    case 'multiple_choice':
      return { hint: 'Selecione uma opção ou digite a letra correspondente', inputMode: 'text' }
    case 'comparison':
      return { hint: 'Responda <, > ou =', inputMode: 'text' }
    case 'ordering':
      return { hint: 'Responda em ordem, separados por ponto e vírgula (;)', inputMode: 'text' }
    case 'tuple':
      return { hint: 'Separe os valores com ponto e vírgula na ordem pedida, ex.: 2; 3 ou (2; 3)', inputMode: 'text' }
    case 'complex':
      return { hint: 'Responda na forma a + bi', inputMode: 'text' }
    default:
      return { hint: 'Responda no formato indicado', inputMode: 'text' }
  }
}
