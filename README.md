# Parcel Wing Go Example App

A tiny Go web app that demonstrates sending a test email with the official Parcel Wing Go SDK.

It is intentionally small enough to use as both:

1. A real-world smoke test for the Parcel Wing Go SDK.
2. A starter example for developers who want to send their first email from Go.

## What it includes

- Standard-library Go HTTP server
- Official `github.com/parcelwing/parcelwing-go` SDK
- A local browser form for entering an API key, sender, recipient, subject, and message body
- Optional `.env` support without third-party dependencies
- A simple JSON response panel in the UI

## Requirements

- Go 1.22 or newer
- A Parcel Wing API key. Get one for free from the [Parcel Wing](https://parcelwing.com/signup) website
- A verified sending domain in Parcel Wing

## Quick start

```bash
go mod download
go run ./cmd/server
```

Then open:

```text
http://localhost:8080
```

Paste your Parcel Wing API key, fill in the sender and recipient fields, and send a test email.

## Environment variables

Copy the example env file:

```bash
cp .env.example .env
```

Then edit:

```bash
PARCELWING_API_KEY=pw_live_your_api_key_here
PARCELWING_BASE_URL=https://parcelwing.com
PORT=8080
```

The app still lets you override the API key and base URL from the UI. API keys are only used by the local server for the current request and are not stored by the app.

## Project structure

```text
.
├── cmd
│   └── server
│       └── main.go
├── internal
│   └── env
│       └── env.go
├── web
│   ├── static
│   │   └── styles.css
│   └── templates
│       └── index.html
├── .env.example
├── .gitignore
├── go.mod
├── LICENSE
└── README.md
```

## Notes

- The browser posts the form to this local Go server.
- The server creates a Parcel Wing SDK client.
- The SDK queues the email through `client.Emails.Send(...)`.
- This example keeps dependencies minimal by using Go's standard library for the app itself.
