package search

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type dryRunDBContext struct {
	query.DBContext
	q *dao.Query
}

func (c dryRunDBContext) Query() *dao.Query { return c.q }

// Large batches must be split: pgrust refuses the attribute preload's
// row-IN list from roughly 86 rows, which failed whole processing jobs.
func TestContentLookupIsChunked(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: mockDB}), &gorm.Config{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var contentQueries []int
	if err := db.Callback().Query().After("gorm:query").Register("test:record", func(tx *gorm.DB) {
		sql := tx.Statement.SQL.String()
		if tx.Statement.Table == model.TableNameContent || strings.Contains(sql, `FROM "content"`) {
			mu.Lock()
			contentQueries = append(contentQueries, len(tx.Statement.Vars))
			mu.Unlock()
		}
	}); err != nil {
		t.Fatal(err)
	}

	ids := make([]model.ContentRef, 120)
	for i := range ids {
		ids[i] = model.ContentRef{Type: model.ContentTypeMovie, Source: "tmdb", ID: fmt.Sprint(i)}
	}

	dbCtx := dryRunDBContext{q: dao.Use(db)}
	if _, err := (torrentContentContentHydrator{}).GetSubs(context.Background(), dbCtx, ids); err != nil {
		t.Fatal(err)
	}

	if len(contentQueries) != 3 {
		t.Fatalf("content queries = %d (%v), want 3 chunks for 120 ids", len(contentQueries), contentQueries)
	}
}
