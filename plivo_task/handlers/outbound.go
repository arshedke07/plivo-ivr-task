package handlers

import (
	"fmt"
	"log"

	"github.com/arshedke07/plivo-task/config"

	"github.com/gofiber/fiber/v2"
	plivo "github.com/plivo/plivo-go/v7"
)

// OutboundRequest is the JSON body accepted by POST /outbound-call
type OutboundRequest struct {
	// To is the E.164 phone number to call, e.g. "+14155552671"
	To string `json:"to"`
}

// InitiateCall handles POST /outbound-call
// It uses the Plivo API to place an outbound call.
// When the callee answers, Plivo will hit BASE_URL/ivr/otp as the answer URL.
func InitiateCall(c *fiber.Ctx) error {
	var req OutboundRequest
	if err := c.BodyParser(&req); err != nil || req.To == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "field 'to' is required"})
	}

	cfg := config.C

	// Build the answer URL — Plivo GETs this when the call is answered
	answerURL := fmt.Sprintf("%s/ivr/otp", cfg.BaseURL)

	client, err := plivo.NewClient(cfg.AuthID, cfg.AuthToken, &plivo.ClientOptions{})
	if err != nil {
		log.Printf("[outbound] failed to create Plivo client: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create Plivo client"})
	}

	resp, err := client.Calls.Create(plivo.CallCreateParams{
		From:         cfg.FromNumber,
		To:           req.To,
		AnswerURL:    answerURL,
		AnswerMethod: "GET",
	})
	if err != nil {
		log.Printf("[outbound] Plivo API error: %v", err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": fmt.Sprintf("Plivo error: %v", err)})
	}

	log.Printf("[outbound] call initiated → UUID: %s", resp.RequestUUID)
	return c.JSON(fiber.Map{
		"message":      "Call initiated",
		"request_uuid": resp.RequestUUID,
		"to":           req.To,
	})
}
