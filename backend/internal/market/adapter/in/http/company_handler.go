package http

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Error codes of the company profile import.
const (
	CodeImportInvalid    = "import_invalid"
	CodeImportHeader     = "import_header"
	CodeImportUnreadable = "import_unreadable"
	CodeImportTooMany    = "import_too_many_rows"
	CodeCatalogNotLoaded = "catalog_unavailable"
)

// maxCompanyImportBytes is the largest CSV an import takes.
const maxCompanyImportBytes = 1 << 20

// CompanyHandler serves company profiles (public) and their admin import.
type CompanyHandler struct {
	q   in.CompanyQuery
	imp in.CompanyImport
	log *slog.Logger
	// userID reads the caller's id after the auth middleware.
	userID func(*gin.Context) string
}

// NewCompanyHandler builds the handler. imp and userID are only needed by the admin routes.
func NewCompanyHandler(q in.CompanyQuery, imp in.CompanyImport, userID func(*gin.Context) string, log *slog.Logger) *CompanyHandler {
	return &CompanyHandler{q: q, imp: imp, userID: userID, log: log}
}

type leaderDTO struct {
	Name     string `json:"name"`
	Position string `json:"position"`
}

type shareholderDTO struct {
	Name    string  `json:"name"`
	Percent float64 `json:"percent"`
}

type companyDTO struct {
	Symbol            string           `json:"symbol"`
	Sector            *string          `json:"sector"`
	SharesOutstanding *int64           `json:"sharesOutstanding"`
	Leaders           []leaderDTO      `json:"leaders"`
	Shareholders      []shareholderDTO `json:"shareholders"`
	ImportedAt        string           `json:"importedAt"`
}

func (h *CompanyHandler) internal(c *gin.Context, what string, err error) {
	h.log.ErrorContext(c.Request.Context(), what, "err", err, "request_id", httpx.RequestIDOf(c))
	httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
}

// Get handles GET /market/stocks/:symbol/company.
func (h *CompanyHandler) Get(c *gin.Context) {
	symbol := strings.ToUpper(c.Param("symbol"))
	if !market.ValidSymbol(symbol) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid symbol")
		return
	}
	co, err := h.q.Get(c.Request.Context(), symbol)
	if errors.Is(err, market.ErrNoData) {
		httpx.AbortError(c, http.StatusNotFound, httpx.CodeNotFound, "no company profile for this symbol")
		return
	}
	if err != nil {
		h.internal(c, "company query failed", err)
		return
	}
	d := companyDTO{Symbol: co.Symbol, Sector: co.Sector, SharesOutstanding: co.SharesOutstanding,
		Leaders: make([]leaderDTO, len(co.Leaders)), Shareholders: make([]shareholderDTO, len(co.Shareholders)),
		ImportedAt: co.ImportedAt.UTC().Format("2006-01-02T15:04:05Z")}
	for i, l := range co.Leaders {
		d.Leaders[i] = leaderDTO{l.Name, l.Position}
	}
	for i, s := range co.Shareholders {
		d.Shareholders[i] = shareholderDTO{s.Name, s.Percent}
	}
	c.JSON(http.StatusOK, d)
}

// Sectors handles GET /market/sectors.
func (h *CompanyHandler) Sectors(c *gin.Context) {
	list, err := h.q.Sectors(c.Request.Context())
	if err != nil {
		h.internal(c, "sectors query failed", err)
		return
	}
	type item struct {
		Sector string `json:"sector"`
		Count  int    `json:"count"`
	}
	items := make([]item, len(list))
	for i, s := range list {
		items[i] = item{s.Sector, s.Count}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// companyFile is how the template is named and separated per language.
var companyFile = map[string]string{"vi": "ho-so-doanh-nghiep-mau.csv", "en": "company-profiles-template.csv"}

// Template handles GET /admin/market/company/template?locale=vi|en.
func (h *CompanyHandler) Template(c *gin.Context) {
	locale := c.Query("locale")
	name, ok := companyFile[locale]
	if !ok {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "locale must be vi or en")
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", market.CompanyTemplate(locale))
}

// Import handles POST /admin/market/company/import?dryRun=.
func (h *CompanyHandler) Import(c *gin.Context) {
	dry := c.Query("dryRun") == "true"
	if v := c.Query("dryRun"); v != "" && v != "true" && v != "false" {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "dryRun must be true or false")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxCompanyImportBytes)
	data, err := io.ReadAll(c.Request.Body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httpx.AbortError(c, http.StatusRequestEntityTooLarge, CodeImportUnreadable, "file is larger than 1 MB")
		return
	}
	if err != nil {
		httpx.AbortError(c, http.StatusBadRequest, CodeImportUnreadable, market.ErrImportUnreadable.Error())
		return
	}
	res, err := h.imp.Import(c.Request.Context(), h.userID(c), data, dry)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"dryRun": dry, "rows": res.Rows})
		return
	}
	var rejected *market.CompanyImportInvalid
	if errors.As(err, &rejected) {
		type rowDTO struct {
			Line int    `json:"line"`
			Code string `json:"code"`
		}
		rows := make([]rowDTO, len(rejected.Rows))
		for i, r := range rejected.Rows {
			rows[i] = rowDTO{r.Line, r.Code}
		}
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
			"error":      gin.H{"code": CodeImportInvalid, "message": "some rows are not valid; nothing was imported"},
			"rows":       rows,
			"errorCount": rejected.Count,
		})
		return
	}
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{market.ErrImportHeader, http.StatusBadRequest, CodeImportHeader},
		{market.ErrImportUnreadable, http.StatusBadRequest, CodeImportUnreadable},
		{market.ErrImportTooManyRows, http.StatusUnprocessableEntity, CodeImportTooMany},
		{market.ErrCatalogUnavailable, http.StatusServiceUnavailable, CodeCatalogNotLoaded},
	} {
		if errors.Is(err, m.err) {
			httpx.AbortError(c, m.status, m.code, m.err.Error())
			return
		}
	}
	h.internal(c, "company import failed", err)
}
