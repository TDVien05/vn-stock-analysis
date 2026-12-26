# Kiến trúc Frontend

> Bản nháp, thoải mái chỉnh sửa. Phần giao diện (màu sắc, component UI, typography, biểu đồ) sẽ nằm trong `DESIGN.md`.

## 1. Công nghệ

| Hạng mục | Lựa chọn | Ghi chú |
|---|---|---|
| Framework | **Next.js** (App Router) + **TypeScript** | SSR/SSG cho trang chi tiết mã, tốt cho SEO |
| Server state | TanStack Query | Cache, refetch, phân trang dữ liệu API |
| Client state | Zustand | State nhỏ: watchlist đang chọn, bộ lọc bảng điện |
| Realtime | **SSE** và **WebSocket** | Dev chọn theo feature, xem mục 5 |
| Auth | **JWT** do Backend cấp | Access token + refresh token, xem mục 6 |
| Đa ngôn ngữ | **next-intl** | Tiếng Việt (mặc định) và tiếng Anh |
| Theme | **Nền sáng** mặc định, có bản tối | Chi tiết màu sắc trong `DESIGN.md` |
| Form & validate | React Hook Form + Zod | Dùng chung schema Zod để validate response API |
| Test | Vitest + Testing Library, Playwright (E2E) | |
| Lint/format | ESLint + Prettier | |

## 2. Nguyên tắc tổ chức: theo feature

- Mỗi nghiệp vụ là một **feature** độc lập trong `src/features/`, chứa đủ component, hook, API, type của riêng nó.
- Thư mục `app/` chỉ lo **routing và layout**, page mỏng, gọi component từ feature.
- Feature **không import nội bộ** của feature khác. Chỉ import qua `index.ts` (public API) của feature đó.
- Code dùng chung nhiều nơi đặt trong `src/shared/`.

## 3. Cấu trúc thư mục

```
src/
├── app/
│   └── [locale]/                 # vi | en
│       ├── (auth)/
│       │   ├── login/page.tsx
│       │   └── register/page.tsx
│       ├── (main)/
│       │   ├── layout.tsx
│       │   ├── page.tsx          # Trang chủ = bảng điện
│       │   ├── stocks/[symbol]/
│       │   │   ├── page.tsx      # Tổng quan mã
│       │   │   ├── ai/page.tsx
│       │   │   └── news/page.tsx
│       │   ├── watchlist/page.tsx
│       │   ├── screener/page.tsx
│       │   ├── alerts/page.tsx
│       │   └── journal/page.tsx  # Nhật ký giao dịch
│       └── layout.tsx            # Provider: i18n, theme, query client
│
├── features/
│   ├── auth/                     # Login, register, refresh token
│   ├── price-board/
│   │   ├── components/
│   │   ├── hooks/                # usePriceBoard, useRealtimeQuotes
│   │   ├── api/                  # REST + kết nối realtime
│   │   ├── store/                # Zustand: bộ lọc, sắp xếp
│   │   ├── i18n/                 # vi.json, en.json của feature (tùy chọn)
│   │   ├── types.ts
│   │   ├── utils.ts
│   │   └── index.ts              # Public API của feature
│   ├── stock-detail/
│   ├── insight/                 # Đã dựng: tab /analysis (biểu đồ giá PriceChartPanel lấy từ stocks qua index.ts, chỉ báo kỹ thuật, nhận định AI tách theo mục), AnalysisLink ở trang mã. Cảnh báo `DataNotice` đầu panel dữ liệu khi nến cuối chưa chốt, cũ hoặc không rõ (có ngày nến cuối); snapshot tự tải lại mỗi 5 giây khi `stale`/`no_data` rồi 60 giây (bảng chỉ báo chạy theo giá; nhận định giữ nguyên bộ số đã dùng, kèm "Phân tích lúc", và báo khi số liệu đổi đáng kể theo `lib/moved.ts`, bản sao của `Moved` ở backend; không tự gọi lại AI), bảng "Tiêu chí của phong cách" (`criteria-list.tsx`, dữ liệu từ `snapshot.criteria`, không cần AI), và làm mới biểu đồ giá khi có nến mới. Đổi phong cách/ký quỹ vẫn giữ bản đang xem (có ghi lựa chọn của nó); nhận định đã lưu (`saved-panel.tsx`, chỉ khi đăng nhập): mỗi lần bấm Phân tích, `shared/utils/capture-svg.ts` (`captureChartPng`) nhân bản các SVG biểu đồ trong khung bọc có `ref` (giá, RSI, MACD), nhúng style đã tính (fill, stroke, font...) để biến CSS có giá trị, vẽ lên canvas nền bề mặt rộng khoảng 1200 px rồi `PUT /insight/saved/{id}/chart` sau khi có nhận định; không chụp hoặc tải lên được thì chỉ hiện ghi chú nhỏ, nhận định không bị ảnh hưởng; danh sách và chi tiết dùng `apiBlob` + object URL như nhật ký; phân tích lại mà nhận đúng bản cũ thì báo không phân tích lại
│   ├── watchlist/
│   ├── alerts/                  # Đã dựng: /alerts (đặt cảnh báo, hộp thông báo), NotificationBell ở khung app (hỏi lại mỗi 30 giây), AlertLink ở trang mã
│   ├── glossary/                # Đã dựng: /glossary, mọi thuật ngữ theo nhóm (groups.ts), nội dung ở namespace glossary; Term liên kết tới đây
│   ├── screener/                # Đã dựng: /screener (tiêu chí, bộ lọc đã lưu); bảng kết quả là BoardResults của stocks
│   ├── news/                    # Đã dựng: trang /news (mục Tin tức trên menu, nhập mã để xem tin) và NewsPanel ở trang mã; tóm tắt AI khi bấm, cần đăng nhập
│   ├── paper-trading/            # Đã dựng: /paper, chơi ảo bằng tiền ảo (tài khoản, đặt lệnh, danh mục, lịch sử)
│   └── trading-journal/          # Đã dựng: /journal, lệnh, nắm giữ, thống kê, ảnh biểu đồ (tải qua apiBlob), nhập/xuất CSV, AI xem lại
│
├── shared/
│   ├── components/               # Component dùng chung (chi tiết trong DESIGN.md)
│   ├── hooks/                    # useDebounce, useMediaQuery...
│   ├── lib/
│   │   ├── http-client.ts        # fetch wrapper, gắn JWT, tự refresh khi 401
│   │   ├── sse-client.ts         # EventSource wrapper, auto reconnect
│   │   ├── ws-client.ts          # WebSocket client dùng chung, auto reconnect, heartbeat
│   │   └── query-client.ts       # Cấu hình TanStack Query
│   ├── utils/                    # format tiền, %, ngày theo locale
│   ├── constants/
│   └── types/
│
├── i18n/
│   ├── routing.ts                # Danh sách locale, locale mặc định
│   ├── request.ts                # Load messages theo locale
│   └── messages/
│       ├── vi.json
│       └── en.json
│
├── config/                       # env, đường dẫn API
└── proxy.ts                      # (Next.js 16, trước gọi là middleware.ts) nhận diện locale + bảo vệ route cần đăng nhập
```

