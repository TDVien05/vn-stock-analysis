# Kiến trúc Backend

> Bản nháp, thoải mái chỉnh sửa.

## 1. Công nghệ

| Hạng mục | Lựa chọn |
|---|---|
| Ngôn ngữ | **Go** (1.23+) |
| Kiến trúc | **Hexagonal** (Ports & Adapters) |
| Database | **PostgreSQL** + extension **pgvector** + **TimescaleDB** |
| Cache | **Redis** |
| Lưu file | **MinIO** (tương thích S3, SDK `minio-go`) |
| HTTP framework | **Gin** |
| Realtime | SSE và WebSocket + Redis Pub/Sub |
| Truy cập DB | `sqlc` + `pgx` (SQL thuần, sinh code type-safe) |
| Migration | `golang-migrate` |
| Config | `envconfig` |
| Log | `log/slog` (thư viện chuẩn) |
| Background job | `asynq` (dùng Redis) hoặc cron đơn giản |
| LLM | **OpenRouter** (xem mục 6) |
| API docs | OpenAPI / Swagger (`swaggo`) |
| Test | `testing` + `testify`, `testcontainers-go` cho Postgres/Redis |

## 2. Framework HTTP: **Gin**

- Đã chốt dùng **Gin** (`github.com/gin-gonic/gin`).
- Gin chỉ nằm trong các adapter HTTP: `internal/<feature>/adapter/in/http/` và `internal/platform/httpx/`. Domain và use case không import Gin, để sau này đổi framework cũng không ảnh hưởng core.
- Middleware dự kiến: recovery, request ID, logging (slog), CORS, JWT auth, rate limit (Redis).
- Validate request bằng `binding` của Gin (dựa trên `go-playground/validator`).
- SSE: dùng `c.Stream` / `c.SSEvent` có sẵn của Gin. WebSocket: dùng `github.com/coder/websocket` hoặc `gorilla/websocket`.

## 3. Hexagonal là gì (ngắn gọn)

```
              ┌──────────── Driving adapters (bên gọi vào) ────────────┐
              │   HTTP REST   │   WebSocket   │   Cron / Worker       │
              └───────┬───────┴───────┬───────┴──────────┬────────────┘
                      ▼               ▼                  ▼
              ┌──────────────── Inbound ports (interface) ──────────────┐
              │                  APPLICATION (use cases)                │
              │                       DOMAIN (entity, rule)             │
              └──────────────── Outbound ports (interface) ─────────────┘
                      ▲               ▲                  ▲
              ┌───────┴───────┬───────┴───────┬──────────┴────────────┐
              │  PostgreSQL   │     Redis     │  Market data / LLM API │
              └──────────── Driven adapters (bên bị gọi) ──────────────┘
```

- **Domain**: entity và quy tắc nghiệp vụ, không phụ thuộc thư viện ngoài.
- **Application**: các use case (VD: "lấy giá của mã X"), chỉ biết đến **port** (interface).
- **Adapters**: hiện thực port. Đổi Postgres, Redis, nhà cung cấp dữ liệu hay LLM chỉ cần viết adapter mới.
- Chiều phụ thuộc luôn hướng vào trong: `adapter → application → domain`.

## 4. Cấu trúc thư mục

Chia **theo feature trước, hexagonal bên trong mỗi feature**. Mỗi feature là một thư mục dưới `internal/` và tự chứa đủ các lớp của nó. Phần dùng chung không thuộc feature nào nằm ở `internal/platform/`.

```
backend/
├── cmd/
│   ├── api/main.go               # HTTP + SSE server
│   ├── worker/main.go            # Worker duy nhất gọi DNSE: REST + WebSocket, ghi Redis
│   ├── dnse-probe/main.go        # Kiểm tra nhanh thông tin đăng nhập DNSE
│   └── ai-eval/main.go           # Bộ đo chất lượng AI (AI_QUALITY Q4); chỉ gọi model khi có -live
│
├── internal/
│   ├── auth/                     # Feature: đăng nhập, phiên, người dùng
│   │   ├── domain/               # User, Role, lỗi nghiệp vụ
│   │   ├── port/
│   │   │   ├── in/               # Use case mà adapter được gọi (AuthUseCase)
│   │   │   └── out/              # UserRepository, SessionStore, PasswordHasher, TokenIssuer
│   │   ├── application/          # Service (đăng ký, login, refresh, logout, hồ sơ, đổi/đặt lại mật khẩu), seed admin
│   │   └── adapter/
│   │       ├── in/http/          # Handler /auth, RequireAuth, DTO, Routes()
│   │       └── out/
│   │           ├── postgres/     # UserRepository (sqlc/ là code sinh ra)
│   │           ├── redis/        # SessionStore
│   │           └── security/     # bcrypt, JWT
│   │
│   ├── market/                   # Feature: thị trường (chỉ số, bảng giá từng mã, danh mục mã, realtime)
│   │   ├── domain/               # Index, Candle, Instrument, StockView, Event, StreamSpec...
│   │   ├── port/
│   │   │   ├── in/               # MarketQuery, StockQuery, CatalogQuery, MarketFeed
│   │   │   └── out/              # MarketCache, StockCache, StockSource, MarketStream, CatalogCache, TrackQueue...
│   │   ├── application/          # Query, Syncer, Ingestor, StockSyncer, StockQuery, Catalog, Tracker, Feed
│   │   └── adapter/
│   │       ├── in/http/          # /market/*: indices, ohlc, stocks, catalog, stream (SSE), Routes()
│   │       └── out/
│   │           ├── dnse/         # Client REST, signer, limiter, streamer WebSocket (nguồn DNSE)
│   │           └── redis/        # Cache, Pub/Sub, danh mục, hàng đợi theo dõi
│   │
│   ├── insight/                  # Phân tích theo phong cách (đã có); dự kiến thêm chat RAG
│   ├── watchlist/                # Danh sách theo dõi (nhiều danh sách/người dùng); mã được theo dõi có realtime
│   ├── news/                     # Tin tức theo mã: tìm (TinyFish Search), đọc bài (TinyFish Fetch), AI tóm tắt
│   ├── journal/                  # Nhật ký giao dịch: lệnh tự nhập, lãi/lỗ, ảnh biểu đồ, AI xem lại
│   ├── paper/                    # Chơi ảo: tài khoản tiền ảo, khớp theo giá cache, T+2
│   ├── screener/                 # Bộ lọc cổ phiếu đã lưu (dữ liệu bảng giá lấy từ market/board)
│   ├── alert/                    # Cảnh báo giá, khối lượng, tin tức; thông báo trên web và email
│   │                             # Mỗi feature dự kiến có cùng bố cục: domain, port/{in,out}, application, adapter/...
│   │
│   ├── platform/                 # Dùng chung, không chứa nghiệp vụ của feature nào
│   │   ├── config/               # Đọc env (API và worker)
│   │   ├── openrouter/           # Client chat dùng chung (insight, news, journal)
│   │   ├── mail/                 # Gửi email qua SMTP (chỉ TLS), tắt khi chưa có SMTP_HOST
│   │   ├── httpx/                # Gin engine nền, middleware (request ID, log, CORS, rate limit), body lỗi, /healthz /readyz
│   │   ├── postgres/             # Chạy migration
│   │   └── redis/                # Rate limiter dùng chung
│   │
│   └── bootstrap/                # Composition root: ghép adapter vào use case, gắn Routes của từng feature
│
├── db/
│   ├── migrations/               # SQL migration (một thư mục chung, đánh số tăng dần)
│   └── queries/                  # File .sql cho sqlc
├── api/openapi.yaml
├── sqlc.yaml                     # Thêm mỗi feature dùng sqlc một mục `sql:` với `out` trong feature đó
├── Dockerfile
└── Makefile
# docker-compose.yml nằm ở root repo (backend, frontend, timescaledb-ha, redis, minio)
```

### Quy tắc chia feature

- **Phụ thuộc trong một feature** vẫn hướng vào trong: `adapter → application → domain`; port `in`/`out` nằm trong feature.
- **Feature không import nội bộ của feature khác** (domain, application, adapter). Cần dùng chức năng của feature khác thì khai báo port `out` trong feature mình và để `bootstrap` nối với use case của feature kia, hoặc đưa phần thật sự dùng chung lên `platform/`.
- **Ngoại lệ đã chấp nhận**: route cần xác thực dùng `RequireAuth` của `auth/adapter/in/http` (chỉ lớp HTTP, qua `Routes()` do `bootstrap` lắp).
- **`platform/` không import feature** (trừ `platform/config` giữ cấu hình worker của market, vì cùng đọc từ env).
- **Mỗi feature đăng ký route riêng**: `Routes(v1 *gin.RouterGroup, deps)` trong `adapter/in/http/routes.go`; `bootstrap/app.go` chỉ tạo engine từ `platform/httpx` rồi gọi `Routes` của từng feature. Mã lỗi dùng chung ở `httpx.Code*`; mã riêng của feature (ví dụ `no_data`, `not_tracked`) khai báo trong feature.
- **Tên package**: `domain`, `application`, `in`, `out`, `http` lặp lại ở mỗi feature, nên khi import cùng lúc phải đặt alias (`market "…/market/domain"`, `authhttp "…/auth/adapter/in/http"`).
- **Thêm feature mới**: tạo `internal/<tên>/` với bố cục trên, thêm `Routes` và nối trong `bootstrap`, thêm file `db/queries/<tên>.sql` và migration nếu cần DB.
- **Khi `market` phình to** (stock theo dõi, danh mục mã, realtime) có thể tách thành các feature nhỏ hơn. Hiện chúng chia sẻ domain (`StockView`, `Event`), `Ingestor` và client DNSE, nên giữ chung một feature.

