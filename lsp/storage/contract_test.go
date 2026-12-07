package storage

import (
	"errors"
	"testing"
)

func TestDiskStore(t *testing.T) {
	testFileStore(t, func(t *testing.T) FileStore {
		return &DiskStore{Dir: t.TempDir()}
	})
}

func TestMemoryStore(t *testing.T) {
	testFileStore(t, func(*testing.T) FileStore { return NewMemoryStore() })
}

func TestCloudStore(t *testing.T) {
	testFileStore(t, func(*testing.T) FileStore { return NewCloudStore() })
}

func TestArchiveStore(t *testing.T) {
	testFileReader(t, func(_ *testing.T, files map[string][]byte) FileReader {
		return NewArchiveStore(files)
	})
}

func TestArchiveStoreCopiesInput(t *testing.T) {
	data := []byte("old invoice")
	files := map[string][]byte{"a.pdf": data}
	a := NewArchiveStore(files)

	copy(data, "xxx")
	files["b.pdf"] = []byte("new")

	checkContent(t, a, "a.pdf", "old invoice")
	if _, err := a.Load("b.pdf"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Load(b.pdf) err = %v, want ErrNotFound", err)
	}
}

// testFileReader runs the FileReader contract against a reader that
// already contains files.
func testFileReader(t *testing.T, setup func(*testing.T, map[string][]byte) FileReader) {
	t.Run("load", func(t *testing.T) {
		r := setup(t, map[string][]byte{"a.pdf": []byte("hello")})
		checkContent(t, r, "a.pdf", "hello")
	})

	t.Run("load missing", func(t *testing.T) {
		r := setup(t, nil)
		data, err := r.Load("missing.pdf")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
		if data != nil {
			t.Errorf("data = %q, want nil", data)
		}
	})

	t.Run("load returns copy", func(t *testing.T) {
		r := setup(t, map[string][]byte{"a.pdf": []byte("INVOICE")})
		data, err := r.Load("a.pdf")
		if err != nil {
			t.Fatal(err)
		}
		copy(data, "DRAFT")
		checkContent(t, r, "a.pdf", "INVOICE")
	})
}

// testFileStore runs the full FileStore contract against an empty store.
func testFileStore(t *testing.T, newStore func(*testing.T) FileStore) {
	t.Run("reader", func(t *testing.T) {
		testFileReader(t, func(t *testing.T, files map[string][]byte) FileReader {
			s := newStore(t)
			for name, data := range files {
				save(t, s, name, string(data))
			}
			return s
		})
	})

	t.Run("overwrite", func(t *testing.T) {
		s := newStore(t)
		save(t, s, "a.pdf", "old")
		save(t, s, "a.pdf", "new")
		checkContent(t, s, "a.pdf", "new")
	})

	t.Run("save copies data", func(t *testing.T) {
		s := newStore(t)
		data := []byte("INVOICE")
		if err := s.Save("a.pdf", data); err != nil {
			t.Fatal(err)
		}
		copy(data, "XXXXX")
		checkContent(t, s, "a.pdf", "INVOICE")
	})

	t.Run("empty file", func(t *testing.T) {
		s := newStore(t)
		save(t, s, "empty.pdf", "")
		checkContent(t, s, "empty.pdf", "")
	})

	t.Run("delete", func(t *testing.T) {
		s := newStore(t)
		save(t, s, "a.pdf", "a")
		save(t, s, "b.pdf", "b")
		if err := s.Delete("a.pdf"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Load("a.pdf"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Load after Delete: err = %v, want ErrNotFound", err)
		}
		checkContent(t, s, "b.pdf", "b")
	})

	t.Run("delete missing", func(t *testing.T) {
		s := newStore(t)
		if err := s.Delete("missing.pdf"); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})

	t.Run("delete twice", func(t *testing.T) {
		s := newStore(t)
		save(t, s, "a.pdf", "a")
		for i := 0; i < 2; i++ {
			if err := s.Delete("a.pdf"); err != nil {
				t.Fatalf("delete #%d: %v", i+1, err)
			}
		}
	})
}

func save(t *testing.T, s FileStore, name, content string) {
	t.Helper()
	if err := s.Save(name, []byte(content)); err != nil {
		t.Fatalf("Save(%s): %v", name, err)
	}
}

func checkContent(t *testing.T, r FileReader, name, want string) {
	t.Helper()
	got, err := r.Load(name)
	if err != nil {
		t.Fatalf("Load(%s): %v", name, err)
	}
	if string(got) != want {
		t.Errorf("Load(%s) = %q, want %q", name, got, want)
	}
}
