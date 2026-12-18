# Phân tích chứng khoán

Web theo dõi và phân tích chứng khoán Việt Nam (HOSE, HNX, UPCoM) cho nhà đầu tư cá nhân: giá realtime, biểu đồ nến có chỉ báo, nhận định AI dựa trên số liệu, nhật ký giao dịch và tập đầu tư bằng tiền ảo.

> Ứng dụng **không đặt lệnh thật và không giữ tiền**. Nội dung AI: *"Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư."*

![Trang chủ (dữ liệu ảo)](docs/images/landing.png)

*Ảnh minh họa, dùng dữ liệu ảo.*

## Màn hình

> **Tất cả ảnh trong README dùng dữ liệu ảo.** Mã cổ phiếu, tên công ty, giá, chỉ số, khối lượng, sổ lệnh và tài khoản đều được tạo ngẫu nhiên để minh họa giao diện, không phải dữ liệu của DNSE, của sở giao dịch hay của doanh nghiệp nào.

### Tổng quan

VN-Index, độ rộng thị trường, khối lượng và lối tắt tới các mã đang theo dõi. Có giao diện sáng và tối.

| Sáng | Tối |
|---|---|
| ![Tổng quan, giao diện sáng (dữ liệu ảo)](docs/images/dashboard-light.png) | ![Tổng quan, giao diện tối (dữ liệu ảo)](docs/images/dashboard-dark.png) |

### Chi tiết cổ phiếu

Giá, sổ lệnh, giao dịch nước ngoài và biểu đồ nến ngày/tuần với MA, Bollinger, RSI, MACD, đường hỗ trợ và kháng cự.

![Chi tiết mã mẫu XYA (dữ liệu ảo)](docs/images/stock-detail.png)

### Phân tích theo phong cách

Chỉ báo kỹ thuật tính từ giá ngày. AI đánh giá mức đáp ứng tiêu chí của phong cách dài hạn, theo chu kỳ hoặc lướt sóng, có thể tính thêm yếu tố ký quỹ.

![Phân tích mã mẫu XYA (dữ liệu ảo)](docs/images/analysis.png)

### Danh sách theo dõi

Nhiều danh sách cho mỗi người dùng, giá cập nhật realtime trong hạn mức số mã.

![Danh sách theo dõi (dữ liệu ảo)](docs/images/watchlist.png)

### Nhật ký giao dịch

Ghi lại lệnh đã đặt ở nơi khác, xem lãi/lỗ, tỷ lệ thắng và thống kê theo chiến lược. Chỉ chủ tài khoản xem được.

![Nhật ký giao dịch (dữ liệu ảo)](docs/images/journal.png)

### Chơi ảo

Tập đầu tư với vốn ảo 100 triệu đồng theo giá thị trường, có phí, thuế và T+2.

![Chơi ảo (dữ liệu ảo)](docs/images/paper.png)

Ngoài ra có mục **Tin tức** theo mã, kèm tóm tắt AI khi bấm. Giao diện có tiếng Việt và tiếng Anh. **Cảnh báo** và **Bộ lọc cổ phiếu** hiện trên menu nhưng chưa làm.

## Kiến trúc

```mermaid
flowchart LR
  B[Trình duyệt] --> F[Next.js]
  F -->|"/api"| A[API Go]
  A --> P[(PostgreSQL)]
  A --> R[(Redis)]
  A --> M[(MinIO)]
  A --> O[OpenRouter]
  A --> T[TinyFish]
  W[Worker Go] --> R
  W <-->|"REST, WebSocket"| D[DNSE LightSpeed]
```

| Phần | Công nghệ |
|---|---|
| Frontend | Next.js 16, React 19, Tailwind CSS 4, TanStack Query, Zustand, next-intl, biểu đồ SVG tự viết |
| Backend | Go, Gin, kiến trúc hexagonal chia theo feature, sqlc + pgx |
| Lưu trữ | PostgreSQL (TimescaleDB, pgvector), Redis, MinIO |
| Dịch vụ ngoài | DNSE LightSpeed (giá), OpenRouter (AI), TinyFish (tin tức) |

Chỉ worker gọi DNSE. Worker ghi giá vào Redis, API đọc từ Redis và đẩy realtime tới trình duyệt qua SSE.

