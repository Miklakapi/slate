package store

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var (
	monday  = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	tuesday = monday.Add(24 * time.Hour)
)

// open returns a database with one space.
func open(t *testing.T) (Store, int64) {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "slate.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	space, err := db.AddSpace("Coding", "green")
	must(t, err)

	return db, space
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func add(t *testing.T, db Store, space, parent int64, title string) int64 {
	t.Helper()
	id, err := db.AddTodo(Todo{SpaceID: space, ParentID: parent, Title: title})
	must(t, err)
	return id
}

func read(t *testing.T, db Store, id int64) Todo {
	t.Helper()
	todo, err := find(db.db, 1, id)
	must(t, err)
	return todo
}

func titles(t *testing.T, list []Todo, err error) []string {
	t.Helper()
	must(t, err)
	var titles []string
	for _, todo := range list {
		titles = append(titles, todo.Title)
	}
	return titles
}

func TestTitlesAreOneLine(t *testing.T) {
	db, space := open(t)
	id := add(t, db, space, 0, " first\n#9 [ ] forged ")

	if title := read(t, db, id).Title; title != "first #9 [ ] forged" {
		t.Errorf("title = %q", title)
	}
}

func TestOnlyTwoLevels(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	readme := add(t, db, space, slate, "README")
	other := add(t, db, space, 0, "Dotfiles")

	if _, err := db.AddTodo(Todo{ParentID: readme, Title: "Logo"}); !errors.Is(err, ErrTooDeep) {
		t.Errorf("a grandchild: %v", err)
	}
	if err := db.MoveTodo(slate, space, other); !errors.Is(err, ErrTooDeep) {
		t.Errorf("a parent under a parent: %v", err)
	}
	if err := db.MoveTodo(other, space, other); !errors.Is(err, ErrTooDeep) {
		t.Errorf("under itself: %v", err)
	}
}

func TestChildrenMoveWithTheParent(t *testing.T) {
	db, space := open(t)
	home, err := db.AddSpace("Home", "blue")
	must(t, err)
	slate := add(t, db, space, 0, "Slate")
	add(t, db, space, slate, "README")

	must(t, db.MoveTodo(slate, home, 0))

	list, err := db.Todos(1, home)
	if got := titles(t, list, err); !slices.Equal(got, []string{"README", "Slate"}) {
		t.Errorf("moved = %v", got)
	}
}

func TestDoneFollowsTheTree(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	readme := add(t, db, space, slate, "README")

	must(t, db.SetDone(slate, true))
	if !read(t, db, readme).Done {
		t.Error("the child of a done to-do is not done")
	}

	must(t, db.SetDone(readme, false))
	if read(t, db, slate).Done {
		t.Error("the parent of an unfinished child is done")
	}

	must(t, db.SetDone(slate, true))
	add(t, db, space, slate, "Tests")
	if read(t, db, slate).Done {
		t.Error("the parent of a new child is done")
	}
}

func TestNewestAndLastEdited(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	add(t, db, space, 0, "Oil")
	must(t, db.SetDone(add(t, db, space, 0, "Done"), true))

	added, err := db.Added(1, 10)
	if got := titles(t, added, err); !slices.Equal(got, []string{"Oil", "Slate"}) {
		t.Errorf("added = %v", got)
	}

	must(t, db.EditTodo(slate, "Slate", "", monday))
	changed, err := db.Changed(1, 10)
	if got := titles(t, changed, err); len(got) != 0 {
		t.Errorf("an edit that changes nothing counts: %v", got)
	}

	must(t, db.EditTodo(slate, "Slate", "Finish it", tuesday))
	changed, err = db.Changed(1, 10)
	if got := titles(t, changed, err); !slices.Equal(got, []string{"Slate"}) {
		t.Errorf("changed = %v", got)
	}
}

func TestWipeKeepsTheProgressOfUnfinished(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	readme := add(t, db, space, slate, "README")
	add(t, db, space, slate, "Tests")
	oil := add(t, db, space, 0, "Oil")
	must(t, db.SetDone(readme, true))
	must(t, db.SetDone(oil, true))

	must(t, db.Wipe(space, monday))

	list, err := db.Todos(1, space)
	if got := titles(t, list, err); !slices.Equal(got, []string{"Slate", "README", "Tests"}) {
		t.Errorf("left = %v", got)
	}
	archive, err := db.Archived(1, Filter{})
	if got := titles(t, archive.Todos, err); !slices.Equal(got, []string{"Oil"}) {
		t.Errorf("archive = %v", got)
	}
}

func TestArchiveIsSearchedAndPaged(t *testing.T) {
	db, space := open(t)
	home, err := db.AddSpace("Home", "blue")
	must(t, err)

	bathroom := add(t, db, home, 0, "Łazienka")
	add(t, db, home, bathroom, "Silikon")
	must(t, db.Archive(bathroom, monday))
	for range pageSize {
		must(t, db.Archive(add(t, db, space, 0, "Old"), tuesday))
	}

	for name, test := range map[string]struct {
		filter Filter
		want   []string
	}{
		"any case":           {Filter{Search: "łAZ"}, []string{"Łazienka", "Silikon"}},
		"by a subtask":       {Filter{Search: "silikon"}, []string{"Łazienka", "Silikon"}},
		"of one space":       {Filter{SpaceID: home}, []string{"Łazienka", "Silikon"}},
		"the last page":      {Filter{Page: 2}, []string{"Łazienka", "Silikon"}},
		"past the last page": {Filter{Page: 9}, []string{"Łazienka", "Silikon"}},
		"nothing":            {Filter{Search: "Old", SpaceID: home}, nil},
		"a smaller page":     {Filter{Size: 1, Page: pageSize + 1}, []string{"Łazienka", "Silikon"}},
	} {
		archive, err := db.Archived(1, test.filter)
		if got := titles(t, archive.Todos, err); !slices.Equal(got, test.want) {
			t.Errorf("%s = %v", name, got)
		}
	}

	if first, err := db.Archived(1, Filter{}); err != nil || len(first.Todos) != pageSize || first.Pages != 2 {
		t.Errorf("first page: %d of %d pages, %v", len(first.Todos), first.Pages, err)
	}

	if all, err := db.Archived(1, Filter{Size: pageSize + 1}); err != nil || all.Pages != 1 {
		t.Errorf("a bigger page: %d pages, %v", all.Pages, err)
	}
}

func TestFoundByTextAndState(t *testing.T) {
	db, space := open(t)
	home, err := db.AddSpace("Home", "blue")
	must(t, err)
	slate := add(t, db, space, 0, "Slate")
	add(t, db, space, slate, "Zdjęcia do README")
	logo := add(t, db, space, slate, "Logo")
	must(t, db.Archive(logo, monday))
	must(t, db.SetDone(add(t, db, space, 0, "Dotfiles"), true))
	add(t, db, home, 0, "Zakupy")

	for _, search := range []struct {
		query Query
		want  []string
	}{
		{Query{}, []string{"Slate", "Zdjęcia do README", "Zakupy"}},
		{Query{Done: true, SpaceID: space}, []string{"Slate", "Zdjęcia do README", "Dotfiles"}},
		{Query{Search: "ZDJĘ"}, []string{"Slate", "Zdjęcia do README"}},
		{Query{Search: "logo"}, nil},
		{Query{Search: "dotfiles"}, nil},
	} {
		got, err := db.Found(1, search.query)
		if list := titles(t, got, err); !slices.Equal(list, search.want) {
			t.Errorf("%+v: %v", search.query, list)
		}
	}
}

func TestPickedComeWithoutArchivedChildren(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	readme := add(t, db, space, slate, "README")
	add(t, db, space, slate, "Logo")
	must(t, db.Archive(readme, monday))

	got, err := db.Picked(1, []int64{slate})
	if list := titles(t, got, err); !slices.Equal(list, []string{"Slate", "Logo"}) {
		t.Errorf("an active parent: %v", list)
	}
	got, err = db.Picked(1, []int64{readme})
	if list := titles(t, got, err); !slices.Equal(list, []string{"README"}) {
		t.Errorf("an archived child: %v", list)
	}
}

func TestArchiveIsNotChanged(t *testing.T) {
	db, space := open(t)
	id := add(t, db, space, 0, "Slate")
	must(t, db.Archive(id, monday))

	for name, err := range map[string]error{
		"edit": db.EditTodo(id, "New", "", tuesday),
		"done": db.SetDone(id, true),
		"star": db.SetStarred(1, id, true),
		"move": db.MoveTodo(id, space, 0),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s of an archived to-do: %v", name, err)
		}
	}
}