## 4. Luồng dữ liệu

```
Page (app/) ──> Component (features/x/components)
                    │
                    ▼
               Hook (features/x/hooks) ── TanStack Query ──> api/ ──> Backend REST
                    │
                    └── SSE / WebSocket client ──> Backend realtime
```

- **Server Component** cho dữ liệu ít thay đổi: thông tin doanh nghiệp (dùng `fetch` + `revalidate`).
- **Client Component** cho dữ liệu realtime và tương tác: bảng điện, chat AI.
- Dữ liệu realtime nhận về được ghi thẳng vào cache TanStack Query (`setQueryData`) theo từng mã, tránh render lại cả trang.

## 5. Realtime: SSE hay WebSocket

Dev chọn theo nhu cầu của từng feature. Gợi ý:

| Dùng **SSE** khi | Dùng **WebSocket** khi |
|---|---|
| Dữ liệu chỉ đi một chiều server → client | Cần giao tiếp hai chiều |
| Muốn đơn giản, tự reconnect, đi qua HTTP thường | Client cần subscribe/unsubscribe động nhiều kênh |
| VD: stream câu trả lời AI, thông báo cảnh báo, tin tức mới | VD: bảng điện (đổi sàn/nhóm mã liên tục), chi tiết mã đang xem |

Quy ước:
- Mỗi feature tự khai báo kênh realtime trong `features/x/api/`, dùng `sse-client` hoặc `ws-client` từ `shared/lib`.
- Đóng kết nối khi rời trang (cleanup trong hook).
- `EventSource` không gửi được header `Authorization`, nên SSE cần xác thực qua cookie hoặc token ngắn hạn trên query string (thống nhất với BE).

## 6. Auth bằng JWT

> Đã dựng (12/2026): BE `POST /api/v1/auth/login|refresh|logout`, `GET /api/v1/auth/me`; refresh token xoay vòng, lưu hash trong Redis `sess:{hash}` (token cũ còn dùng được 30 giây để tải lại trang hay mở hai tab không bị đăng xuất; đánh đổi: token bị lộ cũng dùng lại được trong 30 giây đó); cookie `refresh_token` httpOnly, `SameSite=Lax`, `Path=/`. FE gọi BE cùng origin qua rewrite `/api/*` của Next.js. Chi tiết API ở `backend/api/openapi.yaml`.

