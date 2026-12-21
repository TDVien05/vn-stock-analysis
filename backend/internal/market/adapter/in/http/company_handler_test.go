package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
)

type fakeCompany struct {
	c      market.Company
	err    error
	sector []market.SectorCount
}

func (f fakeCompany) Get(context.Context, string) (market.Company, error)   { return f.c, f.err }
func (f fakeCompany) Sectors(context.Context) ([]market.SectorCount, error) { return f.sector, nil }
func (f fakeCompany) Summaries(context.Context) (map[string]market.CompanySummary, error) {
	return nil, nil
}

type fakeImport struct {
	err  error
	user string
	dry  bool
	n    int
}

func (f *fakeImport) Import(_ context.Context, user string, _ []byte, dry bool) (in.CompanyImportResult, error) {
	f.user, f.dry, f.n = user, dry, f.n+1
	return in.CompanyImportResult{Rows: 2}, f.err
}

// companyRouter guards the admin routes with header-driven fakes: no token = 401, role other than admin = 403.
func companyRouter(q fakeCompany, imp *fakeImport) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Routes(r.Group("/api/v1"), Deps{
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Market: fakeMarket{}, Company: q, CompanyImport: imp,
		Auth: func(c *gin.Context) {
			if c.GetHeader("X-User") == "" {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
		},
		Admin: func(c *gin.Context) {
			if c.GetHeader("X-Role") != "admin" {
				c.AbortWithStatus(http.StatusForbidden)
			}
		},
		UserID: func(c *gin.Context) string { return c.GetHeader("X-User") },
	})
	return r
}