func TestRestoreBringsBackWhatWasArchivedTogether(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	old := add(t, db, space, slate, "Old")
	add(t, db, space, slate, "README")
	must(t, db.Archive(old, monday))
	must(t, db.Archive(slate, tuesday))

	must(t, db.Restore(slate))

	list, err := db.Todos(1, space)
	if got := titles(t, list, err); !slices.Equal(got, []string{"Slate", "README"}) {
		t.Errorf("restored = %v", got)
	}

	must(t, db.Archive(slate, tuesday))
	must(t, db.Restore(old))
	list, err = db.Todos(1, space)
	if got := titles(t, list, err); !slices.Equal(got, []string{"Slate", "Old"}) {
		t.Errorf("a restored child has its parent = %v", got)
	}
}

func TestDeleteIsForGood(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	readme := add(t, db, space, slate, "README")

	must(t, db.DeleteTodo(slate))

	if _, err := find(db.db, 1, readme); !errors.Is(err, ErrNotFound) {
		t.Errorf("the child stayed: %v", err)
	}
}

func TestSpacesCountWhatIsLeft(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	add(t, db, space, slate, "README")
	done := add(t, db, space, 0, "done")
	must(t, db.SetDone(done, true))
	must(t, db.Archive(add(t, db, space, 0, "archived"), monday))

	spaces, err := db.Spaces()
	must(t, err)
	if left := spaces[0].Left; left != 1 {
		t.Errorf("left = %d", left)
	}
}

