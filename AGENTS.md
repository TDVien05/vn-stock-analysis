# AGENTS.md

Hướng dẫn cho coding agent làm việc trên repo này. Repo gồm `backend/` (Go), `frontend/` (Next.js), `docs/` và `docker-compose.yml` ở root.

## Tài liệu gốc

| File | Nội dung | Ưu tiên |
|---|---|---|
| [docs/BUSINESS.md](docs/BUSINESS.md) | Nghiệp vụ: người dùng làm được gì, cái gì ngoài phạm vi | Cao nhất. Không thêm tính năng ngoài file này khi chưa được duyệt |
| [docs/BE_ARCHITECTURE.md](docs/BE_ARCHITECTURE.md) | Backend: Go, Hexagonal, DB, Redis, nguồn dữ liệu, LLM | Quyết định về backend |
| [docs/FE_ARCHITECTURE.md](docs/FE_ARCHITECTURE.md) | Frontend: Next.js, cấu trúc feature, realtime, auth, i18n | Quyết định về frontend |
| [docs/DESIGN.md](docs/DESIGN.md) | Giao diện: màu, font, component, biểu đồ, chuyển động | Mọi thứ người dùng nhìn thấy |
| [docs/AI_QUALITY.md](docs/AI_QUALITY.md) | Kế hoạch giảm bịa và tăng độ chi tiết cho nội dung AI (checklist Q1-Q11, nhật ký đo) | Đọc trước khi sửa prompt hay luồng AI |

Khi các file mâu thuẫn: BUSINESS.md thắng về phạm vi; file kiến trúc thắng về kỹ thuật. Nếu AGENTS.md lệch với docs thì docs đúng, sửa lại AGENTS.md. Mục nào trong docs ghi "đề xuất" hoặc chưa đánh dấu `[x]` là chưa chốt: hỏi trước khi xây trên nó.

## Phân công model

Agent chính (thread người dùng đang chat) là người điều phối: gặp trigger thì tự giao việc bằng tool `delegate_task` của T3 Code (khi có `/goal` thì dùng `Agent`, xem bên dưới), không cần người dùng nhắc. Mục này là yêu cầu thường trực của người dùng về việc giao việc cho agent con.

| Trigger | `role` | `providerInstanceId` | `model` | `options` |
|---|---|---|---|---|
| Lập kế hoạch: tính năng mới, đổi kiến trúc, việc chạm nhiều file | `general` | `claudeAgent` | `claude-opus-5-6` | Không quy định |
| Thiết kế FE (ưu tiên): giao diện, bố cục, màu, chuyển động, component nhìn thấy được | `design` | `antigravity` | `gemini-4-hydrogen` | `{"thought_level": "medium"}` |
| Thiết kế FE (khi Gemini hết hạn mức hoặc không gọi được) | `design` | `claudeAgent` | `claude-opus-5-6` | Không quy định |
| Viết code: backend, logic frontend, sửa lỗi | `implementation` | `claudeAgent` | `claude-sonnet-5-6` | `{"effort": "medium"}` |
| Viết hoặc sửa test | `test` | `claudeAgent` | `claude-haiku-5-5` | Không quy định |

