package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"stock-analysis/backend/internal/insight/domain"
)

// memStore is an in-memory SavedStore with the same rules as the Postgres one.
type memStore struct {
	mu      sync.Mutex
	rows    []domain.SavedReading // oldest first
	next    int
	failPut error
	failSet error
}

func (m *memStore) Insert(_ context.Context, r domain.SavedReading) (domain.SavedReading, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failPut != nil {
		return domain.SavedReading{}, m.failPut
	}
	for _, x := range m.rows {
		if x.UserID == r.UserID && x.Symbol == r.Symbol && x.Style == r.Style && x.Margin == r.Margin && x.Locale == r.Locale && x.GeneratedAt.Equal(r.GeneratedAt) {
			return x, nil
		}
	}
	m.next++
	r.ID = fmt.Sprintf("id%d", m.next)
	r.SavedAt = time.Unix(int64(m.next), 0)
	m.rows = append(m.rows, r)
	return r, nil
}

func (m *memStore) Trim(_ context.Context, userID string, keep int) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var mine []int
	for i, x := range m.rows {
		if x.UserID == userID {
			mine = append(mine, i)
		}
	}
	var keys []string
	drop := map[int]bool{}
	for n := 0; n < len(mine)-keep; n++ { // the oldest come first
		drop[mine[n]] = true
		keys = append(keys, m.rows[mine[n]].ChartKey)
	}
	var left []domain.SavedReading
	for i, x := range m.rows {
		if !drop[i] {
			left = append(left, x)
		}
	}
	m.rows = left
	return keys, nil
}

func (m *memStore) List(_ context.Context, userID, symbol string) ([]domain.SavedReading, error) {
	var out []domain.SavedReading
	for i := len(m.rows) - 1; i >= 0; i-- {
		if x := m.rows[i]; x.UserID == userID && (symbol == "" || x.Symbol == symbol) {
			out = append(out, x)
		}
	}
	return out, nil
}

func (m *memStore) find(userID, id string) int {
	for i, x := range m.rows {
		if x.UserID == userID && x.ID == id {
			return i
		}
	}
	return -1
}

func (m *memStore) Get(_ context.Context, userID, id string) (domain.SavedReading, error) {
	if i := m.find(userID, id); i >= 0 {
		return m.rows[i], nil
	}
	return domain.SavedReading{}, domain.ErrNotFound
}

func (m *memStore) Delete(_ context.Context, userID, id string) (string, error) {
	i := m.find(userID, id)
	if i < 0 {
		return "", domain.ErrNotFound
	}
	key := m.rows[i].ChartKey
	m.rows = slices.Delete(m.rows, i, i+1)
	return key, nil
}

func (m *memStore) SetChart(_ context.Context, userID, id, key, ctype string, at time.Time) (domain.SavedReading, error) {
	if m.failSet != nil {
		return domain.SavedReading{}, m.failSet
	}
	i := m.find(userID, id)
	if i < 0 {
		return domain.SavedReading{}, domain.ErrNotFound
	}
	if m.rows[i].ChartKey == "" {
		m.rows[i].ChartKey, m.rows[i].ChartType, m.rows[i].ChartCapturedAt = key, ctype, &at
	}
	return m.rows[i], nil
}

type memFiles struct {
	objs      map[string][]byte
	failPut   bool
	failDel   bool
	deletions int
}

func (f *memFiles) Put(_ context.Context, k string, b []byte, _ string) error {
	if f.failPut {
		return errors.New("minio down")
	}
	f.objs[k] = b
	return nil
}
func (f *memFiles) Get(_ context.Context, k string) ([]byte, error) { return f.objs[k], nil }
func (f *memFiles) Delete(_ context.Context, k string) error {
	f.deletions++
	if f.failDel {
		return errors.New("minio down")
	}
	delete(f.objs, k)
	return nil
}

func savingRig(max int) (*rig, *memStore, *memFiles) {
	r := newRig(fakeCandles{list: candles(80)})
	st, files := &memStore{}, &memFiles{objs: map[string][]byte{}}
	r.svc.Store, r.svc.Files, r.svc.MaxSaved = st, files, max
	return r, st, files
}

func asUser(style domain.Style, user string) domain.Request {
	rq := req(style, false)
	rq.UserID = user
	return rq
}

func pngBytes(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestAnalyzeSavesTheReadingForItsUser(t *testing.T) {
	r, st, _ := savingRig(50)
	a, err := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u1"))
	if err != nil || a.SavedID == "" || a.HasChart {
		t.Fatalf("%+v %v", a, err)
	}
	got, err := st.Get(context.Background(), "u1", a.SavedID)
	if err != nil || got.Text != a.Text || got.Technical == nil || got.Style != domain.StyleSwing || got.PromptVersion != PromptVersion {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := st.Get(context.Background(), "u2", a.SavedID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("another user must not see it")
	}
	// No user (the eval tool, anonymous calls): nothing is kept.
	if b, _ := r.svc.Analyze(context.Background(), req(domain.StyleCyclical, false)); b.SavedID != "" || len(st.rows) != 1 {
		t.Fatalf("saved without a user: %+v", b)
	}
}

func TestACachedReadingServedAgainIsNotSavedTwice(t *testing.T) {
	r, st, _ := savingRig(50)
	first, _ := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u1"))
	again, _ := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u1"))
	if r.chat.calls != 1 || first.SavedID == "" || again.SavedID != first.SavedID || len(st.rows) != 1 {
		t.Fatalf("calls %d rows %d ids %q %q", r.chat.calls, len(st.rows), first.SavedID, again.SavedID)
	}
	// Another user served the same cached reading keeps their own copy.
	other, _ := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u2"))
	if other.SavedID == "" || other.SavedID == first.SavedID || len(st.rows) != 2 {
		t.Fatalf("%q rows %d", other.SavedID, len(st.rows))
	}
}

func TestOnlyTheNewestReadingsAreKeptWithTheirPictures(t *testing.T) {
	r, st, files := savingRig(2)
	var ids []string
	for i, style := range []domain.Style{domain.StyleLongTerm, domain.StyleCyclical, domain.StyleSwing} {
		a, err := r.svc.Analyze(context.Background(), asUser(style, "u1"))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := r.svc.AttachChart(context.Background(), "u1", a.SavedID, pngBytes(10, 10)); err != nil {
				t.Fatal(err)
			}
		}
		ids = append(ids, a.SavedID)
	}
	if len(st.rows) != 2 || st.rows[0].ID != ids[1] || st.rows[1].ID != ids[2] {
		t.Fatalf("rows %+v", st.rows)
	}
	if len(files.objs) != 0 || files.deletions != 1 {
		t.Fatalf("the oldest picture must go with its row: %v", files.objs)
	}
	// Another user's readings do not count.
	if _, err := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u2")); err != nil || len(st.rows) != 3 {
		t.Fatalf("rows %d %v", len(st.rows), err)
	}
}

