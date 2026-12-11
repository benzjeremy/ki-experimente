package bot

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/benzjeremy/novacord/internal/database"
	"github.com/bwmarrin/discordgo"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDeploymentStopsOnPreflightAndDeletionErrors(t *testing.T) {
	for _, allowPermissions := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing permissions", true: "delete rejected"}[allowPermissions], func(t *testing.T) {
			session, err := discordgo.New("Bot test-only")
			if err != nil {
				t.Fatal(err)
			}
			session.State.User = &discordgo.User{ID: "bot-user"}
			deletes, creates := 0, 0
			session.Client = &http.Client{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
				status := 200
				body := `{}`
				switch {
				case r.Method == "DELETE":
					deletes++
					status = 403
					body = `{"message":"Missing Permissions","code":50013}`
				case r.Method == "POST":
					creates++
				case strings.HasSuffix(r.URL.Path, "/members/bot-user"):
					body = `{"roles":["bot-role"]}`
				case strings.HasSuffix(r.URL.Path, "/channels"):
					body = `[{"id":"old-channel","type":0}]`
				default:
					permissions := "0"
					if allowPermissions {
						permissions = "268435472"
					}
					body = `{"id":"12345","name":"QA guild","roles":[{"id":"12345","position":0,"permissions":"0"},{"id":"bot-role","position":2,"permissions":"` + permissions + `"}]}`
				}
				return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			draft := &database.StudioDraft{Version: 1, Name: "QA", Categories: []database.DraftCategory{{ID: "category", Name: "Community", Channels: []database.DraftChannel{}}}}
			draft.Normalize()
			b := &Bot{Session: session}
			err = b.DeployDraft("12345", draft)
			if err == nil {
				t.Fatal("partial or forbidden deployment reported success")
			}
			if creates != 0 {
				t.Fatal("continued creating after failed preflight/reset")
			}
			if allowPermissions && deletes != 1 {
				t.Fatalf("expected one failed deletion, got %d: %v", deletes, err)
			}
			if !allowPermissions && deletes != 0 {
				t.Fatal("deleted before checking permissions")
			}
		})
	}
}