- **Agent con** (được tạo bởi `delegate_task` hoặc `Agent`): tự làm trọn phần được giao, không giao tiếp cho ai. Các quy tắc điều phối dưới đây chỉ dành cho agent chính.
- Agent chính đang chạy đúng model và mức suy luận của trigger thì tự làm phần đó, không giao.
- Việc có nhiều phần thì giao lần lượt: kế hoạch → thiết kế FE → code → test. Bỏ bước không cần. Không để hai agent cùng sửa một checkout một lúc.
- **Khi thread đang chạy `/goal`** (Claude): giao việc bằng tool `Agent` có sẵn với `run_in_background: false`, không dùng `delegate_task`, để agent chính chờ kết quả ngay trong lượt và `/goal` không kiểm tra khi việc chưa xong. Giữ đúng model và `effort` trong bảng (`opus`, `sonnet`, `haiku`). `Agent` không gọi được Gemini nên thiết kế FE dùng Claude Opus 5.5. Agent chính tự chạy và in kết quả kiểm tra cuối, vì `/goal` chỉ đọc hội thoại của agent chính.
- Agent con không thấy lịch sử chat: `task` phải ghi đủ mục tiêu, file liên quan, ràng buộc, kết quả bước trước và cách kiểm tra. Không đưa secret vào `task`.
- Agent chính xem lại diff và chạy các bước ở mục "Hoàn thành một thay đổi" trước khi báo xong.
- Câu hỏi, đọc code, sửa tài liệu hay config: agent chính tự làm.
- Thiết kế FE dùng hai model: Gemini trước; Gemini báo hết hạn mức hoặc lỗi thì chuyển ngay sang Claude Opus 5.5, làm tiếp từ phần đang dở và báo người dùng một câu. Các việc khác: không gọi được model được phân công thì báo người dùng, không tự thay bằng model khác.
- Bảng này chỉ áp dụng cho coding agent, không liên quan model LLM của sản phẩm (lấy từ env, xem mục Backend).

## Giới hạn sản phẩm (bắt buộc)

- **Không đặt lệnh thật, không quản lý tiền** (BUSINESS.md §10). Chỉ dùng phần Market Data của DNSE LightSpeed, không gọi API đặt lệnh. Nhật ký giao dịch là dữ liệu người dùng tự nhập.
- **AI chỉ để tham khảo**: mọi nội dung AI (tóm tắt, nhận định, chat, nhận xét nhật ký) luôn kèm câu *"Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư."* (component `AiDisclaimer`). Prompt không được để model đưa khuyến nghị mua/bán cá nhân hoá, giá mục tiêu hay "nên mua/bán" (ngoại lệ duy nhất: mục Kết luận của tab Phân tích cho tài khoản admin, phải có dẫn chứng từ dữ liệu, BUSINESS.md §4), và không được bịa số liệu: số liệu đưa cho model lấy từ DB (giá), model chỉ diễn giải.
- **Dữ liệu nhật ký giao dịch là riêng tư**: mọi truy vấn đều lọc theo `user_id`; không tìm thấy hoặc không phải của mình thì trả 404.
- Đọc kỹ điều khoản DNSE LightSpeed về hiển thị lại dữ liệu trước khi mở công khai.

## Ngôn ngữ

- Tài liệu trong `docs/` viết bằng tiếng Việt.
- Giao diện có hai ngôn ngữ **vi** (mặc định) và **en** qua `next-intl`. Không hard-code chữ hiển thị; mọi chữ qua key i18n, thêm cả hai file `vi.json` và `en.json`.
- Nội dung AI trả về theo `locale` người dùng chọn (FE gửi kèm `locale`).
- (Đề xuất, chưa chốt) Comment trong code, tên biến và commit message bằng tiếng Anh.

## Backend (Go)

Chi tiết: BE_ARCHITECTURE.md.