### Đặt tên file trong feature (nhóm tính năng con)

Trong mỗi tầng (`domain`, `port/in`, `port/out`, `application`, `adapter/...`), file đặt tên theo **nhóm tính năng con** làm tiền tố, để mở thư mục là thấy ngay cái gì thuộc nhóm nào. Nhóm của `market`:

| Nhóm | Phạm vi | Ví dụ |
|---|---|---|
| `index` | chỉ số thị trường và nến OHLC | `index_query.go`, `index_sync.go`, `index_handler.go`, `index_cache.go` |
| `stock` | dữ liệu từng mã (giá, sổ lệnh, khớp lệnh, khối ngoại) | `stock_query.go`, `stock_sync.go`, `stock_handler.go` |
| `catalog` | danh mục mã và tìm kiếm | `catalog.go`, `catalog_handler.go` |
| `tracking` | theo dõi theo yêu cầu (hàng đợi, giới hạn) | `tracking.go`, `domain/tracking.go` |
| `stream` | realtime: nhập sự kiện, SSE, WebSocket | `stream_ingest.go`, `stream_feed.go`, `stream_handler.go`, `stream_events.go` |
| `watch` | kế hoạch realtime cho mã trong danh sách theo dõi | `watch_plan.go`, `domain/watch.go` |

- **Test nằm cạnh code, cùng tiền tố**: `stock_sync.go` đi với `stock_sync_test.go`. Mỗi file test chỉ chứa test của một nhóm; test của nhóm khác không nằm chung file.
- **Đồ giả và hàm phụ trợ của test** (fake repository, `testClient`, router thử...) đặt trong `helpers_test.go` của package, không lẫn với test.
- File dùng chung cho cả feature (lỗi, kiểm tra mã) ở `domain/common.go`; hạ tầng kết nối DNSE ở `client.go`, `config.go`, `signer.go`, `limiter.go`, `tls.go`.
- `bootstrap/`: `app.go` (API), `worker.go` (vòng lặp worker), `worker_stocks.go`, `worker_stream.go`, `app_watchlist.go` (nối `watchlist` với `market`).
- Test để cạnh code (không tách thư mục `test/`) vì Go cho test cùng package gọi hàm không export (`parseMarketIndex`, `diffMessages`, `PlanWatched`...).

## 5. Nguồn dữ liệu

| Dữ liệu | Nguồn |
|---|---|
| Bảng điện, giá realtime, độ sâu thị trường | **DNSE LightSpeed API** (streaming) |
| Giá lịch sử OHLC (ngày, intraday), chỉ số thị trường, thông tin mã | **DNSE LightSpeed API** (REST) |
| Tin tức theo mã | **TinyFish Search + Fetch** (tìm và đọc trang tin, xem mục Tin tức theo mã) |