## Chạy bằng Docker

Cần Docker có Compose.

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

Mở `backend/.env`, đổi `JWT_SECRET` và `SEED_ADMIN_PASSWORD`, rồi điền các khóa ở bảng dưới nếu có.

```bash
docker compose up -d --build
```

Mở <http://localhost:3000> và đăng nhập bằng `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD`. Tài khoản này được tạo khi API khởi động lần đầu; migration cũng tự chạy lúc đó.

| Dịch vụ | Địa chỉ |
|---|---|
| Frontend | `localhost:3000` |
| API | `127.0.0.1:8080` |
| PostgreSQL | `127.0.0.1:5432` |
| Redis | `127.0.0.1:6379` |
| MinIO (API / giao diện quản lý) | `127.0.0.1:9000` / `127.0.0.1:9001` |

## Biến môi trường chính

Danh sách đầy đủ có chú thích nằm ở [backend/.env.example](backend/.env.example) và [frontend/.env.example](frontend/.env.example). Không commit file `.env`.

| Biến | Dùng để | Nếu để trống |
|---|---|---|
| `JWT_SECRET` | Ký token đăng nhập, ít nhất 32 ký tự (`openssl rand -base64 48`) | Bắt buộc |
| `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD` | Tài khoản admin đầu tiên | Không tạo tài khoản |
| `DNSE_API_KEY`, `DNSE_API_SECRET` | Dữ liệu thị trường | Worker đứng yên, không có giá |
| `DNSE_ENV` | `sandbox` hoặc `production`, mỗi môi trường dùng khóa riêng | `sandbox` |
| `MARKET_SYMBOLS` | Các mã luôn theo dõi (tối đa 50) | Chỉ có mã người dùng thêm hoặc mở |
| `OPENROUTER_API_KEY`, `LLM_MODEL_CHAT` | Nhận định và tóm tắt AI | Phần AI báo chưa cấu hình |
| `TINYFISH_API_KEY` | Tìm và đọc tin tức | Mục Tin tức báo chưa cấu hình |
| `BACKEND_INTERNAL_URL` (frontend) | Địa chỉ API, đọc lúc build | `http://localhost:8080` |

## Phát triển

Chạy hạ tầng bằng Docker, ứng dụng chạy ngoài. Cần Go (phiên bản trong [backend/go.mod](backend/go.mod)) và Node.js 22.

```bash
docker compose up -d postgres redis minio

# API, trong backend/
make run

# Worker lấy giá, trong backend/, cửa sổ khác
set -a && . ./.env && set +a && go run ./cmd/worker

# Giao diện, trong frontend/
npm ci
npm run dev
```

Kiểm tra trước khi gửi thay đổi:

```bash
# backend/
go test ./... && go vet ./...

# frontend/
npm run typecheck && npm run lint && npm test && npm run build
```

## Cấu trúc thư mục

```text
backend/
  cmd/           api, worker, dnse-probe
  internal/      auth, market, watchlist, insight, news, journal, paper
  db/            migration và câu truy vấn cho sqlc
  api/           openapi.yaml
frontend/
  src/app/       routing và layout
  src/features/  mỗi nghiệp vụ một thư mục
  src/shared/    component và thư viện dùng chung
docs/            tài liệu và ảnh
```

## Tài liệu

- [BUSINESS.md](docs/BUSINESS.md): nghiệp vụ và phạm vi
- [BE_ARCHITECTURE.md](docs/BE_ARCHITECTURE.md): kiến trúc backend
- [FE_ARCHITECTURE.md](docs/FE_ARCHITECTURE.md): kiến trúc frontend
- [DESIGN.md](docs/DESIGN.md): giao diện
- [AI_QUALITY.md](docs/AI_QUALITY.md): chất lượng nội dung AI
- [openapi.yaml](backend/api/openapi.yaml): API
- [AGENTS.md](AGENTS.md): hướng dẫn cho coding agent

## Lưu ý về dữ liệu

Repo không kèm dữ liệu thị trường. Khi tự chạy, bạn dùng khóa API DNSE LightSpeed của mình và phải tuân thủ điều khoản của DNSE, gồm cả quy định về hiển thị lại dữ liệu nếu mở ứng dụng cho người khác dùng.