- Đăng nhập → BE trả **access token** (ngắn hạn, VD 15 phút) và **refresh token** (dài hạn).
- Gợi ý lưu trữ: refresh token trong cookie `httpOnly`, `Secure`, `SameSite`; access token giữ trong bộ nhớ (không lưu `localStorage`).
- `http-client` tự gắn `Authorization: Bearer <token>`; khi gặp `401` thì gọi refresh một lần rồi thử lại request.
- Trang `(auth)`: `/login`, `/register`, `/forgot-password`, `/reset-password` (token nằm sau dấu `#` nên không vào log máy chủ); `/account` sửa họ tên và đổi mật khẩu. `GET /auth/options` cho biết có mở đăng ký (`REGISTRATION_ENABLED`), có gửi được email không và có bật đăng nhập Google không (nút "Tiếp tục với Google" ở login/register, điều hướng tới `/api/v1/auth/google/start`; lỗi hiện qua `/login?error=`; tài khoản `hasPassword=false` ở `/account` chỉ thấy hướng dẫn đặt mật khẩu qua "Quên mật khẩu"). Cột `users.password_changed_at` (migration `000010`) làm mọi phiên mở trước lúc đổi mật khẩu hết hiệu lực khi làm mới (access token cũ còn sống tới hết hạn ngắn của nó).
- `src/proxy.ts` (Next.js 16 đổi tên `middleware.ts` thành `proxy.ts`) chặn các route cần đăng nhập (watchlist, alerts, journal...) và chuyển về trang login; route `admin/` chỉ cho role admin. `proxy.ts` không đọc được role (access token ở bộ nhớ, cookie refresh là httpOnly) nên chỉ chặn khách; trang admin tự kiểm `useSession().user.role === 'admin'` và hiện "không có quyền", BE luôn kiểm lại. Trang admin đầu tiên: `/admin/company` (nhập hồ sơ doanh nghiệp, `features/stocks/components/company-import.tsx`), link ở sidebar, nhóm "Quản trị", chỉ hiện cho admin. Trang mã có `CompanyPanel` (ngành, số cổ phiếu, vốn hóa theo giá khớp hiện tại, ban lãnh đạo, cổ đông lớn); ô Ngành ở `FacetPicker` dùng cho tab Toàn thị trường và `/screener`, vốn hóa từ/đến (tỷ đồng) chỉ ở `/screener`.

## 7. Đa ngôn ngữ (vi / en)

- Dùng `next-intl`, URL có tiền tố locale: `/vi/...`, `/en/...`. Mặc định `vi`.
- Text tĩnh đặt trong `i18n/messages/{locale}.json`, chia namespace theo feature (VD `priceBoard.title`).
- Định dạng số, tiền, ngày theo locale (VD `1.234,5` với vi và `1,234.5` với en).
- Nội dung AI trả về theo ngôn ngữ người dùng đang chọn (FE gửi kèm `locale` khi gọi API).

## 8. Theme

- Nền sáng là mặc định (landing luôn sáng); người dùng chuyển sáng/tối bằng `shared/components/theme-toggle.tsx`, lựa chọn nhớ trong `localStorage`, không theo theme của máy (`enableSystem={false}`).
- Quản lý theme bằng `next-themes` (class `dark` trên `<html>`), tránh nháy màu khi tải trang.
- Màu sắc và token giao diện định nghĩa trong `DESIGN.md`.

## 9. Quy ước

- Tên thư mục/file: `kebab-case`; component: `PascalCase`.
- Mỗi feature export qua `index.ts`, không import sâu vào feature khác.
- Validate response API bằng Zod tại tầng `api/`.
- Không hard-code text hiển thị, luôn dùng key i18n.
- Biến môi trường public bắt đầu bằng `NEXT_PUBLIC_`.

- Trang `/news` (mục Tin tức trên menu, cần đăng nhập, `proxy.ts` chặn khách): nhập mã, URL giữ `?symbol=`, hiện `NewsPanel` của mã đó và link sang `/stocks/<mã>`. Trang `/stocks/<mã>` cũng có `NewsPanel` (feature `news`) ghép ở tầng `app/`: chỉ khi đã đăng nhập mới gọi `GET /news/<mã>`; tiêu đề là link ra trang nhà xuất bản (`target=_blank`, `rel=noopener noreferrer nofollow`), Zod chỉ nhận link http(s). Tóm tắt AI chỉ chạy khi bấm nút, hiện dạng text kèm danh sách nguồn `[n]` và luôn có `AiDisclaimer`. Hiện là một panel trong trang, chưa phải tab (trang mã chưa có hệ tab).

- Trang `/stocks` có ô tìm mã (`CatalogSearch`, tìm theo mã hoặc tên, lọc sàn và loại) trên danh sách mã đang theo dõi. Trang `/stocks/<mã>` của mã chưa theo dõi hiện trạng thái đang bắt đầu theo dõi và tự hỏi lại mỗi vài giây cho đến khi worker có dữ liệu.

- Trang `/watchlist` (cần đăng nhập): nhiều danh sách, tìm mã trong danh mục để thêm, đổi tên/xoá danh sách. Nút theo dõi (`WatchButton`) nằm ở trang `/stocks/<mã>` (truyền vào `StockView` qua prop `actions` ở tầng `app/`, để hai feature không import nhau). Các dòng của danh sách dùng chung cache `['stock', mã]` và một kết nối SSE duy nhất cho cả danh sách (`useStocksStream`), cột "Nguồn" lấy từ `GET /market/streaming` để nói thật mã nào realtime.
