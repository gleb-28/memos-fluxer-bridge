package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Log levels
const (
	LOG_DEBUG = iota
	LOG_INFO
	LOG_ERROR
)

// Environment variables
var (
	port                = getEnv("PORT", "8080")
	fluxerURL           = os.Getenv("FLUXER_WEBHOOK_URL")
	memosSecret         = os.Getenv("MEMOS_SECRET")
	memosBaseURL        = os.Getenv("MEMOS_BASE_URL")
	allowedEvents       = os.Getenv("ALLOWED_EVENTS")
	allowedCreators     = os.Getenv("ALLOWED_CREATORS")
	allowedVisibilities = os.Getenv("ALLOWED_VISIBILITIES")

	showFullContent = getEnv("SHOW_FULL_CONTENT", "false") == "true"
	logLevel        = parseLogLevel(getEnv("LOG_LEVEL", "INFO"))
)

func main() {
	if fluxerURL == "" {
		log.Fatal("FLUXER_WEBHOOK_URL environment variable is required")
	}

	http.HandleFunc("/health", healthCheck)
	http.HandleFunc("/", handleWebhook)

	log.Printf("🚀 Memos-to-Fluxer bridge listening on port %s", port)
	log.Printf("📊 Log level: %s", getEnv("LOG_LEVEL", "INFO"))
	if memosBaseURL != "" {
		log.Printf("🔗 Base URL configured: %s", memosBaseURL)
	}

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func parseLogLevel(level string) int {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return LOG_DEBUG
	case "ERROR":
		return LOG_ERROR
	default:
		return LOG_INFO
	}
}

func logDebug(format string, v ...interface{}) {
	if logLevel <= LOG_DEBUG {
		log.Printf("[DEBUG] "+format, v...)
	}
}

func logInfo(format string, v ...interface{}) {
	if logLevel <= LOG_INFO {
		log.Printf("[INFO] "+format, v...)
	}
}