### DNSE LightSpeed API
- API chính thức của CTCK DNSE, cần tài khoản chứng khoán DNSE và đăng ký LightSpeed tại Entrade X. [Giới thiệu](https://www.dnse.com.vn/hoc/dnse-lightspeed-api-la-gi), tài liệu kỹ thuật tại developers.dnse.com.vn.
- Adapter: `internal/market/adapter/out/dnse/`, hiện thực port `out/MarketData`. Use case không biết đến DNSE, nên sau này đổi hoặc thêm nguồn chỉ cần viết adapter mới.
- **Realtime**: worker giữ một kết nối streaming tới DNSE, subscribe các mã cần thiết → chuẩn hóa dữ liệu → publish Redis Pub/Sub → SSE/WebSocket về FE, đồng thời ghi vào TimescaleDB.
  - Đã dựng (index + nến chỉ số): worker nối `wss://ws-openapi.dnse.com.vn/v1/stream` (welcome → auth HMAC → subscribe `market_index.{INDEX}.json` và `ohlc.{res}.json`), ghi cache Redis rồi publish kênh `mkt:events`; API giữ **một** subscription Redis và đẩy tới trình duyệt qua SSE `GET /api/v1/market/stream` (sự kiện `index`, `candle`). Reconnect backoff + jitter, ping 25s, cảnh báo log khi mất dữ liệu trong giờ giao dịch. DNSE chỉ ghi tài liệu market-data WebSocket cho host production; sandbox chưa xác nhận. Bật/tắt: `MARKET_STREAM_ENABLED`.
  - **Theo dõi từng mã** (`MARKET_SYMBOLS`, tối đa 50): worker poll REST `instruments`, `secdef` (trần/sàn/tham chiếu, 30 phút/lần), `trades/latest`, `quotes/latest`, `foreign-trading` (60 giây/lần trong giờ giao dịch) và `ohlc` 1D + 1W (nến tuần 3 năm, cho biểu đồ nến và chỉ báo); đồng thời subscribe WS `tick.G1`, `top_price.G1`, `ohlc.1D` cho các mã. Cache Redis `mkt:{inst|secdef|stats|quote|foreign}:{SYM}`, `mkt:trades:{SYM}` (list ≤50), `mkt:symbols`. API: `GET /api/v1/market/stocks`, `/market/stocks/{symbol}` (404 `not_tracked` / `no_data`); SSE thêm sự kiện `trade`, `quote`. Giá và giá trị đi qua đúng như DNSE trả. Khối lượng khớp và sổ lệnh G1 (tick, quote) DNSE trả theo đơn vị **10 cổ phiếu** (tài liệu không ghi; đo ngày 13/12/2026 trên HOSE, HNX, UPCOM) nên adapter nhân 10; khối lượng OHLC, chỉ số và khối ngoại đã là cổ phiếu. Ngoài giờ giao dịch `limits` thuộc phiên kế tiếp, nên API trả thêm `previousClose` (từ nến ngày) để FE tính thay đổi; dữ liệu REST cũ không ghi đè dữ liệu stream mới hơn.
- **Nến tháng và năm** (`domain/aggregate.go`, `application/long_sync.go`, `bootstrap/worker_long.go`): DNSE không có, nên worker đọc nến ngày của mười năm gần nhất (từng năm một, cách nhau ít nhất 1 giây, dừng ở năm chưa niêm yết), gộp thành nến tháng và ghi `mkt:ohlc:STOCK:{mã}:1M` (TTL 7 ngày, làm lại sau 24 giờ và chỉ khi ngoài giờ giao dịch; mã mới mở thì lấy ngay). Thiếu một năm thì không ghi gì. API ghép các tháng gần đây từ nến ngày đang có, nên nến cuối theo giá mới nhất; nến năm gộp từ nến tháng lúc đọc.
- **Sự kiện quyền** (`dnse/corporate_source.go`, `bootstrap/worker_corporate.go`): `GET /market/corporate-actions` mỗi `MARKET_CORPORATE_POLL` (mặc định 6 giờ), ghi `mkt:corporate` (TTL 72 giờ); lỗi thì giữ bản cũ. DNSE chỉ trả sự kiện sắp hoặc đang diễn ra; tham số `time_range` không có mô tả nên gửi đúng giá trị 30 trong SDK mẫu. API công khai: `GET /market/stocks/{mã}/events`.
- **Nến 15 phút của chỉ số** (biểu đồ 1W / 1M ở Tổng quan): worker poll REST `ohlc` resolution `15`, lấy 40 ngày, mỗi `MARKET_INTRADAY_POLL` (mặc định và tối thiểu 1 phút) khi đang giao dịch, ngoài giờ theo `MARKET_OHLC_POLL`; ghi `mkt:ohlc:INDEX:{chỉ số}:15`. Không subscribe WebSocket cho khung này.
- **Nến 15 phút của từng mã** (`bootstrap/worker_stocks.go`, cho khối lượng cùng thời điểm của `insight`): mọi mã đang theo dõi (`MARKET_SYMBOLS`, danh sách theo dõi, mã mở theo yêu cầu) được lấy resolution `15` trong 40 ngày (đủ 20 phiên trước), mỗi `MARKET_STOCK_INTRADAY_POLL` (mặc định 15 phút, tối thiểu 5 phút) và **chỉ khi lịch báo đang giao dịch**, cộng một lần lúc khởi động và khi mã mới được thêm (như `ohlc`); ghi `mkt:ohlc:STOCK:{mã}:15`. `SyncSeries` ghi đè cả chuỗi từ khoảng lấy lại nên không phình ra; WebSocket chỉ gộp nến vào khung `MARKET_STREAM_RESOLUTION` (1D). Mỗi lần là một lời gọi `ohlc` qua cùng bộ giới hạn chung: 4 lời gọi/giờ/mã, tối đa 280 mã (50 + 200 theo dõi + 30 theo yêu cầu) là 1.120 lời gọi/giờ, khoảng 2% hạn mức OHLC 50.000/giờ của DNSE; ở cấu hình mặc định (170 mã) là 680/giờ. Không nâng hạn mức. `GET /market/ohlc?type=STOCK&resolution=15` giờ trả các nến này thay vì `no_data`, không ảnh hưởng route khác.
- **Hồ sơ doanh nghiệp** (C9; `market/domain/company_csv.go`, `application/company_import.go`, `company_query.go`): DNSE không có ngành, số cổ phiếu, ban lãnh đạo, cổ đông lớn, nên admin nhập file CSV. `GET /admin/market/company/template?locale=vi|en` trả file mẫu chỉ có dòng tiêu đề (vi `Mã;Ngành;Số cổ phiếu lưu hành;Ban lãnh đạo;Cổ đông lớn`, en `symbol,sector,shares_outstanding,leaders,shareholders`, có BOM). `POST /admin/market/company/import?dryRun=` nhận thân CSV thô tối đa 1 MiB và 3.000 dòng; mã phải có trong danh mục; ban lãnh đạo `Tên - Chức vụ; ...` (tách ở ` - ` đầu tiên), cổ đông `Tên: 12,5%; ...`; các mục ngăn bằng `;` hoặc xuống dòng trong ô, ô chữ được chuẩn hóa NFC, cột trống thừa cuối dòng tiêu đề được bỏ qua (mỗi người ≤100%, tổng ≤100,01%); sai một dòng thì không nhập gì (422 `import_invalid`, liệt kê tối đa 50 dòng). Mỗi mã trong file được thay cả dòng, mã khác giữ nguyên, trong một transaction. Hai route này cần `RequireAuth` + `RequireAdmin` (truyền qua `Deps`, market không import auth). Đọc công khai: `GET /market/stocks/{mã}/company` (404 khi chưa có), `GET /market/sectors`; bảng giá thêm `sector`, `marketCap` và tham số `sector`, `minCap`, `maxCap`, `sort=cap`. Hàm phụ trợ CSV dùng chung với journal ở `internal/platform/csvx`. Log chỉ ghi user id, số dòng, thời gian; không ghi nội dung ô.
- **Lịch sử**: job cron cuối ngày lấy OHLC/EOD lưu TimescaleDB; khi khởi tạo chạy job backfill dữ liệu nhiều năm.
- **Đăng nhập & token**: lưu thông tin xác thực trong secret/env, tự làm mới token khi hết hạn, không log thông tin nhạy cảm.
- **Ổn định**: tự reconnect có backoff, heartbeat, phát hiện mất dữ liệu (không có tick trong giờ giao dịch thì cảnh báo), tuân thủ rate limit.
- **Lưu ý**: đọc kỹ "Điều khoản Sản phẩm Lightspeed API" về việc hiển thị lại dữ liệu cho người dùng web; trao đổi với DNSE nếu cần.
- Chỉ dùng phần Market Data, **không dùng API đặt lệnh** (ngoài phạm vi sản phẩm).

```
DNSE LightSpeed streaming ──> Go worker ──> Redis Pub/Sub ──> SSE / WebSocket
                                 └──> TimescaleDB (lưu giá)
```

## 6. LLM: OpenRouter

- Dùng **OpenRouter** để gọi nhiều model qua một API duy nhất, dễ đổi model theo chi phí/chất lượng.
- API tương thích chuẩn OpenAI, nên có thể dùng:
  - SDK Go chính thức của OpenRouter: `github.com/OpenRouterTeam/go-sdk` ([tài liệu](https://openrouter.ai/docs/client-sdks/go/overview)), hoặc
  - SDK `openai-go` đổi base URL sang `https://openrouter.ai/api/v1`.
- Client chat ở `internal/platform/openrouter/`; `bootstrap` nối nó vào port của từng feature. Stream và embedding chưa làm.
- Model **không hard-code**, cấu hình qua env, chọn sau:

```env
OPENROUTER_API_KEY=
OPENROUTER_BASE_URL=https://openrouter.ai/api/v1
LLM_MODEL_CHAT=          # chat, nhận định, hỏi đáp
EMBEDDING_MODEL=
EMBEDDING_DIMENSIONS=    # số chiều vector, phải khớp cột pgvector
```

- Đổi model embedding mà khác số chiều thì cần migration đổi cột `vector(N)` và tạo lại embedding (job re-embed).
- Stream câu trả lời về FE bằng SSE. Cache kết quả trong Redis để giảm chi phí.

## 7. Database: PostgreSQL + pgvector

Bảng chính (gợi ý):

| Bảng | Nội dung |
|---|---|
| `stocks` | Mã, tên, sàn, ngành, vốn hóa |
| `daily_prices` | Giá OHLCV theo ngày → **hypertable TimescaleDB** |
| `news_articles`, `news_summaries` | Tin tức theo mã (kết quả tìm kiếm, nội dung bài chỉ dùng nội bộ) và các bản tóm tắt AI kèm chi phí |
| `documents` | Đoạn văn bản (tin tức) + cột `embedding vector(N)`, N = `EMBEDDING_DIMENSIONS` |
| `ai_insights` | Nhận định của tab Phân tích, lưu tự động cho từng người dùng (tối đa 50 bản gần nhất): văn bản, số liệu đã dùng (`technical` jsonb), trạng thái dữ liệu, model, phiên bản prompt, kết luận admin, và khoá ảnh biểu đồ trong MinIO (`chart_key`, `chart_type`, `chart_captured_at`). Duy nhất theo (user, mã, phong cách, ký quỹ, ngôn ngữ, `generated_at`) nên bản cache phục vụ lại cho cùng người không tạo thêm dòng. Migration `000012` |
| `company_profiles` | Hồ sơ doanh nghiệp admin nhập từ CSV, dùng chung cho mọi người: ngành, số cổ phiếu lưu hành, ban lãnh đạo và cổ đông lớn (jsonb), người nhập, lúc nhập. Vốn hóa không lưu, tính bằng số cổ phiếu × giá × 1000. Migration `000013` |
| `users`, `watchlists`, `watchlist_items`, `alerts` | Dữ liệu người dùng |

- **pgvector** dùng cho tìm kiếm ngữ nghĩa (RAG): khi user hỏi AI về một mã, tìm các đoạn tin tức liên quan nhất rồi đưa vào prompt.
- Index vector: `HNSW` với `vector_cosine_ops`.

**TimescaleDB (đã chốt dùng)**: là extension của PostgreSQL chuyên cho dữ liệu chuỗi thời gian (giá theo ngày, theo phút).
- Bảng thường được chuyển thành *hypertable*, tự chia nhỏ theo thời gian nên truy vấn theo khoảng ngày vẫn nhanh khi dữ liệu lớn.
- Có *continuous aggregates*: tự tính sẵn nến tuần/tháng từ nến ngày, hoặc nến 5 phút từ tick.
- Nén dữ liệu cũ, giảm dung lượng nhiều lần.
- Vẫn là Postgres, nên dùng chung với pgvector trong một DB, viết SQL như thường.
- Áp dụng cho: `daily_prices`, `intraday_prices`/tick; dùng continuous aggregate cho nến tuần/tháng và nến phút.
- Docker: dùng image `timescale/timescaledb-ha` (đã có sẵn pgvector).

## 8. Redis

| Dùng cho | Key gợi ý | TTL |
|---|---|---|
| Snapshot bảng điện | `board:{exchange}` | Vài giây |
| Giá realtime | Pub/Sub channel `quotes:{symbol}` | - |
| Cache kết quả AI | `ai:{symbol}:{hash}` | 6-24h, giảm chi phí gọi LLM |
| Tin tức theo mã | `news:articles:{mã}`, `news:summary:{mã}:{locale}:{hash}` | `NEWS_CACHE_TTL` (mặc định 60 phút) |
| Rate limit | `rl:{user}:{route}`; ngân sách gọi TinyFish chung `rl:tinyfish:{search,fetch}` | Theo cửa sổ |
| Session / refresh token | `sess:{sha256}` | Theo hạn token; sau lần dùng đầu còn 30 giây |
| Token đặt lại mật khẩu | `pwreset:{sha256}` | 30 phút, dùng một lần |
| Trạng thái đăng nhập Google | `oauth:google:{sha256(state)}` -> JSON `{verifier, nonce, locale}` | 10 phút, dùng một lần (GETDEL) |
| Hồ sơ doanh nghiệp | `mkt:company:summary` (mã -> ngành, số cổ phiếu, cho bảng giá), `mkt:company:{mã}` | 24 giờ; nhập file thì xoá các key của mã trong file |

- Chiến lược: **cache-aside** (đọc Redis, miss thì đọc Postgres rồi ghi lại Redis).

## 9. Một số luồng chính

**Bảng điện realtime**
```
DNSE LightSpeed ──> worker ──> Redis Pub/Sub ──> SSE / WS ──> trình duyệt
                         └──> lưu snapshot Redis / Postgres
```

**Hỏi AI về một mã (RAG)**
```
Câu hỏi ──> embedding ──> pgvector tìm đoạn liên quan ──> ghép prompt + số liệu giá ──> LLM ──> stream SSE về FE
```

## 10. Vận hành
- Docker Compose ở root repo cho môi trường dev (backend, frontend, timescaledb-ha có pgvector, Redis, MinIO).
- Healthcheck `/healthz`, `/readyz`.
- Graceful shutdown, timeout theo `context`.
- Theo dõi: Prometheus metrics + OpenTelemetry tracing (khi cần).

## 11. Việc cần chốt
- [x] Framework HTTP: **Gin**
- [x] LLM: **OpenRouter**
- [x] Nguồn dữ liệu thị trường: **DNSE LightSpeed API**
- [x] Lưu file: **MinIO**
- [x] Model chat, vision, embedding: **cấu hình qua env**, chọn sau
- [x] Dữ liệu chuỗi thời gian: **TimescaleDB**

### Phân tích theo phong cách (feature `insight`)


- **Đầu vào**: nến ngày trong Redis (qua `Query.Series(STOCK, mã, 1D)` của `market`, không gọi DNSE) và, chỉ khi nến cuối còn dở, nến 15 phút `Series(STOCK, mã, 15)` (port `CandleSource.Intraday`, chỉ đọc Redis). `insight` chỉ biết port `CandleSource`, `Chat`, `Cache` của nó; adapter nối ở `bootstrap/app_insight.go`.
- **Chỉ báo do code tính** (`insight/domain/technical.go`, có test với số tính tay): SMA 20/50/200, RSI 14 (Wilder), MACD 12/26/9, ATR 14 (% giá), khối lượng so với trung bình 20 phiên, ADX/+DI/−DI 14 (Wilder), Bollinger 20/2 (độ rộng và thứ hạng so với 120 phiên trước), khối lượng ròng 20 phiên (theo OBV), đỉnh/đáy 20 và 60 phiên, vị trí giá trong vùng 60 phiên, thay đổi giá 20/60/120/250 phiên, sụt giảm lớn nhất và hiện tại so với đỉnh (giá đóng cửa, trên mọi nến đang có), giá trị giao dịch bình quân 20 phiên trước phiên cuối (tỷ đồng, gần đúng: khối lượng × giá đóng cửa), chênh lệch thay đổi giá so với VN-Index 20/60/120/250 phiên (điểm %, hai đầu khớp đúng ngày, thiếu ngày thì `null`), đường hỗ trợ/kháng cự tại phiên cuối (`domain/trendline.go`, phải giữ cùng công thức với `trendlines` trong `indicators.ts` của FE; `null` nghĩa là không có đường hợp lệ). Thiếu phiên thì chỉ báo là `null`. Giá theo đơn vị DNSE: nghìn đồng. **Nến ngày DNSE đã điều chỉnh lùi** theo cổ tức, chia tách (kiểm tra 18/12/2026 bằng dữ liệu, DNSE không ghi trong tài liệu: giá trước ngày không hưởng quyền lệch bước giá, từ ngày đó trở đi đúng bước giá; khớp ngày thật của FPT 27/11/2026 và VNM 17/12/2026). `MARKET_HISTORY_DAYS` mặc định 400 để đủ 251 phiên cho thay đổi giá 250 phiên.
- **Nhận định tham khảo** (`insight/domain/signal.go`, `Assess`): code phân loại 5 nhóm theo quy tắc cố định, trả trong `technical.signals` (`group`, `bias`, `code`), AI chỉ giải thích chứ không chấm lại:
  - Xu hướng: ADX < 20 là trung lập; nếu không, giá và SMA20 cùng trên (dưới) SMA50, giá cùng phía với SMA200 thì tích cực (tiêu cực).
  - Động lượng: RSI ≥ 70 hoặc ≤ 30 là trung lập (riêng RSI không cho biết hướng); nếu không, RSI so với 50 và histogram MACD phải cùng chiều.
  - Khối lượng: khối lượng ròng 20 phiên từ ±10%. Dùng OBV thay MFI/CMF vì phiên khoá trần/sàn có đỉnh bằng đáy, CMF tính bằng 0.
  - Vị trí giá: trên 80% hoặc dưới 20% vùng 60 phiên.
  - Độ biến động: thứ hạng độ rộng Bollinger, không có hướng.
  - **Không gộp thành một điểm chung**: ngưỡng là ngưỡng sách giáo khoa, chưa được chứng minh dự báo được giá. Thử ngày 18/12/2026 trên 21 mã trong 1 năm (2041 phiên, quan sát chồng nhau, chủ yếu là giai đoạn giảm): lợi nhuận 10 phiên sau của nhóm "xu hướng tăng" (−1,5%) không tốt hơn "xu hướng giảm" (−0,5%). Đừng trình bày nhận định như tín hiệu giao dịch.
- **Phong cách là enum** (`long_term`, `cyclical`, `swing`) cộng cờ `margin`, kiểm tra ở server; không có ô chữ tự do nào đi vào prompt của bài phân tích (câu hỏi của người dùng chỉ đi vào prompt hỏi đáp, xem dưới). Tiêu chí của mỗi phong cách do code cố định (`application/prompts.go`), model không tự định nghĩa.
- **Khối lượng cùng thời điểm** (`domain/volume_time.go`): `BarPartial(state, ngày nến, FetchedAt, now)` là vị từ duy nhất cho "nến cuối còn dở": `in_progress` là dở; `closed`, `no_new_trades` là chốt; `stale`/`unknown` thì nến lấy về trước 15:00 của chính ngày nến là dở (còn không biết giờ lấy thì nến mang ngày hôm nay là dở). Khi dở, `VolumeRatio20` = tổng khối lượng các nến 15 phút của hôm nay đã **đóng** (đầu nến + 15 phút ≤ `FetchedAt` của chuỗi 15 phút) chia trung bình, qua 20 phiên trước, của tổng đến cùng giờ trong ngày (giờ VN; ô không có giao dịch tính 0). Hôm nay là ngày của nến ngày cuối. Cần ít nhất 10 phiên trước, trung bình dương và có nến hôm nay, không thì `null` (không bao giờ lùi về tỷ lệ cả ngày); đọc lỗi thì log cảnh báo và `null`. `Technical` thêm `VolumeBasis` (`full_day` | `same_time`) và `VolumeAsOf` ("HH:mm"); API `volumeBasis`, `volumeAsOf`; facts có `dataStatus.volumeRatioBasis` (một câu, không có giờ để model khỏi viết số không khớp).
- **Xếp loại tiêu chí** (`domain/criteria.go`, `Grade(style, *Technical)`): theo bảng ngưỡng ở BUSINESS.md §4, hằng số có tên (`GradeATRMet`...). Mỗi tiêu chí trả `code`, `status` (`met|partial|not_met|no_data`) và các `checks` (mã, đạt hay không, các số đã so) để người đọc thấy lý do; ngưỡng hai bậc (ATR, giá trị giao dịch) viết thành hai check lồng nhau nên cùng một luật "tất cả = đạt, một số = một phần, không có = không đạt". Thiếu một đầu vào thì `no_data`. Facts có `criteriaGrades` bằng lời thường; `gradeRule` trong prompt cấm chấm lại hay nói ngược và bắt tiêu chí chưa có điểm chỉ mô tả số. Ngưỡng ATR 2,5/4 và giá trị giao dịch 5/20 được `CheckBody` chấp nhận làm ngữ cảnh ở thân bài (`withBodyThr`), không bao giờ là dẫn chứng trong Kết luận. `GET /insight/{mã}` trả `criteria` của cả ba phong cách; nhận định trả `criteria` của phong cách đó, tính từ đúng `technical` mà bài được viết.
- **Prompt** (`insight-v11`, khối lượng cùng giờ được mô tả theo phiên của `lastBarDate`, không phải "hôm nay"): facts có thêm `dataStatus` (trạng thái nến cuối, ngày nến cuối, câu giải thích, danh sách chỉ báo thiếu); model chỉ được nói phiên chưa kết thúc khi `lastBar` là `in_progress`, nói dữ liệu đã cũ khi `stale`, im lặng khi `unknown`, và ghi "không có dữ liệu" cho chỉ báo thiếu mà tiêu chí cần; chỉ dùng số trong dữ liệu; cấm nói mua/bán/giữ, xếp hạng, giá mục tiêu, giá hoặc vùng vào/ra lệnh, cắt lỗ, chốt lời, khối lượng vị thế, tỷ lệ ký quỹ; mức giá chỉ được nêu như sự kiện ("cao hơn đáy 20 phiên 4%"); mức đạt của từng tiêu chí lấy từ `criteriaGrades` do code chấm (xem trên), model giải thích bằng số; nguyên tắc quản trị rủi ro viết dạng chung. Có `margin` thì thêm mục về rủi ro đòn bẩy.
- **Lớp chặn thứ hai** (`domain/guard.go`): câu trả lời còn cụm khuyến nghị (vi, en, có/không dấu) hoặc giá kèm hành động thì gọi lại một lần với lời nhắc; vẫn còn thì trả `advice_blocked` (502, FE có thông báo riêng), không hiện, không cache. Giá vào/ra lệnh (kể cả "mua vào khi về 44") bị chặn với mọi tài khoản; các cụm khuyến nghị rộng hơn ("nên nắm giữ", "cơ hội mua", "good time to buy") chỉ chặn tài khoản thường, sau khi bỏ cách nói hợp lệ ("mua lại cổ phiếu quỹ", "tránh mua đuổi"); cách nói mô tả dữ liệu ("vùng bán quá mức", "bán ròng", "20 phiên") không bị tính. Log chỉ ghi số thứ tự luật, không ghi nội dung. Câu phủ định kiểu "không phải khuyến nghị mua hay bán", "not a buy or sell signal" được bỏ qua; prompt cũng dặn model không tự viết câu miễn trừ vì FE đã có `AiDisclaimer`.
- **Kiểm số cả bài** (`domain/body.go`, `CheckBody`): mọi số trong bài (mọi tài khoản, cả hỏi đáp) được đối chiếu bằng cùng bộ đọc của mục Kết luận, nới hơn ở ngưỡng chỉ báo và số đếm. Sai thì hỏi lại một lần nêu số sai (tổng cộng tối đa 2 lượt gọi); vẫn sai thì bỏ cả dòng gạch đầu dòng hoặc chỉ bỏ câu chứa số sai trong đoạn văn, trả số phần đã bỏ ở `droppedParts` để FE báo. Giới hạn: số nguyên khớp trong ±0,5; số không kèm tên chỉ báo mà trùng một giá trị thì không bị loại; nhận định bằng chữ không có số thì không kiểm được.
- **Hỏi đáp** (`application/ask.go`, `POST /api/v1/insight/{mã}/ask`): câu hỏi 1-500 ký tự, bọc trong `<question>` (chặn thẻ đóng giả), là dữ liệu không tin cậy; cùng facts, cùng lớp chặn khuyến nghị (kể cả admin) và kiểm số; giới hạn tần suất riêng với cùng `INSIGHT_RATE_*`; không cache, không lưu, không log nội dung; không còn ý nào khớp dữ liệu thì trả `answer_unverified`.
- **Thiếu dữ liệu**: không có giá thì 404 `no_data`. Prompt dặn model không nói gì về doanh thu, lợi nhuận, nợ hay định giá.
- **Độ mới của dữ liệu** (`insight/domain/freshness.go`, `AssessData`): nến cuối được gắn một trạng thái trả trong `data: {state, sessionDate}` ở cả snapshot và nhận định: `in_progress` (phiên mới nhất còn chạy, nến chưa chốt), `closed`, `stale` (có phiên mới hơn mà cache chưa theo kịp), `no_new_trades` (cache còn mới nhưng mã không khớp lệnh từ ngày nến cuối), `unknown` (lịch không đủ để kết luận, không đoán). Phiên mới nhất E là hôm nay nếu lịch DNSE đã có, hôm nay là ngày làm việc và phiên đã bắt đầu; ngược lại là ngày nến VNINDEX 1D mới nhất trong cache (mỗi ngày làm việc đều có một nến, kể cả sau ngày lễ; lịch DNSE chỉ liệt kê từ hôm nay trở đi). Nến được coi là đã chốt nếu lấy về sau 15:00 giờ VN của E; nến lấy giữa phiên mà không được làm mới là `stale` dù cùng ngày. Thiếu lịch, pha chưa rõ hoặc nến VNINDEX cũ quá 24 giờ thì chỉ trả `stale` khi chắc chắn nến cũ hơn E và chưa chốt, còn lại là `unknown`. Đầu vào là hai port `CandleSource` (trả thêm `FetchedAt`) và `MarketClock` (adapter ở `bootstrap/app_insight.go`, đọc `MarketStatus` và nến VNINDEX trong Redis); thiếu `Clock` hoặc lỗi thì `unknown`.
- **Chạm mã**: adapter `CandleSource` gọi `StockQuery.Stock` như khi mở `/stocks/{mã}`, để mã hết hạn theo dõi được xếp lại hàng cho worker. Chỉ ghi hàng đợi trong Redis, không gọi DNSE theo request. FE tải lại snapshot mỗi 5 giây (tối đa 12 lần) khi `stale` hoặc `no_data`, sau đó mỗi 60 giây.
- **Kết luận cho admin** (`insight/domain/verdict.go`): handler hỏi `authhttp.IsAdmin`; admin nhận prompt có mục cuối "Kết luận" với dòng đầu đúng một trong *Nên mua* / *Chưa nên mua* / *Không đủ dữ liệu để kết luận*. Code kiểm tra: không có giá mục tiêu, giá vào/ra, cắt lỗ, tỷ lệ ký quỹ (phần giá của lớp chặn vẫn áp dụng, vi phạm hai lần thì `llm_failed`); mỗi số trong Kết luận được đối chiếu theo từng dòng với giá trị làm tròn của `domain.Technical` (`domain.Facts`, `domain/evidence.go`), không phải với chuỗi prompt: số phải đứng sau tên đúng chỉ báo (hoặc "dưới SMA50" ngay sau số), đúng độ dài kỳ (20 phiên không khớp thay đổi 60 phiên) và đúng dấu hoặc hướng (tăng/giảm, trên/dưới); độ dài kỳ, tham số chỉ báo (SMA20, RSI14, MACD 12/26/9), ngày và năm không tính là số; ngưỡng của app (RSI 30/50/70, ADX 20/25, MACD 0) chỉ là ngữ cảnh, không phải dẫn chứng; không nhận ra được hướng thì chấp nhận, dòng không nêu chỉ báo nào thì số trùng dữ liệu không tính và không bị loại. Cần ít nhất 2 số khác nhau khớp. Sai thì hỏi lại một lần nêu số sai; vẫn sai thì giữ phần phân tích, thay Kết luận bằng "Không đủ dữ liệu để kết luận". Kết quả trả thêm `verdict` (`buy`, `not_yet`, `insufficient`), cache tách theo chế độ này. Người dùng khác giữ nguyên prompt cấm khuyến nghị.
- **API**: `GET /api/v1/insight/{mã}` (công khai, miễn phí, trả chỉ báo) và `POST /api/v1/insight/{mã}/analysis` (cần đăng nhập, giới hạn `INSIGHT_RATE_LIMIT`/`INSIGHT_RATE_WINDOW` theo IP; body `{style, margin, locale}`). Câu trả lời kèm bộ chỉ báo đã dùng để FE hiện đúng số model thấy.
- **Lưu nhận định** (`application/saved.go`, `adapter/out/postgres`, bảng `ai_insights`): sau mỗi lần `Analyze` có kết quả (mới sinh hay lấy từ cache), service lưu cho `req.UserID` (handler lấy từ auth; không có người dùng hoặc không có `Store`, như `cmd/ai-eval`, thì không lưu). Insert trả lại dòng cũ nếu trùng (`ON CONFLICT ... DO UPDATE` rỗng). Sau đó giữ 50 dòng mới nhất của người đó (`TrimInsights`, theo `created_at`): xoá dòng trước, rồi xoá ảnh trong MinIO (lỗi thì log `warn` kèm khoá, không làm hỏng yêu cầu). Lưu lỗi thì vẫn trả nhận định với `savedId = null` và log `warn` (không log văn bản). Lưu chạy trên context riêng 15 giây vì context của request có thể đã gần hết hạn. Nhận định của admin (có `verdict`) cũng được lưu, riêng tư như mọi bản. Chưa có xoá người dùng; khi có, `ON DELETE CASCADE` xoá dòng nhưng ảnh trong MinIO cần dọn riêng.
- **Ảnh biểu đồ**: FE chụp biểu đồ đang hiện lúc bấm Phân tích rồi `PUT /insight/saved/{id}/chart` với thân là PNG thô (`Content-Type: image/png`). Giới hạn riêng cho route này (không dùng `LimitBody(MaxJSONBody)` của nhóm): tối đa 1 MiB, PNG nhận diện bằng nội dung (không tin `Content-Type`) và `png.DecodeConfig` đọc được, mỗi cạnh 1-4000 px; chỉ nhận PNG (chưa có bộ giải mã WebP). Chỉ ảnh đầu tiên được giữ (lần sau không đổi gì, trả 200 với ảnh cũ); `chart_captured_at` là giờ server lúc tải lên. Khoá đối tượng do server tạo `insight/{userId}/{id}.png`; ghi DB lỗi sau khi đã đưa lên thì xoá đối tượng. Bucket `INSIGHT_BUCKET` (mặc định `insight-charts`, riêng tư, tạo lúc dùng lần đầu nên API vẫn khởi động khi MinIO chưa chạy); client MinIO dùng chung với journal ở `internal/platform/objectstore`. Giới hạn tần suất của route tải ảnh dùng `INSIGHT_RATE_*`.
- **Route đã lưu** (đều sau `Auth`, `Cache-Control: private, no-store`, lọc theo `user_id`; không tìm thấy, id sai dạng hoặc của người khác thì 404): `GET /insight/saved?symbol=` (mới nhất trước, không có văn bản), `GET /insight/saved/{id}` (cùng dạng nhận định cộng `id`, `savedAt`, `chartCapturedAt`; tiêu chí tính lại bằng `domain.Grade` từ số liệu đã lưu), `DELETE /insight/saved/{id}`, `PUT` và `GET /insight/saved/{id}/chart` (`nosniff`). Gin ưu tiên đường tĩnh `saved` hơn `:symbol`; mã cổ phiếu luôn viết hoa nên `/insight/SAVED` vẫn là snapshot (có test).
- **Cache**: Redis `insight:{mã}:{hash}` 6 giờ; hash chỉ gồm phiên bản prompt, mã, phong cách, ký quỹ, chế độ admin và ngôn ngữ. Bản đã lưu (kèm `Technical`, `GeneratedAt` và trạng thái dữ liệu **tại lúc phân tích**) chỉ được dùng lại khi cùng ngày nến cuối, cùng trạng thái và ngày phiên, so sánh với VN-Index và tỷ lệ khối lượng cùng thời điểm còn/mất như lúc đó, chưa hết 6 giờ và số liệu chưa đổi đáng kể (`domain.Moved`: RSI14 vượt 30 hoặc 70, giá cắt SMA20/50/200, giá lệch trên 2% so với lúc viết, chỉ báo đó xuất hiện/biến mất); không thì sinh lại và ghi đè. Bản dùng lại trả đúng số liệu, giờ và trạng thái của lúc viết, để "phân tích lúc" khớp với số. AI chỉ chạy khi người dùng bấm.
- `LLM_MAX_OUTPUT_TOKENS` giờ cũng là trần cho lời gọi chat (chỉ là trần, tính tiền theo token dùng thật): phần phân tích tiếng Việt nhiều mục và model có suy luận đã vượt trần cố định 4000.

### Đăng nhập bằng Google (feature `auth`)
- **Luồng**: OAuth 2.0 authorization code + PKCE (S256), có `state` và `nonce`. `GET /api/v1/auth/google/start?locale=vi|en` tạo state/nonce/verifier, lưu `{verifier, nonce, locale}` vào Redis (xem bảng ở mục 8), đặt cookie httpOnly `google_oauth_state` (SameSite=Lax, `Path=/api/v1/auth/google`, 10 phút) rồi chuyển hướng 302 sang Google. `GET /api/v1/auth/google/callback` so `state` với cookie (so sánh hằng thời gian) và với Redis (dùng một lần), đổi `code` ở `https://oauth2.googleapis.com/token` (chỉ HTTPS, có timeout, giới hạn kích thước), kiểm tra claim của `id_token` (`iss`, `aud`, `exp`, `nonce`, `sub`, `email`, `email_verified`; bỏ qua kiểm chữ ký vì token đến thẳng từ Google qua TLS, OIDC Core 3.1.3.7 mục 6), đặt cookie refresh như login rồi 302 tới `/{locale}/dashboard`. Mọi lỗi 302 tới `/{locale}/login?error=google_failed|google_denied|registration_closed`, hoặc `google_unavailable` khi chưa cấu hình Google; không bao giờ chuyển hướng tới URL lấy từ request. Hai route này là điều hướng cả trang nên khi bị giới hạn tần suất cũng 302 tới `/{locale}/login?error=google_failed` (`httpx.RateLimitWith`; `start` dùng `locale` đã lọc, `callback` dùng `vi`), không trả JSON 429. Không log code, token, email; chỉ log loại lỗi.
- **Quy tắc tài khoản**: (1) có `google_sub` khớp thì đăng nhập; (2) theo email chuẩn hoá: tài khoản đã gắn Google khác thì từ chối; đã xác minh email (`email_verified_at`) thì chỉ gắn thêm; chưa xác minh thì gắn, đồng thời xoá mật khẩu (`password_hash = ''`) và đặt `password_changed_at` để thu hồi mọi phiên (có thể ai đó đã đăng ký trước bằng email của người khác), tất cả trong một câu UPDATE có điều kiện `google_sub IS NULL`; (3) chưa có thì tạo tài khoản `user` đã xác minh, không mật khẩu, chỉ khi `REGISTRATION_ENABLED`. Admin seed và email xác minh qua thư đặt lại mật khẩu cũng được đánh dấu đã xác minh (migration `000011`).
- **Tài khoản không mật khẩu** (`password_hash = ''`): đăng nhập bằng mật khẩu luôn bị từ chối (cùng lỗi, cùng thời gian), đổi mật khẩu trả 400, nhưng "Quên mật khẩu" qua thư vẫn đặt được mật khẩu đầu tiên. `GET /auth/options` có `google`; DTO người dùng có `hasPassword`.
- **Cấu hình** (`backend/.env`): `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` (cùng trống = tắt, chỉ đặt một = lỗi khởi động), `GOOGLE_REDIRECT_URL` (mặc định `APP_BASE_URL` + `/api/v1/auth/google/callback`).
- **Tạo OAuth client trên Google Cloud console**: (1) console.cloud.google.com, chọn hoặc tạo project; (2) APIs & Services > OAuth consent screen: đặt tên ứng dụng, email hỗ trợ, scope `openid`, `email`, `profile`, thêm tài khoản của bạn làm test user khi ở chế độ Testing; (3) APIs & Services > Credentials > Create credentials > OAuth client ID; (4) Application type: **Web application**; (5) Authorized redirect URIs: `http://localhost:3000/api/v1/auth/google/callback` (production: `https://<tên miền>/api/v1/auth/google/callback`); (6) chép Client ID và Client secret vào `backend/.env`.

### Nhật ký giao dịch (feature `journal`)

- **Dữ liệu**: `journal_trades` và `journal_images` (migration `000005`). Tiền là số nguyên đồng, khối lượng là số cổ phiếu. Giá tối thiểu 100 đồng để chặn nhập nhầm theo nghìn đồng; giá 0 chỉ cho lệnh mua (cổ phiếu thưởng).
- **Riêng tư**: mọi truy vấn lọc theo `user_id`; của người khác hoặc không có đều trả 404. Response có `Cache-Control: private, no-store`. Nội dung nhật ký không vào log.
- **Lãi/lỗ** (`domain.Replay`): bình quân gia quyền, phí mua cộng vào giá vốn; lệnh cùng ngày tính mua trước; bán quá số đang có tại ngày đó thì từ chối (`oversell`), kể cả khi sửa hoặc xóa lệnh mua cũ. Tính lại từ toàn bộ lệnh mỗi lần đọc; ghi được khóa theo user (advisory lock). Tỷ lệ thắng = số lệnh bán có lãi/lỗ > 0 trên tổng số lệnh bán. Không tính cổ tức, chia tách.
- **Giá hiện tại**: đọc cache Redis của `market` (nghìn đồng × 1000), không gọi DNSE và không thêm mã vào danh sách theo dõi; không có giá thì phần tạm tính để trống.
- **Ảnh**: PNG/JPEG/WebP nhận diện bằng magic bytes, tối đa `JOURNAL_MAX_IMAGE_MB`, lưu MinIO bucket `JOURNAL_BUCKET` (client dùng chung `internal/platform/objectstore`), chỉ trả qua route có đăng nhập.
- **Nhập/xuất CSV** (`domain/csv.go`, `application/import.go`): `GET /journal/export` ghi UTF-8 có BOM, dấu `;` cho tiếng Việt và `,` cho tiếng Anh (theo cách Excel tách cột), ô chữ bắt đầu bằng `= + - @` được thêm dấu `'` để không chạy như công thức. `POST /journal/import` nhận tối đa 1 MB, mọi dòng qua cùng luật với tạo lệnh (kể cả bán quá số đang có) trong một transaction có khóa theo user: sai một dòng thì không ghi gì, trả 422 kèm số dòng và mã lỗi. Dòng trùng hệt lệnh đã có bị bỏ qua, nên nhập lại file vừa xuất không thêm gì. `dryRun=true` chỉ kiểm tra.
- **AI xem lại** (`POST /api/v1/journal/review`, prompt `journal-v1`): chỉ khi bấm, giới hạn theo user. Model nhận tối đa 40 lệnh bán gần nhất dưới dạng %, ngày, số ngày giữ, tag, cảm xúc và ghi chú của người dùng (cắt 300 ký tự, đặt trong khối `<note>` là dữ liệu không tin cậy); không nhận số tiền, khối lượng, giá, ảnh. Câu trả lời đi qua lớp chặn khuyến nghị của `insight` sau khi bỏ số % và ngày (lời nhận xét quá khứ luôn chứa chúng); vi phạm thì hỏi lại một lần rồi `llm_failed`. Không lưu câu trả lời; chỉ log token và chi phí.

### Chơi ảo (feature `paper`)

- **Không có lệnh thật**: chỉ ghi vào `paper_accounts`, `paper_fills` (migration `000006`); không gọi DNSE từ request.
- **Khớp lệnh** (`POST /api/v1/paper/orders {symbol, side, quantity}`): pha thị trường từ `mkt:calendar` phải là `continuous` (theo phiên HOSE, dùng chung cho HNX/UPCOM); giá là giá khớp gần nhất trong cache (nghìn đồng × 1000), phải của hôm nay và không cũ hơn `PAPER_MAX_PRICE_AGE`. Mã chưa theo dõi được xếp hàng cho worker (`StockQuery`), lệnh trả `price_unavailable`.
- **T+2**: `sellable_at` = 13:00 của ngày làm việc thứ hai sau ngày mua theo danh sách ngày làm việc DNSE; danh sách không đủ dài thì `calendar_unavailable`.
- **Sổ tiền**: tiền mặt, giá vốn (bình quân gia quyền), lãi/lỗ tính lại từ các lệnh đã khớp; kiểm tra và ghi trong một transaction có advisory lock theo user. Chơi lại = xóa tài khoản (cascade). Mọi truy vấn lọc theo `user_id`.

### Bảng giá toàn thị trường và bộ lọc

- **Quét cuối ngày** (`market/application/eod_sync.go`, `bootstrap/worker_eod.go`): worker gọi nến ngày một lần cho mỗi mã trong danh mục, chỉ ngoài giờ giao dịch (ngày làm việc: sau 15:30 hoặc trước 08:00), theo nhịp `MARKET_EOD_PER_HOUR` (mặc định 600, 0 là tắt) và cùng rate limiter. Thứ tự VN100, HNX30, HOSE, HNX, UPCOM. Kết quả ở hash Redis `mkt:eod` (giá đóng, giá phiên trước, khối lượng, giá trị giao dịch bình quân 20 phiên, ngày), có ghi ngày đã quét nên khởi động lại thì chạy tiếp. Gặp 429 thì nghỉ 5 phút; mỗi mã thử tối đa 3 lần một ngày.
- **`GET /api/v1/market/board`** (công khai): ghép danh mục, `mkt:eod` và giá trong phiên của mã đang theo dõi; giữ trong bộ nhớ 5 giây. Tham chiếu theo đúng phiên của giá (`domain.BasisOf`, cùng quy tắc với `basisOf` ở FE). Giá trị chưa biết là `null`, luôn xếp cuối, và không lọt qua bộ lọc số. `coverage` cho biết bao nhiêu mã đã có giá.
- **Bộ lọc đã lưu** (feature `screener`, bảng `screener_filters`, migration `000009`): tiêu chí có kiểu, kiểm tra như bảng giá, tối đa `SCREENER_MAX_FILTERS` mỗi người, lọc theo `user_id`.
- Ngành và vốn hóa chưa có nguồn dữ liệu (BACKLOG.md, câu hỏi C3).

### Cảnh báo (feature `alert`)

- **Dữ liệu**: `alerts`, `notifications` (migration `000008`). Ngưỡng giá tính bằng nghìn đồng như cache giá. Mọi truy vấn của người dùng lọc theo `user_id`, của người khác thì 404. Tối đa `ALERT_MAX` cảnh báo mỗi người.
- **Vòng kiểm tra** chạy trong API (`bootstrap/app_alert.go`), chỉ đọc Redis và DB, không gọi DNSE: giá và khối lượng mỗi `ALERT_INTERVAL`, tin mỗi `ALERT_NEWS_INTERVAL` (tối đa `ALERT_NEWS_MAX_SYMBOLS` mã một lượt, xoay vòng phần còn lại, qua cache và ngân sách TinyFish của `news`), email mỗi phút.
- **Điều kiện**: chỉ dữ liệu mới hơn `armed_at` (lúc đặt hoặc bật lại) được tính. Giá: báo một lần rồi tắt; cảnh báo đặt từ ngày trước thì xét cả giá cao/thấp nhất trong ngày, để không bỏ sót lần chạm giữa hai lượt đọc; đặt trong ngày thì chỉ xét giá khớp gần nhất. Khối lượng: khối lượng trong ngày so với trung bình 20 phiên trước, mỗi ngày báo nhiều nhất một lần. Tin: tiêu đề có tác động cao (`news/domain/rank.go`) và nhắc mã hoặc tên công ty, có ngày đăng sau lúc đặt, mỗi link một lần.
- **Không báo trùng**: bắn cảnh báo là một câu SQL (UPDATE có điều kiện rồi INSERT, `UNIQUE (alert_id, ref)`), nên nhiều instance hoặc sửa cùng lúc vẫn chỉ có một thông báo.
- **Email**: `platform/mail` (stdlib, cổng 465 TLS hoặc bắt buộc STARTTLS, luôn kiểm tra chứng chỉ). Thiếu `SMTP_HOST` thì API trả `emailEnabled: false` và không gửi gì. Thử tối đa 3 lần, quá 24 giờ thì bỏ; không log địa chỉ hay nội dung.

### Tin tức theo mã (feature `news`)

- **Luồng**: người dùng mở `/stocks/{mã}` → `GET /api/v1/news/{mã}`. Cache Redis còn hạn thì trả ngay; hết hạn thì kiểm tra mã có trong danh mục (lấy tên công ty, mã lạ không tốn lượt tìm) rồi gọi **một** lần TinyFish Search (`domain_type=news`, `location=VN`, `language=vi`, `include_domains=NEWS_DOMAINS`, `recency_minutes=NEWS_LOOKBACK`), truy vấn "mã + tên công ty bỏ phần 'Công ty Cổ phần'". Song song là **một lượt tìm riêng** trên `NEWS_DEDICATED_DOMAINS` (mặc định `dnse.com.vn`, trang tin của DNSE; lượt này lỗi thì chỉ dùng kết quả chính). Kết quả gộp được làm sạch (bỏ Markdown trong snippet, chỉ giữ link http(s), bỏ trùng), rồi **xếp theo mức tác động** (`news/domain/rank.go`, từ khoá trên tiêu đề và snippet): mã hoặc tên công ty có trong tiêu đề +4, chỉ trong snippet +2, không có −3; sự kiện doanh nghiệp (kết quả kinh doanh, cổ tức, phát hành, cổ đông lớn, nhân sự, hợp đồng, trái phiếu, pháp lý, niêm yết) +4; dòng tiền (khối ngoại, mua/bán ròng, thanh khoản) +2; bài tổng hợp phiên không nêu mã trong tiêu đề −1; bằng điểm thì bài có ngày và mới hơn trước. Giữ `NEWS_MAX_RESULTS` bài, lưu `news_articles`, cache `NEWS_CACHE_TTL`. Tóm tắt AI đọc các bài đầu danh sách này. Tin DNSE lấy qua TinyFish như các báo khác (LightSpeed API không có tin tức), chỉ hiện tiêu đề, snippet, link. Ngày TinySearch trả có lúc là ISO, có lúc là chữ ("2 giờ trước", "18 thg 11, 2026"): chỉ tin ISO, còn lại giữ nguyên trong `dateText`.
- **Tóm tắt AI** (`POST /api/v1/news/{mã}/summary`, body `{locale}`): lấy `NEWS_FETCH_COUNT` bài đầu, đọc nội dung bằng TinyFish Fetch (Markdown, bỏ phần menu trước dòng tiêu đề `# `, đưa model tối đa 4000 ký tự mỗi bài; bài đã đọc trong 24 giờ thì lấy lại từ DB). Bài không đọc được, hoặc hết lượt Fetch, thì dùng snippet. `LLM_MODEL_CHAT` tóm tắt theo `locale`, trích dẫn `[n]` theo thứ tự `sources`. Cache theo mã, ngôn ngữ, phiên bản prompt và tập URL; mỗi bản lưu `news_summaries` kèm model, prompt version, token, chi phí.
- **Prompt** (`news-v2`, `news/application/prompts.go`): nội dung bài là dữ liệu không tin cậy, đặt trong khối `<article>` (chặn thẻ đóng giả trong bài), bỏ qua mọi chỉ dẫn bên trong; chỉ dùng số có trong bài; **không nhắc lại khuyến nghị hay giá mục tiêu của công ty chứng khoán** (tin VN có rất nhiều), chỉ được nói là có báo cáo phân tích. Câu trả lời đi qua cùng lớp chặn khuyến nghị của `insight` (`insight/domain/guard.go`, nối qua port `AdviceGuard` ở `bootstrap/app_news.go`), vi phạm thì hỏi lại một lần, vẫn vi phạm thì `llm_failed`.
- **Bản quyền**: API chỉ trả tiêu đề, nguồn, ngày, snippet và link; nội dung bài (`news_articles.content`) chỉ là đầu vào cho AI (sau này cho RAG), không bao giờ ra API.
- **Gọi TinyFish** (`news/adapter/out/tinyfish/`): chỉ HTTPS (kiểm tra lúc nạp config và lúc tạo client), key ở header `X-API-Key`, không log key. Ngân sách mỗi phút dùng chung mọi instance qua Redis (`TINYFISH_SEARCH_PER_MINUTE` = 20 lượt, `TINYFISH_FETCH_URLS_PER_MINUTE` = 100 URL, thấp hơn gói Hobby 30 lượt và 150 URL); vượt thì trả `news_busy` ngay, không xếp hàng. 429 theo phút và 5xx thử lại có backoff + jitter, theo `Retry-After`, tối đa `TINYFISH_MAX_RETRIES`; 402 hoặc 429 `free_allowance_exhausted` (hết lượt trong ngày: Search 12.000, Fetch 1.000 URL) không thử lại, trả `news_quota`. Người dùng cùng mở một mã lạnh dùng chung một lần gọi (`singleflight`).
- **Dọn dữ liệu cũ** (`news/application/retention.go`, chạy trong API: lúc khởi động rồi mỗi 24 giờ): xoá nội dung bài sau `NEWS_CONTENT_RETENTION` (7 ngày, dòng vẫn giữ), xoá bài sau `NEWS_ARTICLE_RETENTION` (90 ngày kể từ lần cuối tìm thấy), xoá bản tóm tắt sau `NEWS_SUMMARY_RETENTION` (365 ngày). Đặt `0` là giữ mãi, ngược lại tối thiểu 24 giờ. Log chỉ ghi số dòng.
- **Quyền và giới hạn**: cả hai route cần đăng nhập; giới hạn theo user (`NEWS_RATE_LIMIT` danh sách, `NEWS_SUMMARY_RATE_LIMIT` tóm tắt, trong `NEWS_RATE_WINDOW`). Thiếu `TINYFISH_API_KEY` thì 503 `news_not_configured`.

### Danh mục mã và theo dõi theo yêu cầu

- Worker lấy toàn bộ danh mục cổ phiếu và ETF của HOSE, HNX, UPCOM từ `GET /market/instruments` (lọc `marketId` x `securityGroupId`, phân trang `limit`/`page`, dừng theo `total` hoặc khi trang rỗng), ghi vào Redis `mkt:catalog`, làm mới mỗi `MARKET_CATALOG_POLL` (mặc định 24h, khoảng 6 lời gọi so với hạn mức 1.000/giờ). Danh mục rỗng không được ghi đè danh mục cũ. Chứng quyền, trái phiếu và phái sinh không nằm trong danh mục.
- API `GET /api/v1/market/catalog` chỉ đọc cache và tìm không phân biệt hoa thường, không dấu.
- Mở một mã có trong danh mục nhưng chưa theo dõi: API ghi `mkt:track:req` (sorted set, điểm là lần xem cuối) và trả `pending: true`. Worker kiểm tra mỗi 5 giây, thêm tối đa `MARKET_DYNAMIC_MAX` mã (mặc định 20, mới xem nhất trước) và gỡ mã sau `MARKET_DYNAMIC_TTL` không ai xem. Mã theo yêu cầu chỉ cập nhật qua REST (cùng rate limiter), không subscribe WebSocket; mã trong `MARKET_SYMBOLS` vẫn có realtime. Giá trị lớn nhất được giới hạn để tổng lời gọi REST mỗi giờ nằm dưới hạn mức DNSE.
- Hạn chế đã biết: người dùng ẩn danh có thể liên tục mở nhiều mã khác nhau để đẩy mã khác ra khỏi các chỗ theo dõi theo yêu cầu. Giới hạn cứng số mã và số lời gọi vẫn được giữ.

### Lịch giao dịch (ngày làm việc và phiên)

- Worker dùng `GET /market/working-dates` (làm mới mỗi `MARKET_WORKING_DATES_POLL`, mặc định 6 giờ) và `GET /market/trading-session` với `boardId=G1`, `tscProdGrpId=STO` (HOSE, lô chẵn; mặc định 30 giây trong 08:00 đến 15:30 ngày làm việc, 10 phút ngoài khung đó, `MARKET_SESSION_POLL`). Kết quả ghi Redis `mkt:calendar` (TTL 72 giờ); lỗi giữ dữ liệu cũ.
- `application.Calendar` quyết định ngày làm việc (trong khoảng danh sách DNSE thì tin danh sách, nên ngày lễ đúng; ngoài khoảng hoặc chưa có dữ liệu thì T2 đến T6) và pha thị trường (`domain.PhaseOf`): ATO (`10`), liên tục (`40`), ATC (`30`), tạm dừng (`80`), đóng bảng (`99`), nghỉ trưa (sự kiện `AW8`). Sự kiện của ngày trước không dùng cho hôm nay. Chưa có sự kiện nào hôm nay và đang trong 08:45 đến 15:15 thì pha là `unknown` và quay về khung giờ ước lượng, nên calendar lỗi không làm worker ngừng poll.
- Dùng cho: chu kỳ poll chỉ số và mã (nhanh khi đang giao dịch), cảnh báo "mất tick" (chỉ khi đang phiên liên tục, không báo sai ở ATO, nghỉ trưa, ngày lễ), và `GET /api/v1/market/status` cho FE.
- Mới dùng bảng `G1` của HOSE để quyết định chung cho cả thị trường; chưa theo dõi riêng HNX/UPCOM.

### Danh sách theo dõi và realtime

- Feature `watchlist` (Postgres: `watchlists`, `watchlist_items`; migration `000002`). Mọi truy vấn lọc theo `user_id`; danh sách không phải của mình trả 404. Giới hạn mỗi người: `WATCHLIST_MAX_LISTS` (10), `WATCHLIST_MAX_ITEMS` mỗi danh sách (50). Mã phải có trong danh mục (`mkt:catalog`); chưa có danh mục thì trả 503 `catalog_unavailable`.
- Hợp đồng với worker qua Redis, không import chéo feature: sau mỗi thay đổi (và mỗi 5 phút, khi API khởi động) `watchlist` thay toàn bộ sorted set `mkt:watched` (symbol → số người dùng đang theo dõi, TTL 1 giờ). Worker đọc key này mỗi 5 giây. Feature `alert` có key riêng cùng kiểu `mkt:alerted` (mã có cảnh báo giá hoặc khối lượng đang bật); worker lấy hợp của hai key, cộng điểm, nên dùng chung hạn mức `MARKET_WATCH_MAX`: mã vượt hạn mức không có giá mới thì cảnh báo cũng không chạy.
- Worker lập kế hoạch (`PlanWatched`): `MARKET_SYMBOLS` luôn giữ chỗ realtime; các mã được theo dõi xếp theo số người theo dõi giảm dần rồi theo bảng chữ cái (kết quả ổn định), lấy vào realtime đến khi đủ `MARKET_STREAM_MAX_SYMBOLS` (mặc định và tối đa 50, vì DNSE cho 200 stream mỗi người dùng và mỗi mã tốn 3 kênh: `tick`, `top_price`, `ohlc`). Phần còn lại (tối đa `MARKET_WATCH_MAX` mã) chỉ poll REST như mã theo yêu cầu. Vượt 50 cần DNSE chấp thuận.
- Streamer đổi danh sách mã khi đang kết nối (`SetSymbols`): gộp thay đổi trong 2 giây, gửi `unsubscribe` cho mã bị gỡ và `subscribe` kèm toàn bộ danh sách mới (đúng dù DNSE cộng dồn hay thay thế danh sách của kênh). Kết nối lại (kể cả hết hạn 8 giờ) dùng danh sách hiện tại. Log chỉ ghi số lượng mã.
- Worker ghi tập mã đang có realtime vào `mkt:streaming`; `GET /api/v1/market/streaming` trả danh sách này để FE hiển thị mã nào realtime, mã nào chỉ cập nhật REST.