- **Stack đã chốt, không tự đổi**: Go 1.23+, Gin, PostgreSQL + pgvector + TimescaleDB (image `timescale/timescaledb-ha`), Redis, MinIO, `sqlc` + `pgx`, `golang-migrate`, `envconfig`, `log/slog`, `asynq`, OpenRouter.
- **Hexagonal**: phụ thuộc luôn hướng vào trong `adapter → application → domain`.
  - **Chia theo feature trước, hexagonal bên trong**: mỗi feature là `internal/<feature>/` (hiện có `auth`, `market`, `watchlist`, `insight`, `news`, `journal`, `paper`, `alert`, `screener`), gồm `domain/`, `port/in`, `port/out`, `application/`, `adapter/in/...`, `adapter/out/...`. Feature không import nội bộ của feature khác.
  - **Đặt tên file theo nhóm tính năng con** (BE_ARCHITECTURE §4): tiền tố nhóm (`stock_sync.go`, `index_query.go`...), test cạnh code cùng tiền tố (`stock_sync_test.go`), đồ giả và hàm phụ trợ test trong `helpers_test.go`. Không dồn nhiều nhóm vào một file test.
  - `<feature>/domain/`: entity và rule, không import thư viện ngoài hay adapter.
  - `<feature>/application/`: use case, chỉ biết port (`<feature>/port/in`, `<feature>/port/out`).
  - `<feature>/adapter/in/http/`: **chỉ nơi này (cùng `internal/platform/httpx/`) import Gin**. Handler đọc request, gọi use case, trả DTO; `Routes()` đăng ký route của feature.
  - `<feature>/adapter/out/`: postgres, redis, dnse, storage/minio, notifier... nằm trong feature dùng chúng.
  - `internal/platform/`: phần dùng chung không thuộc feature nào (`config`, `httpx`, `objectstore` client MinIO dùng chung journal và insight, `openrouter` client chat, `postgres` migration, `redis` rate limiter).
  - `internal/bootstrap/`: ghép adapter vào use case.
- **SQL**: viết trong `db/queries/*.sql`, sinh code bằng `sqlc`. Không viết SQL trong use case hay handler.
- **Migration**: chỉ thêm file mới trong `db/migrations/`, không sửa migration đã chạy.
- **Model LLM chỉ lấy từ env** (`LLM_MODEL_CHAT`, `EMBEDDING_MODEL`, `EMBEDDING_DIMENSIONS`), không hard-code. Đổi số chiều embedding cần migration đổi cột `vector(N)` và job re-embed.
- **Cache Redis** theo cache-aside, key theo bảng ở BE_ARCHITECTURE §8.
- **Realtime**: DNSE streaming → worker → Redis Pub/Sub → SSE/WebSocket. Worker tự reconnect có backoff, heartbeat, cảnh báo khi mất tick trong giờ giao dịch.

## Tích hợp DNSE LightSpeed API (bắt buộc đọc trước khi code)

Áp dụng cho mọi code gọi DNSE: `internal/market/adapter/out/dnse/`, worker giữ kết nối streaming, job lấy giá lịch sử và config liên quan. Các quy tắc này lấy từ điều khoản sử dụng dịch vụ LightSpeed API của DNSE (điểm e: yêu cầu kỹ thuật, bảo mật, giới hạn gọi API). Khi điều khoản hoặc tài liệu kỹ thuật của DNSE đổi, cập nhật mục này.

**Theo đúng tài liệu kỹ thuật của DNSE**
- Endpoint, định dạng message, cách xác thực, cách subscribe, mã lỗi đều làm theo tài liệu kỹ thuật chính thức của DNSE (developers.dnse.com.vn), không đoán. Gặp chỗ tài liệu không nói rõ thì dừng lại hỏi, không tự chế giao thức.
- Chỉ dùng phần Market Data. Không viết code gọi API đặt lệnh hay quản lý tài khoản (BUSINESS.md §10), kể cả để thử nghiệm.
- Ghi phiên bản tài liệu DNSE đang dùng trong comment đầu package `dnse`.

**Bảo mật kết nối**
- Chỉ dùng **HTTPS** cho REST và kết nối mã hoá (TLS, ví dụ `wss://` hoặc giao thức streaming có TLS) cho realtime. Không có cờ hay nhánh code nào cho phép `http://` hoặc tắt kiểm tra chứng chỉ (`InsecureSkipVerify`), kể cả ở môi trường dev.
- Thông tin xác thực DNSE (tài khoản, mật khẩu, API key/secret, token) chỉ đọc từ env/secret, không hard-code, không commit, không trả về FE, **không log** (kể cả ở mức debug, kể cả khi log lỗi hay request/response). Token lưu trong bộ nhớ hoặc Redis có TTL, tự làm mới khi hết hạn.
- Chỉ backend (worker) kết nối tới DNSE. Trình duyệt người dùng không bao giờ gọi DNSE trực tiếp.

