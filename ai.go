package main

import "strings"

type TicketAIResult struct {
	Category         string
	Priority         string
	AISummary        string
	AISuggestedReply string
}

func analyzeTicket(title, description string) TicketAIResult {
	descLower := strings.ToLower(description)

	category := "support"
	if strings.Contains(descLower, "error") || strings.Contains(descLower, "bug") || strings.Contains(descLower, "exception") {
		category = "bug"
	} else if strings.Contains(descLower, "feature") || strings.Contains(descLower, "nuevo") || strings.Contains(descLower, "mejora") {
		category = "feature"
	}

	priority := "low"
	if strings.Contains(descLower, "no funciona") || strings.Contains(descLower, "caído") || strings.Contains(descLower, "down") {
		priority = "high"
	} else if strings.Contains(descLower, "lento") || strings.Contains(descLower, "demora") {
		priority = "medium"
	}

	aiSummary := "Ticket sobre '" + title + "'. Descripción resumida: " + truncate(description, 180)
	aiReply := "Hola, gracias por tu reporte. Estamos revisando el problema y te avisaremos apenas tengamos novedades."

	return TicketAIResult{
		Category:         category,
		Priority:         priority,
		AISummary:        aiSummary,
		AISuggestedReply: aiReply,
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
