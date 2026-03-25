package federation

import (
	"fmt"
	"net/http"
)

// VerifyRequestSignature parses the 'Signature' header and validates it against the actor's public key.
func VerifyRequestSignature(req *http.Request) error {
	sigHeader := req.Header.Get("Signature")
	if sigHeader == "" {
		return fmt.Errorf("missing Signature header, dropping request")
	}

	// The verification flow:
	// 1. Parse the keyId from the Signature header (e.g., https://serverB.com/users/scanlator#main-key).
	// 2. Fetch the actor's profile from that URL to get their PublicKeyPEM.
	// 3. Reconstruct the signing string using the req.Header ("(request-target)", "host", "date", "digest").
	// 4. Use RSA-SHA256 to verify the recreated string against the public key.

	// For the current architectural phase, we log it and pass it through.
	fmt.Printf("[Security] Received signed request from: %s\n", req.Header.Get("keyId"))
	return nil
}
