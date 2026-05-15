package handlers

import (
	"fmt"
	"log"

	"github.com/arshedke07/plivo-task/config"
	"github.com/arshedke07/plivo-task/plivox"

	"github.com/gofiber/fiber/v2"
)

// LangMenu handles GET /ivr/menu/lang
// Level 1: prompt caller to select English (1) or Spanish (2).
func LangMenu(c *fiber.Ctx) error {
	cfg := config.C
	actionURL := fmt.Sprintf("%s/ivr/menu/lang/select", cfg.BaseURL)

	log.Println("[menu] delivering language selection prompt")
	return sendXML(c, plivox.LangMenu(actionURL))
}

// LangSelect handles POST /ivr/menu/lang/select
// Plivo POSTs here with the digit pressed.
// Valid:   1 → English,  2 → Spanish  → proceed to Level 2
// Invalid: anything else → re-prompt
func LangSelect(c *fiber.Ctx) error {
	cfg := config.C
	digit := c.FormValue("Digits")

	log.Printf("[menu] language digit: %q", digit)

	var lang string
	switch digit {
	case "1":
		lang = "en"
	case "2":
		lang = "es"
	default:
		// Invalid input — send back to language menu
		langMenuURL := fmt.Sprintf("%s/ivr/menu/lang", cfg.BaseURL)
		return sendXML(c, plivox.LangInvalid(langMenuURL))
	}

	// Carry the language selection forward as a query param
	actionMenuURL := fmt.Sprintf("%s/ivr/menu/action?lang=%s", cfg.BaseURL, lang)
	return sendXML(c, plivox.Response{Nodes: []any{
		plivox.Redirect{Method: "GET", URL: actionMenuURL},
	}})
}
