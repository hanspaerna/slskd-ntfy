package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var NtfyURL string
var NtfyPriority string
var NtfyTags string

type HTTPError struct {
	Err  error
	Code int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("code=%d error=%s", e.Code, e.Err.Error())
}

func NewHTTPError(code int, err error) error {
	return &HTTPError{
		Err:  err,
		Code: code,
	}
}

type Event struct {
	ID        string          `json:"id"`
	Timestamp time.Time       `json:"timestamp"`
	Version   int             `json:"version"`
	Type      string          `json:"type"`
	Message   json.RawMessage `json:"message"` // PrivateMessageReceived
}

type MessageDirection int

const MessageDirectionOut MessageDirection = 0
const MessageDirectionIn MessageDirection = 1

type PrivateMessage struct {
	Timestamp      time.Time        `json:"timestamp"`      // The UTC timestamp of the message.
	ID             int              `json:"id"`             // The unique message id, used to acknowledge receipt.
	Username       string           `json:"username"`       // The username of the remote user.
	Direction      MessageDirection `json:"direction"`      // Gets or sets the message direction.
	Message        string           `json:"message"`        // The message.
	IsAcknowledged bool             `json:"isAcknowledged"` // A value indicating whether the message has been acknowledged.
	WasReplayed    bool             `json:"wasReplayed"`    // A value indicating whether the message has was replayed by the server.
}

func TextResponse(w http.ResponseWriter, message string) error {
	_, err := w.Write([]byte(message))
	return err
}

func RouteHandler(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	logLine := fmt.Sprintf("> %s %s %s -> ", req.RemoteAddr, req.Method, req.RequestURI)

	err := WebhookHandler(w, req)
	if err != nil {
		code := http.StatusInternalServerError
		message := err.Error()
		if herr, ok := err.(*HTTPError); ok {
			code = herr.Code
			message = herr.Err.Error()
		} else {
			if errors.As(err, &herr) {
				code = herr.Code
			}
		}

		w.WriteHeader(code)
		w.Write([]byte(message))

		logLine += fmt.Sprintf("%d %s", code, message)
	} else {
		logLine += "200"
	}

	fmt.Println(logLine)
}

func WebhookHandler(w http.ResponseWriter, req *http.Request) error {
	if req.Method == http.MethodGet {
		return TextResponse(w, "hello fellow user!\nadd this endpoint to your slskd configuration")
	} else if req.Method != http.MethodPost {
		return NewHTTPError(http.StatusBadRequest, fmt.Errorf("bad bad request method >:(\nexpected POST, got %s", req.Method))
	}

	if contentType := req.Header.Get("content-type"); !strings.Contains(contentType, "application/json") {
		return NewHTTPError(http.StatusBadRequest, fmt.Errorf("expected json content type, got %q", contentType))
	}

	// probaby there could be used some library to prevent double unmarshal, but this webhook handler is small anyway

	decoder := json.NewDecoder(req.Body)

	var event Event
	err := decoder.Decode(&event)
	if err != nil {
		return fmt.Errorf("parse event json: %w", err)
	}

	switch event.Type {
	case "PrivateMessageReceived":
		if err = PrivateMessageReceivedHandler(req.Context(), event, decoder); err != nil {
			return fmt.Errorf("private message received handler: %w", err)
		}

		w.WriteHeader(http.StatusOK)
		return nil
	default:
		fmt.Printf("! unknown event type %q received, responding 200 anyway\n", event.Type)
		w.WriteHeader(http.StatusOK)
		return nil
	}
}

func PrivateMessageReceivedHandler(ctx context.Context, event Event, decoder *json.Decoder) error {
	if event.Version != 0 {
		return fmt.Errorf("uncompatible version %d (expected) != %d (actual)", 0, event.Version)
	}

	var msg PrivateMessage
	json.Unmarshal(event.Message, &msg)

	fmt.Printf("+ new message: %s - %s: %s\n", msg.Timestamp.Format(time.DateTime), msg.Username, msg.Message)

	req, err := http.NewRequestWithContext(ctx, "POST", NtfyURL, strings.NewReader(msg.Message))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}

	req.Header.Set("Title", msg.Username)

	if NtfyPriority != "" {
		req.Header.Set("Priority", NtfyPriority)
	}

	if NtfyTags != "" {
		req.Header.Set("Tags", NtfyTags)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("post ntfy message: %w", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		data, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("read error response from ntfy: %w", err)
		}

		return fmt.Errorf("post ntfy message failed code=%d: %s", res.StatusCode, string(data))
	}

	fmt.Printf("+ message was successfully sent to %s\n", NtfyURL)
	return nil
}

func ParseNtfyConfig() {
	topicURL := os.Getenv("NTFY_URL")
	NtfyPriority = os.Getenv("NTFY_PRIORITY")
	NtfyTags = os.Getenv("NTFY_TAGS")

	if topicURL == "" {
		panic("no NTFY_URL was provided. example: ntfy.sh/dog-ate-my-homework-abcdefg")
	}

	if !strings.Contains(topicURL, "://") {
		topicURL = "https://" + topicURL
	}

	u, err := url.Parse(topicURL)
	if err != nil {
		panic(fmt.Sprintf("bad NTFY_URL was given %q: %s", os.Getenv("NTFY_URL"), err.Error()))
	}

	NtfyURL = u.String()
}

func main() {
	http.HandleFunc("/webhook", RouteHandler)

	ParseNtfyConfig()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":3210"
	}

	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		panic(fmt.Sprintf("unable to resolve %q addr", addr))
	}

	if host == "" {
		host = "localhost"
	}

	target := net.JoinHostPort(host, port)

	fmt.Printf("- http server listens on %s address\n", addr)
	fmt.Printf("- add http://%s/webhook to your slskd configuration\n", target)

	http.ListenAndServe(addr, nil)
}
