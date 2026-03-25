package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"mangafed/internal/federation"

	"github.com/gin-gonic/gin"
)

type FederationHandler struct {
	Domain string
}

func (h *FederationHandler) WebFinger(c *gin.Context) {
	resource := c.Query("resource")
	if resource == "" || !strings.HasPrefix(resource, "acct:") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource query"})
		return
	}

	parts := strings.Split(strings.TrimPrefix(resource, "acct:"), "@")
	if len(parts) != 2 || parts[1] != h.Domain {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found on this domain"})
		return
	}
	username := parts[0]

	actorID := fmt.Sprintf("https://%s/users/%s", h.Domain, username)

	resp := federation.WebFingerResource{
		Subject: resource,
		Links: []federation.WebFingerLink{
			{
				Rel:  "self",
				Type: "application/activity+json",
				Href: actorID,
			},
		},
	}

	c.Data(http.StatusOK, "application/jrd+json", marshalJSON(resp))
}

func (h *FederationHandler) GetActor(c *gin.Context) {
	username := c.Param("username")
	dummyPublicKeyPEM := "-----BEGIN PUBLIC KEY-----\n...\n-----END PUBLIC KEY-----"
	actorID := fmt.Sprintf("https://%s/users/%s", h.Domain, username)

	actor := federation.Actor{
		Context: []string{
			"https://www.w3.org/ns/activitystreams",
			"https://w3id.org/security/v1",
		},
		ID:                actorID,
		Type:              "Person",
		PreferredUsername: username,
		Inbox:             fmt.Sprintf("%s/inbox", actorID),
		Outbox:            fmt.Sprintf("%s/outbox", actorID),
		PublicKey: federation.PublicKey{
			ID:           fmt.Sprintf("%s#main-key", actorID),
			Owner:        actorID,
			PublicKeyPem: dummyPublicKeyPEM,
		},
	}

	c.Data(http.StatusOK, "application/activity+json", marshalJSON(actor))
}

func marshalJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

// Inbox receives activities from other servers (Follows, Announces, etc.)
func (h *FederationHandler) Inbox(c *gin.Context) {
	// 1. Verify the HTTP Signature
	if err := federation.VerifyRequestSignature(c.Request); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid HTTP Signature: " + err.Error()})
		return
	}

	// 2. Parse the Activity JSON
	var activity federation.Activity
	if err := c.ShouldBindJSON(&activity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ActivityStreams JSON payload"})
		return
	}

	// 3. Process the Activity based on its Type
	switch activity.Type {
	case "Follow":
		fmt.Printf("[Federation] Received Follow request from %s\n", activity.Actor)
		// TODO: Save to manga_follows table, then send an "Accept" activity back
	case "Announce":
		fmt.Printf("[Federation] Received new chapter announcement from %s\n", activity.Actor)
		// TODO: Parse the attached IPFS hash and save to the chapters table
	case "Undo":
		fmt.Printf("[Federation] Received Undo (unfollow) from %s\n", activity.Actor)
		// TODO: Remove from manga_follows table
	default:
		fmt.Printf("[Federation] Unhandled activity type: %s\n", activity.Type)
	}

	// ActivityPub dictates returning 202 Accepted for successfully received inbox messages
	c.Status(http.StatusAccepted)
}
