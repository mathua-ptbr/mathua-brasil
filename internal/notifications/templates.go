package notifications

import (
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/storage"
)

// ReviewReminderText is the in-app and email body for a due-review nudge. It is
// plain text on purpose: the in-app feed renders it as text, and the mailer
// turns line breaks into paragraphs.
func ReviewReminderText(due int) (title, body string) {
	if due == 1 {
		return "Há uma revisão pendente", "Você tem uma revisão pendente. Uma sessão curta evita que ela acumule."
	}
	return "Há revisões pendentes", fmt.Sprintf("Você tem %d revisões pendentes. Uma sessão curta evita que elas acumulem.", due)
}

// StudyReminderText is the nudge for a learner's chosen study day. It names no
// count because the generator does not know what the learner intends to study,
// and a reminder that guesses wrong is worse than one that does not guess.
func StudyReminderText() (title, body string) {
	return "Hoje é dia de estudo", "Você escolheu hoje para estudar. Uma sessão curta mantém sua sequência em dia."
}

// XPMilestoneText marks an XP threshold. Only the highest crossed threshold is
// passed here, so the copy never lists the ones below it.
func XPMilestoneText(xp int) (title, body string) {
	return fmt.Sprintf("%d XP alcançados", xp), fmt.Sprintf("Você já acumulou %d XP no total. O próximo marco está logo adiante no mesmo caminho.", xp)
}

// MasteryMilestoneText marks a mastered-concept count. Concepts are the unit
// that matters, so the copy talks about them rather than about points.
func MasteryMilestoneText(mastered int) (title, body string) {
	if mastered == 1 {
		return "Primeiro conceito dominado", "Você dominou seu primeiro conceito. O próximo se apoia no que você acabou de demonstrar."
	}
	return fmt.Sprintf("%d conceitos dominados", mastered), fmt.Sprintf("Você já domina %d conceitos. Continue no ritmo que funcionar melhor para você.", mastered)
}

// InactivityText invites a learner back after an absence. It states the length
// of the absence because a learner who thinks it has been a few days deserves
// to know it has been longer.
func InactivityText(days int) (title, body string) {
	if days == 1 {
		return "Que tal uma sessão rápida?", "Faz um dia desde sua última sessão. Uma revisão já basta para retomar o ritmo."
	}
	return "Que tal uma sessão rápida?", fmt.Sprintf("Faz %d dias desde sua última sessão. Uma revisão já basta para retomar o ritmo.", days)
}

// ReminderEmail renders the email body for one delivery job. Every link is
// absolute, the direct action comes first, and the unsubscribe link is the
// final line so it is never hidden behind a preference page. The action label
// depends on the kind, because "Start reviewing" is wrong on a study reminder.
func ReminderEmail(job storage.NotificationDeliveryJob, actionLabel, actionURL, settingsURL, unsubscribeURL string) string {
	name := strings.TrimSpace(job.StudentName)
	greeting := "Olá,"
	if name != "" {
		greeting = "Olá, " + name + ","
	}
	if strings.TrimSpace(actionLabel) == "" {
		actionLabel = "Abrir Mathua"
	}
	lines := []string{
		greeting,
		job.Body,
		actionLabel + ": " + actionURL,
		"Configurações de notificação: " + settingsURL,
		"Cancelar inscrição de notificações por e-mail: " + unsubscribeURL,
	}
	return strings.Join(lines, "\r\n\r\n") + "\r\n"
}

// DigestEmail renders one message that lists every notification the learner
// has waiting. Each item names its own action so the reader can pick, and the
// shared settings and unsubscribe links stay at the end.
func DigestEmail(studentName string, jobs []storage.NotificationDeliveryJob, frontendURL, settingsURL, unsubscribeURL string) string {
	name := strings.TrimSpace(studentName)
	greeting := "Olá,"
	if name != "" {
		greeting = "Olá, " + name + ","
	}
	lines := []string{
		greeting,
		fmt.Sprintf("Você tem %d notificações pendentes.", len(jobs)),
	}
	for _, job := range jobs {
		title := strings.TrimSpace(job.Title)
		if title == "" {
			title = defaultDigestTitle(job.Kind)
		}
		lines = append(lines, title, job.Body,
			ReminderActionLabel(job.Kind)+": "+digestActionURL(job, frontendURL))
	}
	lines = append(lines,
		"Configurações de notificação: "+settingsURL,
		"Cancelar inscrição de notificações por e-mail: "+unsubscribeURL,
	)
	return strings.Join(lines, "\r\n\r\n") + "\r\n"
}

func digestActionURL(job storage.NotificationDeliveryJob, frontendURL string) string {
	href := strings.TrimSpace(job.Href)
	if href == "" {
		href = "/review"
	}
	if frontendURL == "" {
		return href
	}
	return frontendURL + href
}

func defaultDigestTitle(kind string) string {
	switch kind {
	case ReviewKind:
		return "Há revisões pendentes"
	case StudyKind:
		return "Uma sessão de estudo está esperando"
	case MilestoneKind:
		return "Marco alcançado"
	case InactivityKind:
		return "Que tal uma sessão rápida?"
	default:
		return "Atualização do Mathua"
	}
}

// ReminderActionLabel maps a notification kind to the label shown before the
// action link. An unknown kind falls back to a neutral label rather than to a
// review label that would be wrong.
func ReminderActionLabel(kind string) string {
	switch kind {
	case ReviewKind:
		return "Começar a revisar"
	case StudyKind:
		return "Começar a estudar"
	case MilestoneKind:
		return "Ver seu progresso"
	case InactivityKind:
		return "Iniciar uma sessão rápida"
	default:
		return "Abrir Mathua"
	}
}
