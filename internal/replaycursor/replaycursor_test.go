package replaycursor_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-replay-cursor/internal/replaycursor")
func TestCloseReleasesHandle(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "log")
	if err := os.WriteFile(p, []byte("x"), 0644); err != nil { t.Fatal(err) }
	c, err := replaycursor.Open(p)
	if err != nil { t.Fatal(err) }
	if err := c.Close(); err != nil { t.Fatal(err) }
	if err := os.Remove(p); err != nil { t.Fatalf("still open: %v", err) }
}