func companyDo(r *gin.Engine, method, path, user, role, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != "" {
		req.Header.Set("X-User", user)
	}
	if role != "" {
		req.Header.Set("X-Role", role)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCompanyPublicRoutes(t *testing.T) {
	sector, shares := "Sector A", int64(1000)
	q := fakeCompany{c: market.Company{Symbol: "ZZZ1", Sector: &sector, SharesOutstanding: &shares,
		Leaders: []market.Leader{{Name: "N", Position: "P"}}, ImportedAt: time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)},
		sector: []market.SectorCount{{Sector: "Sector A", Count: 3}}}
	r := companyRouter(q, &fakeImport{})

	w := companyDo(r, "GET", "/api/v1/market/stocks/zzz1/company", "", "", "")
	want := `{"symbol":"ZZZ1","sector":"Sector A","sharesOutstanding":1000,"leaders":[{"name":"N","position":"P"}],"shareholders":[],"importedAt":"2026-12-21T03:00:00Z"}`
	if w.Code != 200 || w.Body.String() != want {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := companyDo(r, "GET", "/api/v1/market/sectors", "", "", ""); w.Code != 200 || w.Body.String() != `{"items":[{"sector":"Sector A","count":3}]}` {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := companyDo(r, "GET", "/api/v1/market/stocks/BAD!/company", "", "", ""); w.Code != 400 {
		t.Fatalf("%d", w.Code)
	}
	nf := companyRouter(fakeCompany{err: market.ErrNoData}, &fakeImport{})
	w = companyDo(nf, "GET", "/api/v1/market/stocks/ZZZ1/company", "", "", "")
	var e struct{ Error struct{ Code string } }
	if w.Code != 404 || json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Error.Code != "not_found" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestCompanyAdminRoutesNeedAdmin(t *testing.T) {
	imp := &fakeImport{}
	r := companyRouter(fakeCompany{}, imp)
	for _, rt := range [][2]string{{"POST", "/api/v1/admin/market/company/import"}, {"GET", "/api/v1/admin/market/company/template?locale=vi"}} {
		if w := companyDo(r, rt[0], rt[1], "", "", "x"); w.Code != 401 {
			t.Errorf("%v anonymous: %d", rt, w.Code)
		}
		if w := companyDo(r, rt[0], rt[1], "u1", "user", "x"); w.Code != 403 {
			t.Errorf("%v user: %d", rt, w.Code)
		}
	}
	if imp.n != 0 {
		t.Fatal("import ran for a non-admin")
	}
	w := companyDo(r, "POST", "/api/v1/admin/market/company/import?dryRun=true", "u1", "admin", "x")
	if w.Code != 200 || w.Body.String() != `{"dryRun":true,"rows":2}` || imp.user != "u1" || !imp.dry {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := companyDo(r, "POST", "/api/v1/admin/market/company/import?dryRun=maybe", "u1", "admin", "x"); w.Code != 400 {
		t.Fatalf("%d", w.Code)
	}
}

func TestCompanyImportErrorShapes(t *testing.T) {
	inv := &market.CompanyImportInvalid{Count: 3, Rows: []market.CompanyRowError{{Line: 2, Code: "unknown_symbol"}, {Line: 5, Code: "invalid_shares"}}}
	w := companyDo(companyRouter(fakeCompany{}, &fakeImport{err: inv}), "POST", "/api/v1/admin/market/company/import", "u", "admin", "x")
	want := `{"error":{"code":"import_invalid","message":"some rows are not valid; nothing was imported"},"errorCount":3,"rows":[{"line":2,"code":"unknown_symbol"},{"line":5,"code":"invalid_shares"}]}`
	if w.Code != 422 || w.Body.String() != want {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	for err, code := range map[error][2]string{market.ErrImportHeader: {"400", "import_header"}, market.ErrImportUnreadable: {"400", "import_unreadable"},
		market.ErrImportTooManyRows: {"422", "import_too_many_rows"}, market.ErrCatalogUnavailable: {"503", "catalog_unavailable"}} {
		w := companyDo(companyRouter(fakeCompany{}, &fakeImport{err: err}), "POST", "/api/v1/admin/market/company/import", "u", "admin", "x")
		if !strings.Contains(w.Body.String(), `"code":"`+code[1]+`"`) || w.Result().Status[:3] != code[0] {
			t.Errorf("%v: %d %s", err, w.Code, w.Body)
		}
	}
	big := strings.Repeat("a", 1<<20+1)
	if w := companyDo(companyRouter(fakeCompany{}, &fakeImport{}), "POST", "/api/v1/admin/market/company/import", "u", "admin", big); w.Code != 413 {
		t.Fatalf("%d", w.Code)
	}
}

func TestCompanyTemplateDownload(t *testing.T) {
	r := companyRouter(fakeCompany{}, &fakeImport{})
	for locale, header := range map[string]string{"vi": "Mã;Ngành;Số cổ phiếu lưu hành;Ban lãnh đạo;Cổ đông lớn", "en": "symbol,sector,shares_outstanding,leaders,shareholders"} {
		w := companyDo(r, "GET", "/api/v1/admin/market/company/template?locale="+locale, "u", "admin", "")
		if w.Code != 200 || w.Body.String() != "\xEF\xBB\xBF"+header+"\n" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment;") ||
			!strings.HasPrefix(w.Header().Get("Content-Type"), "text/csv") {
			t.Errorf("%s: %d %q %v", locale, w.Code, w.Body, w.Header())
		}
	}
	if w := companyDo(r, "GET", "/api/v1/admin/market/company/template?locale=fr", "u", "admin", ""); w.Code != 400 {
		t.Fatalf("%d", w.Code)
	}
}

func TestBoardParsesCompanyParams(t *testing.T) {
	f := &fakeBoard{}
	if w := boardGet(f, "?sector=%20Ng%C3%A0nh%20A%20&minCap=1e9&maxCap=5e12&sort=cap"); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if g := f.got; g.Sector != "Ngành A" || *g.MinCap != 1e9 || *g.MaxCap != 5e12 || g.Sort != "cap" {
		t.Fatalf("%+v", g)
	}
	for _, q := range []string{"?minCap=x", "?minCap=5&maxCap=1", "?sector=" + strings.Repeat("a", 81)} {
		if w := boardGet(&fakeBoard{}, q); w.Code != 400 {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
}
