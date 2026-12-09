package processor

import (
	"context"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/database/search"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
)

type deletedTorrentsSearch struct {
	search.Search
}

func (deletedTorrentsSearch) TorrentsWithMissingInfoHashes(
	_ context.Context,
	infoHashes []protocol.ID,
	_ ...query.Option,
) (search.TorrentsWithMissingInfoHashesResult, error) {
	return search.TorrentsWithMissingInfoHashesResult{MissingInfoHashes: infoHashes}, nil
}

func (deletedTorrentsSearch) TorrentContent(
	context.Context,
	...query.Option,
) (search.TorrentContentResult, error) {
	return search.TorrentContentResult{}, nil
}

// A torrent deleted after it was queued has nothing left to process; failing
// the job only made the queue retry it forever.
func TestProcessTreatsDeletedTorrentsAsDone(t *testing.T) {
	t.Parallel()

	p := processor{defaultWorkflow: "default", search: deletedTorrentsSearch{}}

	err := p.Process(context.Background(), MessageParams{InfoHashes: []protocol.ID{{1}}})
	if err != nil {
		t.Fatalf("Process() = %v, want nil", err)
	}
}
