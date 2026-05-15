package handlers

import (
	"fmt"
	"log"

	"github.com/arshedke07/plivo-task/config"
	"github.com/arshedke07/plivo-task/plivox"

	"github.com/gofiber/fiber/v2"
)

// OTPPrompt handles GET /ivr/otp
// Plivo calls this when the outbound call is answered.
// We respond with pXML that prompts the caller for a 4-digit OTP.
func OTPPrompt(c *fiber.Ctx) error {
	cfg := config.C
	verifyURL := fmt.Sprintf("%s/ivr/otp/verify", cfg.BaseURL)

	log.Println("[otp] delivering OTP prompt")
	return sendXML(c, plivox.OTPPrompt(verifyURL))
}

// OTPVerify handles POST /ivr/otp/verify
// Plivo POSTs here with the digits the caller entered (field: "Digits").
// - Correct OTP → redirect to language menu
// - Wrong OTP   → re-prompt
func OTPVerify(c *fiber.Ctx) error {
	cfg := config.C
	digits := c.FormValue("Digits")

	log.Printf("[otp] received digits: %q (expected: %q)", digits, cfg.OTPSecret)

	if digits == cfg.OTPSecret {
		// ✅ Correct — move to Level 1 menu
		langMenuURL := fmt.Sprintf("%s/ivr/menu/lang", cfg.BaseURL)
		return sendXML(c, plivox.Response{Nodes: []any{
			plivox.Redirect{Method: "GET", URL: langMenuURL},
		}})
	}

	// ❌ Wrong — send back to OTP prompt
	otpURL := fmt.Sprintf("%s/ivr/otp", cfg.BaseURL)
	return sendXML(c, plivox.OTPInvalid(otpURL))
}
