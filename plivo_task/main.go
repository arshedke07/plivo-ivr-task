package main

import (
	"fmt"
	"log"

	"github.com/arshedke07/plivo-task/config"
	"github.com/arshedke07/plivo-task/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Load configuration from .env / environment
	config.Load()
	cfg := config.C

	app := fiber.New(fiber.Config{
		AppName: "InspireWorks IVR",
	})

	// Request logger
	app.Use(logger.New())

	// ── Static UI ─────────────────────────────────────────────────────────────
	// Serves the trigger page at http://localhost:PORT/
	app.Static("/", "./static")

	// ── Outbound call trigger ─────────────────────────────────────────────────
	// POST /outbound-call  {"to": "+14155552671"}
	app.Post("/outbound-call", handlers.InitiateCall)

	// ── IVR webhooks (called by Plivo, not the browser) ───────────────────────

	// Level 0 — OTP Authentication
	app.Get("/ivr/otp", handlers.OTPPrompt)         // answer URL; delivers OTP prompt
	app.Post("/ivr/otp/verify", handlers.OTPVerify) // validates digits entered

	// Level 1 — Language Selection
	app.Get("/ivr/menu/lang", handlers.LangMenu)           // prompts language choice
	app.Post("/ivr/menu/lang/select", handlers.LangSelect) // handles 1/2 press

	// Level 2 — Action Selection
	app.Get("/ivr/menu/action", handlers.ActionMenu)           // prompts action choice
	app.Post("/ivr/menu/action/handle", handlers.ActionHandle) // handles 1/2 press

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🚀  InspireWorks IVR server listening on %s", addr)
	log.Printf("📡  Webhook base URL: %s", cfg.BaseURL)
	log.Printf("🌐  Open http://localhost%s to trigger a call", addr)

	if err := app.Listen(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
