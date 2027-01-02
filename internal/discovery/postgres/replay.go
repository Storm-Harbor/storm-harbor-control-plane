package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Both unique constraints participate in the same autocommit statement.
// There is no separate read and no update, even after an uncertain result.
const consumeSQL = `
INSERT INTO storm_discovery.consumed_dispatches (dispatch_digest, assertion_digest, retain_until)
SELECT $1::bytea, $2::bytea, $3::timestamptz
WHERE $3::timestamptz > statement_timestamp()
  AND $3::timestamptz <= statement_timestamp() + interval '20 minutes'
ON CONFLICT DO NOTHING`

var errReplayUnavailable = errors.New("discovery replay store unavailable")

// ReplayStore uses a dedicated insert-only connection to the writable primary.
type ReplayStore struct{ db *sql.DB }

func NewReplayStore(db *sql.DB) ReplayStore { return ReplayStore{db: db} }

func (s ReplayStore) Consume(ctx context.Context, dispatch, assertion [32]byte, until time.Time) (bool, error) {
	if s.db == nil || dispatch == [32]byte{} || assertion == [32]byte{} || until.IsZero() {
		return false, errReplayUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	result, err := s.db.ExecContext(ctx, consumeSQL, dispatch[:], assertion[:], until.UTC())
	if err != nil {
		return false, errReplayUnavailable
	}
	count, err := result.RowsAffected()
	if err != nil || ctx.Err() != nil || count < 0 || count > 1 {
		return false, errReplayUnavailable
	}
	return count == 1, nil
}
