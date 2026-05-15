package handlers

import (
	"fmt"
	"log"

	"github.com/arshedke07/plivo-task/config"
	"github.com/arshedke07/plivo-task/plivox"

	"github.com/gofiber/fiber/v2"
)

// Public domain sample audio — replace with your own hosted MP3 if preferred.
const sampleAudioURL = "https://www.soundhelix.com/examples/mp3/SoundHelix-Song-1.mp3"

// ActionMenu handles GET /ivr/menu/action
// Level 2: prompt caller to press 1 (audio) or 2 (live associate).
// The language is passed as ?lang=en or ?lang=es.
func ActionMenu(c *fiber.Ctx) error {
	cfg := config.C
	lang := c.Query("lang", "en")

	actionURL := fmt.Sprintf("%s/ivr/menu/action/handle?lang=%s", cfg.BaseURL, lang)

	log.Printf("[action] delivering action menu (lang=%s)", lang)
	return sendXML(c, plivox.ActionMenu(actionURL, lang))
}

// ActionHandle handles POST /ivr/menu/action/handle
// Plivo POSTs here with the digit pressed.
//
//	1 → play audio message
//	2 → dial live associate
//	* → re-prompt
func ActionHandle(c *fiber.Ctx) error {
	cfg := config.C
	digit := c.FormValue("Digits")
	lang := c.Query("lang", "en")

	log.Printf("[action] digit: %q (lang=%s)", digit, lang)

	switch digit {
	case "1":
		// Play a publicly accessible MP3
		return sendXML(c, plivox.AudioMessage(sampleAudioURL))

	case "2":
		// Forward to live associate
		return sendXML(c, plivox.ConnectAssociate(cfg.AssociateNumber))

	default:
		// Invalid — re-prompt the same action menu
		actionMenuURL := fmt.Sprintf("%s/ivr/menu/action?lang=%s", cfg.BaseURL, lang)
		return sendXML(c, plivox.ActionInvalid(actionMenuURL))
	}
}
