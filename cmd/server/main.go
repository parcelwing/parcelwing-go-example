package main

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	parcelwing "github.com/parcelwing/parcelwing-go"
	"github.com/parcelwing/parcelwing-go-example/internal/env"
)

type pageData struct {
	APIKey  string
	BaseURL string
}

type sendRequest struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseUrl"`
	From    string `json:"from"`
	To      string `json:"to"`
	ReplyTo string `json:"replyTo"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
}

type sendResponse struct {
	OK        bool        `json:"ok"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Status    int         `json:"status,omitempty"`
	Type      string      `json:"type,omitempty"`
	Code      string      `json:"code,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
	Details   interface{} `json:"details,omitempty"`
}

func main() {
	if err := env.LoadDotEnv(".env"); err != nil {
		log.Printf("warning: could not load .env: %v", err)
	}

	baseURL := getenv("PARCELWING_BASE_URL", "https://parcelwing.com")
	port := getenv("PORT", "8080")

	tmpl := template.Must(template.ParseFiles("web/templates/index.html"))

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		data := pageData{
			APIKey:  os.Getenv("PARCELWING_API_KEY"),
			BaseURL: baseURL,
		}

		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Could not render page.", http.StatusInternalServerError)
			log.Printf("template error: %v", err)
		}
	})

	mux.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, sendResponse{
				OK:      false,
				Message: "Method not allowed.",
			})
			return
		}

		var input sendRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeJSON(w, http.StatusBadRequest, sendResponse{
				OK:      false,
				Message: "Invalid JSON request body.",
			})
			return
		}

		input.APIKey = firstNonEmpty(input.APIKey, os.Getenv("PARCELWING_API_KEY"))
		input.BaseURL = firstNonEmpty(input.BaseURL, baseURL, "https://parcelwing.com")

		if err := validate(input); err != nil {
			writeJSON(w, http.StatusBadRequest, sendResponse{
				OK:      false,
				Message: err.Error(),
			})
			return
		}

		client, err := parcelwing.New(input.APIKey, parcelwing.WithBaseURL(input.BaseURL))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, sendResponse{
				OK:      false,
				Message: err.Error(),
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		recipients := splitRecipients(input.To)
		sendInput := parcelwing.EmailSendRequest{
			From:    input.From,
			To:      recipients,
			Subject: input.Subject,
			Text:    input.Text,
		}

		if strings.TrimSpace(input.HTML) != "" {
			sendInput.HTML = input.HTML
		}

		if strings.TrimSpace(input.ReplyTo) != "" {
			sendInput.ReplyTo = input.ReplyTo
		}

		result, err := client.Emails.Send(ctx, sendInput)
		if err != nil {
			var pwErr *parcelwing.Error
			if errors.As(err, &pwErr) {
				writeJSON(w, statusOrDefault(pwErr.Status, http.StatusBadGateway), sendResponse{
					OK:        false,
					Message:   pwErr.Message,
					Status:    pwErr.Status,
					Type:      string(pwErr.Type),
					Code:      pwErr.Code,
					RequestID: pwErr.RequestID,
					Details:   pwErr.Details,
				})
				return
			}

			writeJSON(w, http.StatusBadGateway, sendResponse{
				OK:      false,
				Message: err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusOK, sendResponse{
			OK:      true,
			Message: "Email queued successfully.",
			Data:    result,
		})
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Parcel Wing Go example running at http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}

func validate(input sendRequest) error {
	if strings.TrimSpace(input.APIKey) == "" {
		return errors.New("API key is required")
	}

	if strings.TrimSpace(input.From) == "" {
		return errors.New("from is required")
	}

	if strings.TrimSpace(input.To) == "" {
		return errors.New("to is required")
	}

	if strings.TrimSpace(input.Subject) == "" {
		return errors.New("subject is required")
	}

	if strings.TrimSpace(input.Text) == "" && strings.TrimSpace(input.HTML) == "" {
		return errors.New("text or html is required")
	}

	return nil
}

func splitRecipients(value string) []string {
	parts := strings.Split(value, ",")
	recipients := make([]string, 0, len(parts))

	for _, part := range parts {
		recipient := strings.TrimSpace(part)
		if recipient != "" {
			recipients = append(recipients, recipient)
		}
	}

	return recipients
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func getenv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}

func statusOrDefault(status int, fallback int) int {
	if status >= 100 && status <= 599 {
		return status
	}

	return fallback
}
