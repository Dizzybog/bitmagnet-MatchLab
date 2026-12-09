package search

import (
	"context"
	"slices"

	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
)

func HydrateTorrentContentContent() query.Option {
	return query.HydrateHasOne[TorrentContentResultItem, model.Content, model.ContentRef](
		torrentContentContentHydrator{},
	)
}

type torrentContentContentHydrator struct{}

func (torrentContentContentHydrator) RootToSubID(root TorrentContentResultItem) (model.ContentRef, bool) {
	ref := root.ContentRef()
	return ref.Val, ref.Valid
}

// contentLookupChunkSize bounds each content lookup. The attribute preload
// sends one (type, source, id) row per content, and pgrust's Gravity engine
// refuses that bitmap scan from roughly 86 rows.
const contentLookupChunkSize = 50

func (torrentContentContentHydrator) GetSubs(
	ctx context.Context,
	dbCtx query.DBContext,
	ids []model.ContentRef,
) ([]model.Content, error) {
	content := make([]model.Content, 0, len(ids))

	for chunk := range slices.Chunk(ids, contentLookupChunkSize) {
		contentResult, contentErr := search{dbCtx.Query()}.Content(
			ctx,
			query.Where(ContentCanonicalIdentifierCriteria(chunk...)),
			ContentDefaultPreload(),
			ContentDefaultHydrate(),
		)
		if contentErr != nil {
			return nil, contentErr
		}

		for _, c := range contentResult.Items {
			content = append(content, c.Content)
		}
	}

	return content, nil
}

func (torrentContentContentHydrator) SubID(item model.Content) model.ContentRef {
	return item.Ref()
}

func (torrentContentContentHydrator) Hydrate(root *TorrentContentResultItem, sub model.Content) {
	root.Content = sub
}

func (torrentContentContentHydrator) MustSucceed() bool {
	return true
}