func logError(format string, v ...interface{}) {
	log.Printf("[ERROR] "+format, v...)
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read the raw body (needed for signature verification)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	logDebug("Raw payload: %s", string(body))

	// Verify Memos Signature (Standard Webhooks format)
	if memosSecret != "" {
		if err := verifySignature(r, body); err != nil {
			logError("Signature verification failed: %v", err)
			http.Error(w, "Invalid signature", http.StatusForbidden)
			return
		}
	}

	// Parse Memos JSON
	var memosPayload struct {
		ActivityType string `json:"activityType"`
		Creator      string `json:"creator"`
		Memo         struct {
			ID         int    `json:"id"`
			Name       string `json:"name"`
			Content    string `json:"content"`
			Snippet    string `json:"snippet"`
			Visibility int    `json:"visibility"`

			RelationList []struct {
				MemoId int    `json:"memoId"`
				Memo   string `json:"memo"`
				Type   string `json:"type"`
			} `json:"relationList"`
		} `json:"memo"`
	}

	if err := json.Unmarshal(body, &memosPayload); err != nil {
		logError("Failed to parse JSON: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	logDebug("Parsed - ID: %d, Name: %s, Creator: %s, Type: %s",
		memosPayload.Memo.ID, memosPayload.Memo.Name, memosPayload.Creator, memosPayload.ActivityType)

	// 1. Filter by Event Type (normalize by stripping prefixes)
	if allowedEvents != "" {
		normalizedEvent := memosPayload.ActivityType
		normalizedEvent = strings.TrimPrefix(normalizedEvent, "memos.memo.")
		normalizedEvent = strings.TrimPrefix(normalizedEvent, "memo.")

		if !contains(strings.Split(allowedEvents, ","), normalizedEvent) {
			logDebug("Ignoring event type: %s", normalizedEvent)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":0}`))
			return
		}
	}

	// 2. Filter by Creator (normalize by stripping "users/")
	if allowedCreators != "" {
		normalizedCreator := strings.TrimPrefix(memosPayload.Creator, "users/")
		if !contains(strings.Split(allowedCreators, ","), normalizedCreator) {
			logDebug("Ignoring creator: %s", normalizedCreator)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":0}`))
			return
		}
	}

	// Filter by Visibility
	if allowedVisibilities != "" {
		if !containsInt(strings.Split(allowedVisibilities, ","), memosPayload.Memo.Visibility) {
			logDebug("Ignoring visibility: %d", memosPayload.Memo.Visibility)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":0}`))
			return
		}
	}

	// Clean up username
	displayName := strings.TrimPrefix(memosPayload.Creator, "users/")
	if displayName == "" {
		displayName = "Unknown"
	}

	// Human-Readable Event Name (e.g., "memos.memo.deleted" -> "deleted")
	eventType := memosPayload.ActivityType
	eventType = strings.TrimPrefix(eventType, "memos.memo.")
	eventType = strings.TrimPrefix(eventType, "memo.")

	// Capitalize the first letter
	if len(eventType) > 0 {
		eventType = strings.ToUpper(eventType[:1]) + eventType[1:]
	}

	if eventType == "Comment.created" {
		eventType = "New Comment"
	}

	// Choose an emoji based on the event
	emoji := "📝"
	if eventType == "Deleted" {
		emoji = "🗑️"
	} else if eventType == "Updated" {
		emoji = "✏️"
	} else if eventType == "New Comment" {
		emoji = "💬"
	}

	// Get content based on setting
	content := memosPayload.Memo.Snippet
	if showFullContent {
		content = memosPayload.Memo.Content
	}
	if content == "" {
		content = "_This memo has been deleted._"
	}

	// Link Generation (Parent memo for comments, or the memo itself)
	targetMemoSlug := getMemoSlug(memosPayload.Memo.Name, memosPayload.Memo.ID)
	isComment := strings.Contains(memosPayload.ActivityType, "comment.created")

	if isComment {
		for _, rel := range memosPayload.Memo.RelationList {
			if rel.Type == "COMMENT" {
				parentSlug := getMemoSlug(rel.Memo, rel.MemoId)
				if parentSlug != "" {
					targetMemoSlug = parentSlug
				}
				break
			}
		}
	}

	logDebug("Link debug - targetMemoSlug: %s, memosBaseURL: %s", targetMemoSlug, memosBaseURL)

	// Generate the link if we have a base URL and an targetMemoSlug
	link := ""
	if eventType != "Deleted" && memosBaseURL != "" && targetMemoSlug != "" {
		linkText := "View Memo"
		if isComment {
			linkText = "View Memo Comment"
		}

		link = fmt.Sprintf("\n🔗 [%s](%s/memos/%s)\n\n", linkText, memosBaseURL, targetMemoSlug)
		logDebug("Generated link: %s", link)
	} else {
		logDebug("No link generated - eventType: %s, memosBaseURL empty: %v, targetMemoSlug: %s", eventType, memosBaseURL == "", targetMemoSlug)
	}

	// Build the final Fluxer message
	fluxerContent := fmt.Sprintf("%s **%s** by %s:\n%s%s", emoji, eventType, displayName, content, link)

	fluxerPayload := map[string]string{
		"content": fluxerContent,
	}

	fluxerJSON, _ := json.Marshal(fluxerPayload)

	// Send to Fluxer
	resp, err := http.Post(fluxerURL, "application/json", bytes.NewBuffer(fluxerJSON))
	if err != nil {
		logError("Failed to send to Fluxer: %v", err)

		http.Error(w, "Fluxer error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		logInfo("Sent [%s] from %s to Fluxer", memosPayload.ActivityType, displayName)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":0}`))
	} else {
		logError("Fluxer returned status %d", resp.StatusCode)

		http.Error(w, "Fluxer rejected payload", http.StatusBadGateway)
	}
}

// VerifySignature checks the Standard Webhooks HMAC-SHA256 signature from Memos
func verifySignature(r *http.Request, body []byte) error {
	msgID := r.Header.Get("webhook-id")
	msgTimestamp := r.Header.Get("webhook-timestamp")
	msgSignature := r.Header.Get("webhook-signature")

	if msgID == "" || msgTimestamp == "" || msgSignature == "" {
		return fmt.Errorf("missing signature headers")
	}

	// Memos secret usually starts with "whsec_", we need the base64 part
	secretBase64 := strings.TrimPrefix(memosSecret, "whsec_")
	secret, err := base64.StdEncoding.DecodeString(secretBase64)
	if err != nil {
		return fmt.Errorf("invalid secret base64: %w", err)
	}

	signedContent := fmt.Sprintf("%s.%s.%s", msgID, msgTimestamp, string(body))

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signedContent))
	expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// Memos sends "v1,signature"
	parts := strings.SplitN(msgSignature, ",", 2)
	if len(parts) != 2 || parts[0] != "v1" {
		return fmt.Errorf("invalid signature format")
	}

	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}

// getMemoSlug extracts the ULID string (e.g., "7f8yy...") or falls back to integer ID for older Memos versions
func getMemoSlug(name string, id int) string {
	if strings.HasPrefix(name, "memos/") {
		return strings.TrimPrefix(name, "memos/")
	}
	if id > 0 {
		return strconv.Itoa(id)
	}
	return ""
}

func contains(slice []string, item string) bool {
	item = strings.TrimSpace(item)
	for _, s := range slice {
		if strings.TrimSpace(s) == item {
			return true
		}
	}
	return false
}

func containsInt(slice []string, item int) bool {
	itemStr := strconv.Itoa(item)
	for _, s := range slice {
		if strings.TrimSpace(s) == itemStr {
			return true
		}
	}
	return false
}

// extractID gets the integer ID from either an int or a "memos/123" string
func extractID(name string, id int) int {
	if id > 0 {
		return id
	}
	if strings.HasPrefix(name, "memos/") {
		fmt.Sscanf(name, "memos/%d", &id)
	}
	return id
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
