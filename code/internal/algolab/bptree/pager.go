package bptree

const PageSize = 4 * 1024

type PageID uint64
type Page [PageSize]byte

type Pager interface {
	Allocate() (PageID, error)
	Read(PageID) (Page, error)
	Write(PageID, Page) error
	Close() error
}

type BufferPool struct {
	// TODO: define frames, pin counts, dirty state, and replacement metadata.
}

type CacheStats struct {
	Requests, Hits uint64
}

func OpenPager(path string) (Pager, error) {
	panic("TODO: open file-backed fixed-size pages")
}

func NewBufferPool(pager Pager, capacityPages int) *BufferPool {
	panic("TODO: create a bounded LRU page cache")
}

func (p *BufferPool) Allocate() (PageID, error) {
	panic("TODO: allocate a page through the pager")
}

func (p *BufferPool) Pin(id PageID) (*Page, error) {
	panic("TODO: acquire a cached frame or load and pin the requested page")
}

func (p *BufferPool) Unpin(id PageID, dirty bool) error {
	panic("TODO: release the pin and track modifications")
}

func (p *BufferPool) Flush() error {
	panic("TODO: flush dirty frames according to the documented persistence policy")
}

func (p *BufferPool) Stats() CacheStats {
	panic("TODO: report requests and hits")
}

func NewPaged(pool *BufferPool) (*Tree, error) {
	panic("TODO: create the initial page-backed tree")
}

func OpenPaged(pool *BufferPool, root PageID) (*Tree, error) {
	panic("TODO: open a previously created root page")
}

func (t *Tree) RootPage() PageID {
	panic("TODO: identify the current root after splits")
}
