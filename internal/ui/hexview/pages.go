package hexview

import (
	"container/list"
	"io"
	"sync"

	"github.com/obstinix/PyxForge/internal/crash"
)

// PageSize is how much is read at a time; MaxPages pages are kept, the least recently used
// dropped first. A file of any size costs at most PageSize × MaxPages (1 MB) of pages.
const (
	PageSize = 64 << 10
	MaxPages = 16
)

// page is one PageSize block, or the error reading it.
type page struct {
	at   int64
	data []byte
	err  error
	elem *list.Element
}

// pages reads a source a page at a time on a worker and keeps the recent pages. It is safe for
// use from several goroutines; loaded is called (from a worker) when a page arrives.
type pages struct {
	src    io.ReaderAt
	loaded func()

	mu      sync.Mutex
	size    int64
	gen     int // counts forgets: a read begun before one is dropped
	byAt    map[int64]*page
	lru     *list.List // front: most recently used
	pending map[int64]bool
	reads   int64 // bytes read from the source, for tests
}

func newPages(src io.ReaderAt, size int64, loaded func()) *pages {
	return &pages{src: src, size: size, loaded: loaded, byAt: map[int64]*page{}, lru: list.New(), pending: map[int64]bool{}}
}

// at returns the byte at off: ok is false while its page is being read (the read is started),
// and err is set when it could not be read.
func (p *pages) at(off int64) (b byte, ok bool, err error) {
	start := off - off%PageSize
	p.mu.Lock()
	pg := p.byAt[start]
	if pg == nil {
		p.request(start)
		p.mu.Unlock()
		return 0, false, nil
	}
	p.lru.MoveToFront(pg.elem)
	p.mu.Unlock()
	if pg.err != nil {
		return 0, true, pg.err
	}
	i := int(off - start)
	if i >= len(pg.data) {
		return 0, true, io.EOF
	}
	return pg.data[i], true, nil
}

// request starts reading the page at start, unless it is on its way. p.mu is held.
func (p *pages) request(start int64) {
	if p.pending[start] || start < 0 || start >= p.size {
		return
	}
	p.pending[start] = true
	gen, n := p.gen, min(int64(PageSize), p.size-start)
	crash.Go("Reading bytes", func() {
		buf := make([]byte, n)
		k, err := p.src.ReadAt(buf, start)
		if err == io.EOF && int64(k) == n {
			err = nil
		}
		p.mu.Lock()
		if gen != p.gen {
			p.mu.Unlock()
			return
		}
		delete(p.pending, start)
		pg := &page{at: start, data: buf[:k], err: err}
		if k > 0 {
			pg.err = nil // what could be read is shown; the rest is past its end
		}
		pg.elem = p.lru.PushFront(pg)
		p.byAt[start] = pg
		p.reads += int64(k)
		for p.lru.Len() > MaxPages {
			old := p.lru.Remove(p.lru.Back()).(*page)
			delete(p.byAt, old.at)
		}
		p.mu.Unlock()
		if p.loaded != nil {
			p.loaded()
		}
	})
}

// forget drops every page, those still being read too, for a source of size bytes that changed
// (a machine that ran on).
func (p *pages) forget(size int64) {
	p.mu.Lock()
	p.size = size
	p.gen++
	p.byAt, p.lru, p.pending = map[int64]*page{}, list.New(), map[int64]bool{}
	p.mu.Unlock()
}

// read copies up to len(b) bytes at off from the source directly, for search and the
// interpret strip on a worker.
func (p *pages) read(b []byte, off int64) (int, error) {
	p.mu.Lock()
	size := p.size
	p.mu.Unlock()
	if off >= size {
		return 0, io.EOF
	}
	if rest := size - off; int64(len(b)) > rest {
		b = b[:rest]
	}
	n, err := p.src.ReadAt(b, off)
	if err == io.EOF && n == len(b) {
		err = nil
	}
	return n, err
}