func TestAFailedSaveStillReturnsTheReading(t *testing.T) {
	r, st, _ := savingRig(50)
	st.failPut = errors.New("db down")
	a, err := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u1"))
	if err != nil || a.Text == "" || a.SavedID != "" {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestDeletingARowDropsItsPictureAndAFailedObjectDeleteIsNotFatal(t *testing.T) {
	r, st, files := savingRig(50)
	a, _ := r.svc.Analyze(context.Background(), asUser(domain.StyleSwing, "u1"))
	if _, err := r.svc.AttachChart(context.Background(), "u1", a.SavedID, pngBytes(10, 10)); err != nil {
		t.Fatal(err)
	}
	if err := r.svc.DeleteSaved(context.Background(), "u2", a.SavedID); !errors.Is(err, domain.ErrNotFound) || len(files.objs) != 1 {
		t.Fatalf("another user deleted it: %v", err)
	}
	files.failDel = true
	if err := r.svc.DeleteSaved(context.Background(), "u1", a.SavedID); err != nil || len(st.rows) != 0 {
		t.Fatalf("%v rows %d", err, len(st.rows))
	}
}

func TestChartUpload(t *testing.T) {
	ctx := context.Background()
	r, st, files := savingRig(50)
	a, _ := r.svc.Analyze(ctx, asUser(domain.StyleSwing, "u1"))

	big := append(pngBytes(10, 10), make([]byte, domain.MaxChartBytes)...)
	jpegLike := []byte("\xff\xd8\xff\xe0 not a png at all, but long enough to sniff")
	truncated := pngBytes(10, 10)[:20] // a PNG signature and a cut-off header
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"too large":   {big, domain.ErrChartTooLarge},
		"wrong type":  {jpegLike, domain.ErrChartType},
		"cut header":  {truncated, domain.ErrChartType},
		"huge":        {pngBytes(domain.MaxChartSide+1, 10), domain.ErrChartSize},
		"empty bytes": {nil, domain.ErrChartType},
	} {
		if _, err := r.svc.AttachChart(ctx, "u1", a.SavedID, c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(files.objs) != 0 || st.rows[0].ChartKey != "" {
		t.Fatal("a refused picture leaves nothing behind")
	}

	if _, err := r.svc.AttachChart(ctx, "u2", a.SavedID, pngBytes(10, 10)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("another user: %v", err)
	}
	first := pngBytes(10, 10)
	got, err := r.svc.AttachChart(ctx, "u1", a.SavedID, first)
	if err != nil || got.ChartCapturedAt == nil || !strings.HasPrefix(got.ChartKey, "insight/u1/") || got.ChartType != "image/png" {
		t.Fatalf("%+v %v", got, err)
	}
	// The first picture wins: a second upload changes nothing.
	again, err := r.svc.AttachChart(ctx, "u1", a.SavedID, pngBytes(20, 20))
	if err != nil || again.ChartKey != got.ChartKey || !bytes.Equal(files.objs[got.ChartKey], first) {
		t.Fatalf("%+v %v", again, err)
	}
	data, ctype, err := r.svc.SavedChart(ctx, "u1", a.SavedID)
	if err != nil || ctype != "image/png" || !bytes.Equal(data, first) {
		t.Fatalf("%v %s", err, ctype)
	}
	if _, _, err := r.svc.SavedChart(ctx, "u2", a.SavedID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("another user: %v", err)
	}
}

func TestAFailedUploadLeavesNoOrphanObject(t *testing.T) {
	ctx := context.Background()
	r, st, files := savingRig(50)
	a, _ := r.svc.Analyze(ctx, asUser(domain.StyleSwing, "u1"))
	st.failSet = errors.New("db down")
	if _, err := r.svc.AttachChart(ctx, "u1", a.SavedID, pngBytes(10, 10)); err == nil || len(files.objs) != 0 {
		t.Fatalf("%v %v", err, files.objs)
	}
	st.failSet = nil
	files.failPut = true
	if _, err := r.svc.AttachChart(ctx, "u1", a.SavedID, pngBytes(10, 10)); err == nil || st.rows[0].ChartKey != "" {
		t.Fatalf("%v", err)
	}
	if _, _, err := r.svc.SavedChart(ctx, "u1", a.SavedID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("no picture: %v", err)
	}
}
