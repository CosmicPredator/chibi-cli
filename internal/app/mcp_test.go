package app

import (
	"context"
	"testing"

	"github.com/CosmicPredator/chibi/internal/anilist"
	"github.com/CosmicPredator/chibi/internal/state"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestContainsMutationOperation ignores strings/comments and detects operations
// anywhere in a GraphQL document.
func TestContainsMutationOperation(t *testing.T) {
	for _, test := range []struct {
		document string
		want     bool
	}{
		{"query { Viewer { name } }", false},
		{"# mutation Fake { nope }\nquery { Viewer { name } }", false},
		{`query { Media(search: "mutation Fake { nope }") { id } }`, false},
		{"mutation Save($id: Int!) { SaveMediaListEntry(mediaId: $id) { id } }", true},
		{"mutation # comment\n Save { SaveMediaListEntry(mediaId: 1) { id } }", true},
		{"fragment F on Media { id }\nmutation { SaveMediaListEntry(mediaId: 1) { id } }", true},
	} {
		if got := containsMutationOperation(test.document); got != test.want {
			t.Errorf("containsMutationOperation(%q) = %t, want %t", test.document, got, test.want)
		}
	}
}

// TestMCPRegistrationBuildsProtocolSchemas verifies tool schema generation and
// registers every prompt and resource without requiring network access.
func TestMCPRegistrationBuildsProtocolSchemas(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "test"}, nil)
	(&mcpApp{statePath: t.TempDir() + "/state.db", client: anilist.New("")}).register(server)
}

// TestMCPStageUpdateAndPrune verifies a local increment can be inspected and
// restored without contacting AniList.
func TestMCPStageUpdateAndPrune(t *testing.T) {
	path := t.TempDir() + "/state.db"
	store := state.Store{Anime: []state.Entry{{ID: 42, Title: "Sample Show", Type: "ANIME", Status: "CURRENT", Progress: 3, Total: 12}}}
	if err := state.Save(path, store); err != nil {
		t.Fatal(err)
	}
	app := &mcpApp{statePath: path, client: anilist.New("")}
	_, staged, err := app.stageUpdate(context.Background(), nil, mcpUpdateInput{Target: "sample shwo", Type: "anime", Increment: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := staged.Progress; got != 4 {
		t.Fatalf("staged progress = %d, want 4", got)
	}
	_, pruned, err := app.pruneChanges(context.Background(), nil, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if !pruned.OK {
		t.Fatal("prune did not report success")
	}
	loaded, err := state.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Anime[0].Progress != 3 || len(loaded.Pending) != 0 {
		t.Fatalf("pruned state = progress %d, pending %d; want 3, 0", loaded.Anime[0].Progress, len(loaded.Pending))
	}
}
