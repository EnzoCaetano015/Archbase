package diagnostics

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHistoryEvolutionAndCriteria(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	for i := range 10 {
		data := "package domain"
		if i < 2 {
			data += "\nimport _ \"example.com/app/storage\""
		}
		put(t, root, "internal/domain/"+string(rune('a'+i))+".go", []byte(data))
	}
	first := Verify(ctx, root, "dev", VerifyOptions{})
	if _, _, err := History(ctx, root, &first); err != nil {
		t.Fatal(err)
	}
	put(t, root, "internal/domain/a.go", []byte("package domain"))
	second := Verify(ctx, root, "dev", VerifyOptions{})
	if _, _, err := History(ctx, root, &second); err != nil {
		t.Fatal(err)
	}
	if second.Evolution == nil || *second.Evolution.Delta != 10 || len(second.Evolution.Fixed) != 1 {
		t.Fatal(second)
	}
	changed := Verify(ctx, root, "dev", VerifyOptions{Ignore: []string{"**/b.go"}})
	if _, warnings, err := History(ctx, root, &changed); err != nil || len(warnings) == 0 || changed.Evolution != nil {
		t.Fatal(err, warnings, changed)
	}
	put(t, root, historyDir+"/verify-v1-corrupt.json", []byte("{"))
	put(t, root, historyDir+"/verify-v1-invalid.json", []byte("{\"schemaVersion\":2}"))
	records, warnings, err := History(ctx, root, nil)
	if err != nil || len(records) != 3 || len(warnings) != 2 {
		t.Fatal(records, warnings, err)
	}
	checkVerifySchema(t, records, second)
}

func TestHistoryRetentionAndConcurrency(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	root := tempDir(t)
	dir := filepath.Join(root, historyDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, root, historyDir+"/foreign.txt", []byte("keep"))
	h, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	files := []FileResult{{Path: "main.go", State: "conforming"}}
	hash := strings.Repeat("a", 64)
	for i := range historyLimit {
		snapshot := Snapshot{1, time.Unix(int64(i+1), 0).UTC(), hash, files, 0}
		if err = (historyFS{h}).save(ctx, snapshot); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			v := Verification{State: "complete", Fingerprint: hash, Files: files, Metrics: measure(files, nil)}
			if _, _, err := History(ctx, root, &v); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	records, warnings, err := History(ctx, root, nil)
	if err != nil || len(records) != historyLimit || len(warnings) != 0 || records[0].Timestamp.Unix() != 4 {
		t.Fatal(len(records), warnings, err)
	}
	if _, err = os.Stat(filepath.Join(dir, "foreign.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryRejectsLinkedDirectory(t *testing.T) {
	root := tempDir(t)
	outside := tempDir(t)
	if err := os.Mkdir(filepath.Join(root, ".archbase"), 0755); err != nil {
		t.Fatal(err)
	}
	linkOrSkip(t, outside, filepath.Join(root, historyDir))
	if _, _, err := History(context.Background(), root, &Verification{}); err == nil {
		t.Fatal("accepted linked history")
	}
}
