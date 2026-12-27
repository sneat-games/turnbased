package turnbased

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/strongo/dalgo/dal"
)

func TestBoardPlayers(t *testing.T) {
	var b BoardEntityBase
	b.AddUser("1", "Ada")
	b.AddUser("2", "Lin")
	if b.IsNewUser("1") || !b.IsNewUser("3") || b.GetUserName("2") != "Lin" || !reflect.DeepEqual(b.UserWins, []int{0, 0}) {
		t.Fatalf("players: %+v", b)
	}
	defer func() {
		if recover() == nil {
			t.Error("expected unknown player to panic")
		}
	}()
	b.GetUserName("3")
}

func TestTranscriptAddresses(t *testing.T) {
	cells := Transcript("A1C2A1").Cells()
	if !reflect.DeepEqual(cells, []CellAddress{"A1", "C2", "A1"}) {
		t.Fatalf("cells = %v", cells)
	}
	c := NewCellAddress(2, 1)
	if c != cells[1] || !c.IsXY(2, 1) || c.IsXY(1, 2) || CellAddress("").IsXY(0, 0) || c.Index(4) != 6 {
		t.Fatalf("wrong coordinates for %q", c)
	}
	if size := NewSize(4, 12); size.Count() != 48 {
		t.Errorf("%s has %d cells", size, size.Count())
	}
}

func TestInvalidCoordinates(t *testing.T) {
	for name, run := range map[string]func(){
		"width":  func() { NewSize(0, 1) },
		"height": func() { NewSize(2, -1) },
		"row":    func() { CellAddress("Axx").Y() },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected invalid input to panic")
				}
			}()
			run()
		})
	}
}

func TestMoveRoundChecks(t *testing.T) {
	db := newMockDB(gomock.NewController(t))
	now := time.Unix(100, 0)
	move := func(round int) (Board, error) {
		return MakeMove(t.Context(), now, db, round, "en", "board", "u", "Ada", "B2")
	}
	db.EXPECT().Get(gomock.Any(), gomock.Any()).Return(dal.ErrRecordNotFound).Times(2)
	if _, err := move(2); err == nil {
		t.Fatal("new board started on round two")
	}
	b, err := move(1)
	if err != nil || b.Data.Round != 1 || b.Data.Created != now || b.Data.GetUserName("u") != "Ada" || b.Data.UserMoves != "B2" {
		t.Fatalf("initial move: %+v, %v", b.Data, err)
	}
	db.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, r dal.Record) error {
		r.Data().(*BoardEntity).Round = 2
		return nil
	}).Times(2)
	for round, want := range map[int]error{1: ErrOldRound, 3: ErrUnknownRound} {
		if _, err = move(round); !errors.Is(err, want) {
			t.Errorf("round %d = %v, want %v", round, err, want)
		}
	}
}

func TestLeaveTournamentFailurePaths(t *testing.T) {
	db := newMockDB(gomock.NewController(t))
	var b Board
	b.ID = "cup"
	serviceErr := errors.New("leave failed")
	readErr := errors.New("read failed")
	leave := func(_ context.Context, id string) error {
		if id != b.ID {
			t.Fatalf("battle ID = %q", id)
		}
		return serviceErr
	}
	if err := leaveTournament(t.Context(), leave, db, b); !errors.Is(err, serviceErr) {
		t.Fatalf("leave error = %v", err)
	}
	serviceErr = nil
	db.EXPECT().Get(gomock.Any(), gomock.Any()).Return(readErr)
	if err := leaveTournament(t.Context(), leave, db, b); !errors.Is(err, readErr) {
		t.Fatalf("read error = %v", err)
	}
	// Successful remote leave still reaches the existing unimplemented path.
	b.Data = &BoardEntity{}
	defer func() {
		if got := recover(); got != "not implemented" {
			t.Fatalf("unexpected result: %v", got)
		}
	}()
	_ = leaveTournament(t.Context(), leave, db, b)
}