**Hạ tầng mạng theo yêu cầu của DNSE**
- DNSE có quyền yêu cầu dùng IP riêng, VPN hoặc đường truyền riêng (leased line), tường lửa chuyên biệt. Vì vậy adapter phải **cấu hình được qua env**, không giả định chạy trên internet công cộng: base URL / host streaming, proxy hoặc route ra ngoài, chứng chỉ CA riêng hoặc client cert nếu DNSE cấp, timeout.
- Kết nối ra DNSE đi từ một điểm cố định (IP tĩnh của server/worker), để có thể đăng ký whitelist IP với DNSE. Không gọi DNSE từ nhiều instance rải rác khi chưa thống nhất với DNSE.

**Giới hạn và tần suất gọi API**
- Tuân thủ giới hạn và tần suất gọi API mà DNSE công bố theo từng thời kỳ. Giá trị giới hạn đặt trong config (env), không hard-code, mặc định để **thấp hơn** giới hạn của DNSE.
- Mọi lời gọi REST đi qua một rate limiter dùng chung (một chỗ duy nhất trong adapter, dùng chung giữa các instance qua Redis nếu chạy nhiều worker). Không gọi DNSE theo từng request của người dùng: FE đọc từ cache Redis / DB / Pub/Sub, không kích hoạt lời gọi tới DNSE.
- Gặp lỗi giới hạn (VD HTTP 429) hoặc lỗi tạm thời: retry có **exponential backoff + jitter**, có số lần tối đa, tôn trọng header `Retry-After` nếu có. Không retry dồn dập.
- Streaming: chỉ giữ số kết nối và số mã subscribe trong giới hạn cho phép; reconnect có backoff, heartbeat, không mở kết nối mới khi kết nối cũ chưa đóng hẳn.
- Backfill dữ liệu lịch sử chạy chậm, chia nhỏ, có thể dừng và chạy tiếp; không chạy backfill trong giờ giao dịch nếu làm vượt giới hạn.
- **Không vượt giới hạn mặc định** khi chưa thông báo và được DNSE chấp thuận. Code không được tự tăng giới hạn hay lách giới hạn (VD dùng nhiều tài khoản, nhiều IP để chia tải).

**Theo dõi**
- Log mỗi lần kết nối, ngắt, reconnect, lỗi giới hạn và lỗi xác thực (chỉ loại lỗi, status, độ trễ, số lần retry; không log dữ liệu nhạy cảm).
- Có metric cho số lời gọi / phút và số lần bị giới hạn, để thấy trước khi chạm ngưỡng.

## Frontend (Next.js)

Chi tiết: FE_ARCHITECTURE.md (kiến trúc) và DESIGN.md (giao diện).

- **Theo feature**: mỗi nghiệp vụ một thư mục trong `src/features/<feature>/`. `app/` chỉ lo routing và layout, page mỏng.
- Feature **không import nội bộ** của feature khác, chỉ qua `index.ts`. Code dùng chung đặt trong `src/shared/`.
- Server state bằng TanStack Query, client state nhỏ bằng Zustand. Validate response API bằng Zod tại tầng `api/` của feature.
- Mọi request đi qua `shared/lib/http-client.ts` (gắn JWT, tự refresh một lần khi 401). Realtime qua `sse-client.ts` / `ws-client.ts`; đóng kết nối khi rời trang.
- **Auth JWT**: access token giữ trong bộ nhớ, refresh token trong cookie `httpOnly`; không lưu token vào `localStorage`.
- Dữ liệu realtime ghi thẳng vào cache theo từng mã (`setQueryData`), không render lại cả bảng.
- Tên file/thư mục `kebab-case`, component `PascalCase`. Biến môi trường public bắt đầu bằng `NEXT_PUBLIC_`; không bao giờ đặt `OPENROUTER_API_KEY` hay thông tin DNSE ở frontend.

