// Package dnse is the adapter for the DNSE LightSpeed OpenAPI (Market Data only; no order APIs, see
// docs/BUSINESS.md section 10).
//
// Docs version used: developers.dnse.com.vn and github.com/dnse-tech/openapi-sdk (python SDK, spec
// 2026-09-15), read on 2026-12-11; GET /market/corporate-actions (developers.dnse.com.vn/docs/dnse/get-corporate-actions)
// read on 2026-12-19; default "version" header 2026-07-23.
//
// Known gaps (confirm against DNSE before relying on them):
//   - The docs do not show market-data endpoints on the sandbox host (sb-openapi.dnse.com.vn); only
//     trading is documented there. Use the probe command to see what the sandbox actually serves.
//   - G1 tick and quote quantities are in units of 10 shares (measured, not documented; see
//     boardQtyUnit in stock_source.go).
//   - /price/ohlc and /price/{indexName}/market-index are parsed per spec/dnse-openapi-2026-09-15.yaml
//     (source.go). OHLC "nextTime" paging is not followed yet; one request per sync.
//   - Docs disagree on the date header name (Date vs X-Aux-Date); it is configurable (DNSE_DATE_HEADER).
package dnse
