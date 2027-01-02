package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestReplayReservation(t *testing.T) {
	d, j := [32]byte{1}, [32]byte{2}
	until := time.Now().UTC().Add(time.Minute)
	if ok, err := NewReplayStore(nil).Consume(t.Context(), d, j, until); ok || err != errReplayUnavailable {
		t.Fatal("missing DB")
	}
	for _, tc := range []struct {
		name    string
		rows    int64
		want    bool
		problem error
	}{
		{"insert", 1, true, nil}, {"duplicate", 0, false, nil}, {"ambiguous", 2, false, errReplayUnavailable},
		{"unknown outcome", -1, false, errReplayUnavailable}, {"no count", -2, false, errReplayUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectExec(consumeSQL).WithArgs(d[:], j[:], until)
			providerError := errors.New("private database diagnostics")
			switch tc.rows {
			case -1:
				query.WillReturnError(providerError)
			case -2:
				query.WillReturnResult(sqlmock.NewErrorResult(providerError))
			default:
				query.WillReturnResult(sqlmock.NewResult(0, tc.rows))
			}
			ok, err := NewReplayStore(db).Consume(t.Context(), d, j, until)
			if ok != tc.want || err != tc.problem {
				t.Fatalf("unexpected result %v %v", ok, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