### Giao diện (tóm tắt DESIGN.md)

- **Nền sáng mặc định**, có bản tối qua `next-themes`; riêng landing luôn sáng (class `landing`, DESIGN.md A4). Ô chọn dùng `Select` chung, không dùng `<select>` trần. Dùng token (`bg-surface`, `text-text-muted`, `border-hairline`...), không hard-code màu bề mặt.
- **Màu giá** (`price-up/down/ref/ceil/floor`) chỉ dùng cho dữ liệu giá và lãi/lỗ, luôn kèm dấu hoặc mũi tên. Lỗi hệ thống dùng `danger`, không dùng màu giảm giá.
- **Màu ý đồ** cho mọi thứ không phải giá (DESIGN.md A3): `tone-good` (tốt, xong), `warning` (một phần, cẩn thận), `tone-bad` (chưa tốt), `tone-ai` (do AI viết). Lấy từ `TONE_TEXT`, khung thông báo dùng `Notice`; luôn kèm ký hiệu hoặc chữ. Nhận định AI không bao giờ dùng màu giá.
- Mọi số dùng `tabular-nums`, định dạng theo locale bằng `Intl`.
- Nội dung người dùng và AI render dạng text; cần Markdown thì phải qua sanitizer.
- Chuyển động mức nhẹ, mọi animation tôn trọng `prefersReducedMotion()`. Lenis chỉ ở landing. Price flash làm bằng CSS, không dùng GSAP cho từng tick.
- Biểu đồ vẽ bằng SVG tự viết (`shared/components/charts/`), không dùng TradingView hay thư viện biểu đồ ngoài khi chưa được duyệt.
- Font tự host, không dùng CDN font. Không dùng nhãn dạng viên thuốc cho section hay card.

## Bảo mật và log

- Secret (OpenRouter key, thông tin đăng nhập DNSE, JWT secret, MinIO key) chỉ đọc từ env. Không commit `.env`.
- Không log: mật khẩu, token (JWT, DNSE), API key, prompt/câu trả lời AI đầy đủ, nội dung nhật ký giao dịch của người dùng. Log request ID, loại lỗi, status, độ trễ, số token và chi phí.
- Route `admin/` chỉ cho role admin, kiểm tra ở cả FE (`src/proxy.ts`, Next.js 16 đổi tên `middleware.ts` thành `proxy.ts`) và BE.

## Lệnh

```bash
# Cả stack (root): postgres (timescaledb-ha, có pgvector), redis, minio, backend :8080, worker (DNSE), frontend :3000
cp backend/.env.example backend/.env     # đổi JWT_SECRET, SEED_ADMIN_PASSWORD
cp frontend/.env.example frontend/.env   # tuỳ chọn
docker compose up -d --build
docker compose up -d postgres redis minio   # chỉ hạ tầng, chạy app ngoài Docker

# Backend (thư mục backend/)
go test ./...                   # unit test
go vet ./...
make run                        # đọc backend/.env
make sqlc                       # sinh lại code từ db/queries/*.sql (cần cài sqlc)
# Migration tự chạy khi API khởi động (MIGRATE_ON_START=true); file trong db/migrations/

# Frontend (thư mục frontend/)
npm ci
npm run dev                     # gọi BE qua rewrite /api/* -> BACKEND_INTERNAL_URL (mặc định http://localhost:8080)
npm run typecheck && npm run lint && npm test && npm run build
```

