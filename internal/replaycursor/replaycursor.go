package replaycursor
import "os"
type Cursor struct { f *os.File }
func Open(path string) (*Cursor, error) {
	f, err := os.Open(path)
	if err != nil { return nil, err }
	return &Cursor{f: f}, nil
}
func (c *Cursor) Close() error {
	if c.f == nil { return nil }
	err := c.f.Close()
	c.f = nil
	return err
}