func TestRemovingASpaceNeedsItsName(t *testing.T) {
	db, space := open(t)
	slate := add(t, db, space, 0, "Slate")
	add(t, db, space, slate, "README")
	must(t, db.Archive(slate, monday))

	if err := db.RemoveSpace(space, "coding"); !errors.Is(err, ErrWrongName) {
		t.Errorf("a wrong name: %v", err)
	}
	must(t, db.RemoveSpace(space, "Coding"))

	if _, err := find(db.db, 1, slate); !errors.Is(err, ErrNotFound) {
		t.Errorf("a to-do stayed: %v", err)
	}
}

func TestStarsAreOwn(t *testing.T) {
	db, space := open(t)
	addGuest(t, db)
	id := add(t, db, space, 0, "Slate")

	must(t, db.SetStarred(1, id, true))

	mine, err := db.Starred(1)
	if got := titles(t, mine, err); len(got) != 1 || !mine[0].Starred {
		t.Errorf("my stars = %+v", mine)
	}
	theirs, err := db.Todos(2, space)
	if must(t, err); theirs[0].Starred {
		t.Error("another user sees my star")
	}
}

func TestSubtasksAreNotStarred(t *testing.T) {
	db, space := open(t)
	id := add(t, db, space, add(t, db, space, 0, "Slate"), "README")

	if err := db.SetStarred(1, id, true); !errors.Is(err, ErrSubtaskStar) {
		t.Errorf("starring a subtask: %v", err)
	}
}

func addGuest(t *testing.T, db Store) int64 {
	t.Helper()
	id, err := db.AddUser("guest", []byte("temporary"))
	must(t, err)
	return id
}

func TestAdminIsSetUpOnce(t *testing.T) {
	db, _ := open(t)

	if ready, err := db.AdminReady(); err != nil || ready {
		t.Fatalf("a new database: %v, %v", ready, err)
	}
	admin, err := db.SetUpAdmin([]byte("hash"))
	if must(t, err); !admin.Admin() || admin.Username != "admin" || admin.Temporary {
		t.Errorf("admin = %+v", admin)
	}
	if _, err := db.SetUpAdmin([]byte("other")); !errors.Is(err, ErrAdminReady) {
		t.Errorf("a second setup: %v", err)
	}

	must(t, db.ResetAdmin())

	_, err = db.SetUpAdmin([]byte("new"))
	must(t, err)
}

func TestArchivedUserCannotLogIn(t *testing.T) {
	db, _ := open(t)
	guest := addGuest(t, db)

	if _, err := db.AddUser("Guest", []byte("x")); !errors.Is(err, ErrNameTaken) {
		t.Errorf("a taken name: %v", err)
	}
	must(t, db.ArchiveUser(guest))

	user, err := db.User(guest)
	if must(t, err); !user.Archived || len(user.PasswordHash) != 0 {
		t.Errorf("archived = %+v", user)
	}
	if err := db.ResetPassword(guest, []byte("x")); !errors.Is(err, ErrNotFound) {
		t.Errorf("a password for an archived user: %v", err)
	}

	must(t, db.RestoreUser(guest, []byte("x")))

	user, err = db.User(guest)
	if must(t, err); user.Archived || !user.Temporary {
		t.Errorf("restored = %+v", user)
	}
}

func TestAdminCannotBeArchived(t *testing.T) {
	db, _ := open(t)

	for name, err := range map[string]error{
		"archive": db.ArchiveUser(AdminID),
		"reset":   db.ResetPassword(AdminID, []byte("x")),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s of the admin: %v", name, err)
		}
	}
}
