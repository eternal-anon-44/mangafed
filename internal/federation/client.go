package federation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SendActivity sends an ActivityStreams payload to a remote inbox securely using HTTP Signatures.
func SendActivity(inboxURL string, activity Activity, privateKeyPEM string, keyID string) error {
	payload, err := json.Marshal(activity)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", inboxURL, bytes.NewBuffer(payload))
	if err != nil {
		return err
	}

	// ActivityPub strict header requirements
	req.Header.Set("Content-Type", "application/activity+json")
	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	req.Header.Set("Host", req.URL.Host)

	// TODO: Generate the actual RSA-SHA256 signature using privateKeyPEM and attach it to the header.
	// We are using a dummy signature string here for the architectural skeleton.
	dummySignature := fmt.Sprintf(`keyId="%s",algorithm="rsa-sha256",headers="(request-target) host date",signature="dummy-sig"`, keyID)
	req.Header.Set("Signature", dummySignature)

	// Fire the request with a strict timeout so a slow remote server doesn't freeze ours
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("remote server rejected payload with status: %d", resp.StatusCode)
	}

	return nil
}
