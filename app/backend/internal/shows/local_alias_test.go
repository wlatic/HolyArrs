package shows

import (
	"context"
	"errors"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/library"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

func TestLocalShowAliasSurvivesRefreshAndCanBeCleared(t *testing.T) {
	svc, s, _, _ := addShowService(t)
	ctx := context.Background()
	addShowFolder(t, s)
	id, _, err := svc.AddShow(ctx, "tmdb:100", ShowAddOptions{Seasons: library.SeasonsAll}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	other := labShow("tmdb", "777")
	other.Name = "Another Series"
	other.IDs = map[string]string{"tmdb": "777"}
	other.OtherNames = []string{"Regional Title"}
	seedShow(t, s, other, library.SeasonsAll)
	for _, conflict := range []string{"another SERIES", "Regional.Title"} {
		if _, err := svc.Edit(ctx, id, library.TitleChange{SearchAlias: &conflict}, false, domain.System); !errors.Is(err, library.ErrSharedSearchAlias) {
			t.Fatalf("conflicting alias %q: %v", conflict, err)
		}
	}
	for _, alias := range []string{"Air Disasters", ""} {
		if _, err := svc.Edit(ctx, id, library.TitleChange{SearchAlias: &alias}, false, domain.System); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.RefreshShow(ctx, id, domain.System, nil); err != nil {
			t.Fatal(err)
		}
		var ti mediafiles.Title
		if err := database.Get(ctx, s.Read(), "titles", id, &ti); err != nil {
			t.Fatal(err)
		}
		info, err := InfoOf(ctx, s.Read(), ti)
		if err != nil || info.SearchAlias != alias {
			t.Fatalf("read after refresh: %+v, %v", info, err)
		}
	}
}
