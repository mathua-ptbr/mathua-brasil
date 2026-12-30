package generator

import "strings"

// AnswerFormat is what the learner should type and which keyboard the field
// should offer.
//
// It exists because grading_type describes the *grader*, not the answer. A
// concept declared numeric may be graded by its own Grade method that wants
// "5 R 3", and a symbolic concept may want the word "yes". Deriving the input
// from the type alone put a digits-only keypad in front of answers that could
// not express, and learners reported the questions as broken formatting rather
// than as an input problem, which is exactly what they looked like.
type AnswerFormat struct {
	// Hint is one line under the field naming the syntax.
	Hint string
	// InputMode is "numeric" or "text". Text is the safe default: a text field
	// can accept a number, a numeric keypad cannot accept a letter.
	InputMode string
}

// FormattedGenerator is a Generator that knows the syntax of its own answers.
//
// Optional. A generator that does not implement it gets the default for its
// concept's grading type, which is right for the overwhelming majority. The
// ones that need it are those whose Grade method accepts something the type
// does not describe.
type FormattedGenerator interface {
	Generator
	AnswerFormat() AnswerFormat
}

// DefaultAnswerFormat is the type-based default. These strings are the single
// source for the hint the learner reads: the client no longer keeps its own
// copy, it renders what the server sends and falls back to text.
func DefaultAnswerFormat(gradingType string) AnswerFormat {
	switch gradingType {
	case "numeric":
		return AnswerFormat{
			Hint:      "Responda com um número, fração ou número misto (ex.: 4 1/10)",
			InputMode: "numeric",
		}
	case "expression", "polynomial":
		return AnswerFormat{Hint: "Responda como uma expressão", InputMode: "text"}
	case "symbolic":
		return AnswerFormat{Hint: "Responda na forma mais simples", InputMode: "text"}
	case "multiple_choice":
		return AnswerFormat{Hint: "Digite a resposta exata", InputMode: "text"}
	case "comparison":
		return AnswerFormat{Hint: "Responda <, > ou =", InputMode: "text"}
	case "ordering":
		return AnswerFormat{Hint: "Responda em ordem, separados por ponto e vírgula (;)", InputMode: "text"}
	case "tuple":
		return AnswerFormat{Hint: "Separe os valores com ponto e vírgula na ordem pedida, ex.: 2; 3 ou (2; 3)", InputMode: "text"}
	case "complex":
		return AnswerFormat{Hint: "Responda na forma a + bi", InputMode: "text"}
	case "proof":
		return AnswerFormat{Hint: "Ordene os passos na sequência exigida pela demonstração", InputMode: "text"}
	default:
		return AnswerFormat{Hint: "Responda no formato indicado", InputMode: "text"}
	}
}

// AnswerFormatFor merges a generator's own declaration over the default for its
// type. An empty field in the declaration means "keep the default".
func AnswerFormatFor(gen Generator, gradingType string) AnswerFormat {
	f := DefaultAnswerFormat(gradingType)
	formatted, ok := gen.(FormattedGenerator)
	if !ok {
		return f
	}
	own := formatted.AnswerFormat()
	if strings.TrimSpace(own.Hint) != "" {
		f.Hint = own.Hint
	}
	if own.InputMode != "" {
		f.InputMode = own.InputMode
	}
	return f
}