Ghi chú:
- Tài khoản admin đầu tiên tạo lúc BE khởi động từ `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` (nếu email chưa có).
- Tài khoản: `/register` (tắt bằng `REGISTRATION_ENABLED=false`), `/forgot-password` (cần `SMTP_HOST`), `/account`. Đổi/đặt lại mật khẩu thu hồi mọi phiên khác qua `users.password_changed_at`.
- Không có `.env` ở root: backend và frontend mỗi bên một file `.env` riêng (mẫu ở `.env.example` của từng bên), compose nạp qua `env_file`. Trong Docker, compose ghi đè `DATABASE_URL`, `REDIS_ADDR`, `HTTP_ADDR` để trỏ tới container. Postgres/Redis/MinIO dùng mật khẩu dev cố định trong `docker-compose.yml`, giữ khớp với `backend/.env`.
- Dữ liệu thị trường: service `worker` (`cmd/worker`, cùng image backend) là nơi duy nhất gọi DNSE, ghi Redis (`mkt:index:{name}`, `mkt:ohlc:{type}:{symbol}:{res}`); API `GET /api/v1/market/...` chỉ đọc Redis. Realtime: worker nối WebSocket DNSE (`MARKET_STREAM_ENABLED`), publish Redis `mkt:events`, API đẩy SSE `GET /api/v1/market/stream`; FE nghe qua `shared/lib/sse-client.ts`. Theo dõi từng mã: đặt `MARKET_SYMBOLS` (tối đa 50, có realtime), hoặc thêm mã vào danh sách theo dõi `/watchlist` (cũng có realtime, chung ngân sách `MARKET_STREAM_MAX_SYMBOLS` = 50 mã; phần vượt chỉ poll REST), xem ở `/stocks` và `/stocks/{mã}`; tìm trong toàn bộ danh mục cổ phiếu/ETF (`/market/catalog`), mở mã chưa theo dõi thì worker tự thêm (tối đa `MARKET_DYNAMIC_MAX`, chỉ REST). Ngày làm việc và phiên giao dịch lấy từ DNSE (`calendar`, `GET /api/v1/market/status`). Thiếu `DNSE_API_KEY`/`DNSE_API_SECRET` thì worker đứng yên. Schema DNSE lấy từ `spec/dnse-openapi-2026-09-15.yaml` trong github.com/dnse-tech/openapi-sdk. Kiểm tra nhanh thông tin đăng nhập: `go run ./cmd/dnse-probe VNINDEX 1D`.
- Phân tích theo phong cách: tab `/analysis` (feature `insight`) dùng chỉ báo kỹ thuật tính từ nến ngày trong Redis (không có BCTC: tính năng báo cáo tài chính đã gỡ ngày 15/12/2026); AI chỉ đánh giá mức đáp ứng tiêu chí của phong cách (dài hạn, chu kỳ, lướt sóng, ký quỹ), có lớp chặn cụm khuyến nghị (`insight/domain/guard.go`). Không nới các ràng buộc này khi chưa sửa BUSINESS.md §4. Mỗi nhận định được lưu tự động cho người dùng (tối đa 50 bản, bảng `ai_insights`) kèm ảnh biểu đồ lúc phân tích ở MinIO (`INSIGHT_BUCKET`), riêng tư theo `user_id`; xem lại ở mục Nhận định đã lưu của `/analysis`. Test riêng tư: `TEST_DATABASE_URL` với `go test ./internal/insight/...`.
- Tin tức theo mã: feature `news`, mục Tin tức trên menu (`/news?symbol=`) và panel ở `/stocks/{mã}` (cần đăng nhập). BE tìm bài bằng TinyFish Search và đọc bài bằng TinyFish Fetch (`TINYFISH_API_KEY`, chỉ HTTPS, ngân sách gọi mỗi phút chung qua Redis, mặc định thấp hơn gói Hobby), cache `NEWS_CACHE_TTL`; tóm tắt AI (`LLM_MODEL_CHAT`) chỉ chạy khi bấm, dùng chung lớp chặn khuyến nghị của `insight`. API chỉ trả tiêu đề, snippet, nguồn, link; nội dung bài chỉ lưu nội bộ (`news_articles.content`). Thiếu key thì panel báo chưa cấu hình.
- Nhật ký giao dịch: feature `journal`, trang `/journal` (FE `features/trading-journal/`), bảng `journal_trades`, `journal_images`. Tiền lưu bằng đồng (số nguyên; giá thị trường tính bằng nghìn đồng nên nhân 1000 ở `bootstrap/app_journal.go`), giá vốn bình quân gia quyền, chưa tính cổ tức/chia tách; nhập/xuất CSV ở `domain/csv.go` (sai một dòng thì không nhập gì), chưa có `.xlsx`. Ảnh biểu đồ ở MinIO (`JOURNAL_BUCKET`, client chung ở `internal/platform/objectstore`), chỉ đọc qua route có đăng nhập. AI xem lại (`LLM_MODEL_CHAT`, chỉ khi bấm, không lưu) nhận tỷ lệ %, ngày, tag, cảm xúc và ghi chú, không nhận số tiền/khối lượng/giá/ảnh. Test riêng tư với Postgres thật: đặt `TEST_DATABASE_URL` khi chạy `go test ./internal/journal/...`.
- Chơi ảo (tiền ảo, không có lệnh thật): feature `paper`, trang `/paper` (FE `features/paper-trading/`), bảng `paper_accounts`, `paper_fills`. Vốn `PAPER_INITIAL_CASH`, lô 100, khớp theo giá khớp gần nhất (đọc Redis, giá cũ hơn `PAPER_MAX_PRICE_AGE` thì từ chối) chỉ khi pha `continuous`, T+2 tính theo lịch ngày làm việc DNSE (thiếu lịch thì từ chối, không đoán). Không bao giờ gọi API đặt lệnh của DNSE.
- Cảnh báo: feature `alert`, trang `/alerts` (FE `features/alerts/`), bảng `alerts`, `notifications`; vòng kiểm tra chạy trong API, chỉ đọc cache (không gọi DNSE), mã có cảnh báo được worker theo dõi qua `mkt:alerted`. Email qua `platform/mail` (`SMTP_*`), thiếu `SMTP_HOST` thì chỉ báo trên web.
- Bảng giá toàn thị trường và bộ lọc: worker quét nến ngày của mọi mã sau giờ đóng cửa (`MARKET_EOD_PER_HOUR`) vào `mkt:eod`; `GET /market/board` ghép với giá đang theo dõi, dùng cho tab Toàn thị trường ở `/stocks` và trang `/screener`. Bộ lọc đã lưu: feature `screener`.
- Hồ sơ doanh nghiệp (ngành, số cổ phiếu lưu hành, ban lãnh đạo, cổ đông lớn): admin nhập file CSV theo mẫu ở `/admin/company` (bảng `company_profiles`, BE `market/.../company_*`), vốn hóa tính bằng số cổ phiếu × giá × 1000; hiện ở trang mã, lọc theo ngành và vốn hóa ở bảng giá và `/screener`. Không dùng vnstock (PyPI cách ly, giấy phép). Không commit dữ liệu doanh nghiệp thật.
- Image `minio/minio` không còn trên Docker Hub; compose dùng `pgsty/minio` (bản build cộng đồng).
- FE gọi BE cùng origin qua rewrite của Next.js, nên cookie refresh token là first-party. `BACKEND_INTERNAL_URL` được đọc lúc build (build arg trong Docker).

## Hoàn thành một thay đổi

1. Test backend (`go test ./...`) và frontend (`typecheck`, `test`, `build`) đều qua.
2. API đổi thì cập nhật `api/openapi.yaml`.
3. Nghiệp vụ, kiến trúc hoặc giao diện đổi thì cập nhật file tương ứng trong `docs/` trong cùng thay đổi.
4. Tính năng AI mới: kiểm tra có `AiDisclaimer`, không đưa khuyến nghị mua/bán, không bịa số liệu.
