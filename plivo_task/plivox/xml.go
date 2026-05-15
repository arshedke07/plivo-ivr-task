// Package plivox builds Plivo XML (pXML) responses.
// Plivo calls your webhook and expects an XML body that tells it what to do next.
package plivox

import (
	"encoding/xml"
	"fmt"
)

// ── Top-level Response wrapper ──────────────────────────────────────────────

type Response struct {
	XMLName xml.Name `xml:"Response"`
	Nodes   []any    `xml:",any"`
}

// Render serialises the Response to an XML string with the XML declaration.
func (r Response) Render() (string, error) {
	b, err := xml.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", fmt.Errorf("plivox: marshal error: %w", err)
	}
	return xml.Header + string(b), nil
}

// ── Verb structs ─────────────────────────────────────────────────────────────

// Speak plays text-to-speech to the caller.
type Speak struct {
	XMLName  xml.Name `xml:"Speak"`
	Voice    string   `xml:"voice,attr,omitempty"`
	Language string   `xml:"language,attr,omitempty"`
	Loop     int      `xml:"loop,attr,omitempty"`
	Text     string   `xml:",chardata"`
}

// GetDigits collects DTMF input from the caller and POSTs to Action.
// IMPORTANT: Plivo requires <Speak> to be a sibling BEFORE <GetDigits>,
// NOT nested inside it. So the Response nodes must be: [Speak, GetDigits].
type GetDigits struct {
	XMLName     xml.Name `xml:"GetDigits"`
	Action      string   `xml:"action,attr"`
	Method      string   `xml:"method,attr,omitempty"`
	NumDigits   int      `xml:"numDigits,attr,omitempty"`
	Timeout     int      `xml:"timeout,attr,omitempty"`
	Retries     int      `xml:"retries,attr,omitempty"`
	FinishOnKey string   `xml:"finishOnKey,attr,omitempty"`
}

// Play streams an audio file (MP3/WAV) to the caller.
type Play struct {
	XMLName xml.Name `xml:"Play"`
	Loop    int      `xml:"loop,attr,omitempty"`
	URL     string   `xml:",chardata"`
}

// Dial forwards the call to another number.
type Dial struct {
	XMLName xml.Name `xml:"Dial"`
	Number  string   `xml:"Number"`
}

// Redirect transfers call control to another webhook URL.
type Redirect struct {
	XMLName xml.Name `xml:"Redirect"`
	Method  string   `xml:"method,attr,omitempty"`
	URL     string   `xml:",chardata"`
}

// Hangup ends the call.
type Hangup struct {
	XMLName xml.Name `xml:"Hangup"`
}

// ── Convenience builders ─────────────────────────────────────────────────────

// OTPPrompt returns a Response that asks the caller to enter their 4-digit OTP.
// Structure: <Speak> then <GetDigits> as siblings.
func OTPPrompt(actionURL string) Response {
	return Response{Nodes: []any{
		Speak{
			Voice: "WOMAN",
			Text:  "Welcome to InspireWorks. Please enter your 4-digit passcode followed by the hash key.",
		},
		GetDigits{
			Action:    actionURL,
			Method:    "POST",
			NumDigits: 4,
			Timeout:   10,
			Retries:   1,
		},
		// Fallback if no digits entered at all
		Speak{Voice: "WOMAN", Text: "We did not receive your input. Goodbye."},
		Hangup{},
	}}
}

// OTPInvalid returns a Response that tells the caller the OTP was wrong and redirects back.
func OTPInvalid(otpURL string) Response {
	return Response{Nodes: []any{
		Speak{Voice: "WOMAN", Text: "Incorrect passcode. Please try again."},
		Redirect{Method: "GET", URL: otpURL},
	}}
}

// LangMenu returns a Response prompting language selection.
func LangMenu(actionURL string) Response {
	return Response{Nodes: []any{
		Speak{
			Voice: "WOMAN",
			Text:  "Authentication successful. Please select your language. Press 1 for English. Press 2 for Spanish.",
		},
		GetDigits{
			Action:    actionURL,
			Method:    "POST",
			NumDigits: 1,
			Timeout:   10,
			Retries:   1,
		},
		Speak{Voice: "WOMAN", Text: "We did not receive your input. Goodbye."},
		Hangup{},
	}}
}

// LangInvalid returns a Response that re-prompts on bad language input.
func LangInvalid(langMenuURL string) Response {
	return Response{Nodes: []any{
		Speak{Voice: "WOMAN", Text: "Invalid selection. Please try again."},
		Redirect{Method: "GET", URL: langMenuURL},
	}}
}

// ActionMenu returns a Response prompting the action selection in the chosen language.
func ActionMenu(actionURL, lang string) Response {
	var text string
	if lang == "es" {
		text = "Por favor seleccione una opción. Presione 1 para escuchar un mensaje. Presione 2 para hablar con un asociado."
	} else {
		text = "Please select an option. Press 1 to hear an audio message. Press 2 to connect to a live associate."
	}
	return Response{Nodes: []any{
		Speak{
			Voice: "WOMAN",
			Text:  text,
		},
		GetDigits{
			Action:    actionURL,
			Method:    "POST",
			NumDigits: 1,
			Timeout:   10,
			Retries:   1,
		},
		Speak{Voice: "WOMAN", Text: "We did not receive your input. Goodbye."},
		Hangup{},
	}}
}

// AudioMessage returns a Response that plays a public MP3 then hangs up.
func AudioMessage(mp3URL string) Response {
	return Response{Nodes: []any{
		Speak{Voice: "WOMAN", Text: "Please listen to the following message."},
		Play{URL: mp3URL},
		Speak{Voice: "WOMAN", Text: "Thank you. Goodbye."},
		Hangup{},
	}}
}

// ConnectAssociate returns a Response that dials the associate number.
func ConnectAssociate(number string) Response {
	return Response{Nodes: []any{
		Speak{Voice: "WOMAN", Text: "Connecting you to a live associate. Please hold."},
		Dial{Number: number},
	}}
}

// ActionInvalid returns a Response that re-prompts on a bad action input.
func ActionInvalid(actionMenuURL string) Response {
	return Response{Nodes: []any{
		Speak{Voice: "WOMAN", Text: "Invalid selection. Please try again."},
		Redirect{Method: "GET", URL: actionMenuURL},
	}}
}
