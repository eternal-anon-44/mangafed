package federation

import (
	"fmt"
	"mangafed/internal/models"
)

// BroadcastNewChapter alerts all federated followers that a new chapter dropped.
func BroadcastNewChapter(domain string, uploaderUsername string, chapter *models.Chapter) {
	// In a production environment, you would query the manga_follows table here
	// to get the Inbox URLs of every remote user following this specific Manga.

	actorID := fmt.Sprintf("https://%s/users/%s", domain, uploaderUsername)
	activityID := fmt.Sprintf("https://%s/chapters/%s/activity", domain, chapter.ID.String())

	// We format this as a standard ActivityPub Note so platforms like Mastodon can read it too
	activity := Activity{
		Context: []string{"https://www.w3.org/ns/activitystreams"},
		ID:      activityID,
		Type:    "Announce",
		Actor:   actorID,
		Object: map[string]interface{}{
			"type":    "Note",
			"id":      fmt.Sprintf("https://%s/chapters/%s", domain, chapter.ID.String()),
			"content": fmt.Sprintf("New chapter %.1f uploaded! Read it here: ipfs://%s", chapter.ChapterNumber, chapter.IPFSDirectoryHash),
		},
	}

	// Dummy target representing a remote server for demonstration
	remoteInbox := "https://remote-mangafed-instance.com/inbox"

	fmt.Printf("[Broadcaster] Announcing Chapter %.1f to network...\n", chapter.ChapterNumber)

	// Fire it off to the client
	// We pass the actorID + "#main-key" so the receiving server knows which public key to fetch to verify us
	err := SendActivity(remoteInbox, activity, "dummy-private-key", actorID+"#main-key")
	if err != nil {
		fmt.Printf("[Broadcaster] Failed to send to %s: %v\n", remoteInbox, err)
	} else {
		fmt.Printf("[Broadcaster] Successfully announced to %s\n", remoteInbox)
	}
}
