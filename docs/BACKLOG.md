# BACKLOG: đối chiếu BUSINESS.md với code

> Nguồn sự thật cho việc hoàn thiện sản phẩm. Trạng thái chỉ dùng bốn chữ: `chưa làm`, `đang làm`, `xong`, `chờ tôi`.
> Ưu tiên: P0 lỗi đang có, P1 làm trước, P2 làm sau, P3 nhỏ. Bằng chứng ghi `file:dòng` (đường dẫn tắt: `BE/` = `backend/internal/`, `FE/` = `frontend/src/`).
> Nhánh làm việc: `feat/backlog-decisions`, chỉ commit local.

## Lỗi đang có

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| B1 | Nhãn cột lỗ đè tên tháng ở biểu đồ nhật ký | P0 | xong | `FE/shared/components/charts/bar-chart.tsx:12`, test `bar-chart.test.tsx` |
| B2 | `/stocks/{mã}` sau giờ đóng cửa: ô Tham chiếu là của phiên sau, còn mức thay đổi tính theo phiên vừa đóng | P0 | xong | `FE/features/stocks/components/stock-view.tsx:117`, test `stock-view.test.tsx` |
| B3 | Màn hình nhỏ không có menu điều hướng (sidebar ẩn, không có nút mở) | P0 | xong | `FE/features/dashboard/components/mobile-nav.tsx:9`, test `mobile-nav.test.tsx` |
| B4 | Tải lại trang (hoặc mở hai tab) đúng lúc đang làm mới phiên thì bị đăng xuất: refresh token đã dùng nhưng trình duyệt chưa nhận cookie mới | P1 | xong | `BE/auth/adapter/out/redis/session_store.go` (ConsumeGrace 30 giây), test `session_store_test.go` |

## §1 Tài khoản

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| A1 | Đăng nhập email/mật khẩu, đăng xuất, làm mới phiên | P1 | xong | `BE/auth/application/service.go:46` |
| A2 | Đăng ký email/mật khẩu | P1 | xong | `BE/auth/application/service.go` (Register), `FE/features/auth/components/register-form.tsx` |
| A3 | Đăng nhập Google | P1 | xong | `BE/auth/application/google.go`, `BE/auth/adapter/out/google/client.go`, `FE/features/auth/components/google-button.tsx`; chưa thử với Google thật, cần `GOOGLE_CLIENT_ID/SECRET` |
| A4 | Đổi mật khẩu | P1 | xong | `service.go` (ChangePassword), `FE/features/auth/components/account-view.tsx` |
| A5 | Quên mật khẩu: token, màn hình đặt lại, gửi thư qua SMTP cấu hình bằng env | P1 | xong | `service.go` (RequestReset, ResetPassword), `FE/features/auth/components/password-reset.tsx`; gửi thật cần C2 |
| A6 | Gửi thư qua Gmail App Password | P2 | xong | `BE/platform/mail/mail.go`; các bước tạo App Password ở `backend/.env.example` mục `SMTP_*`. Chưa gửi thư thật |
| A7 | Cập nhật thông tin cá nhân | P1 | xong | `service.go` (UpdateProfile), `account-view.tsx` |
| A8 | Khách xem được bảng điện và thông tin cơ bản | P1 | xong | `BE/market/adapter/in/http/routes.go:26` (không cần đăng nhập) |

## §2 Bảng điện

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| D1 | Bảng giá realtime có trần, sàn, tham chiếu, giá khớp, khối lượng, % | P1 | xong | `FE/features/stocks/components/board-table.tsx`, realtime `hooks/use-stock-list-stream.ts` |
| D2 | Lọc theo sàn và theo nhóm VN30, HNX30 trên bảng giá | P1 | xong | `FE/features/stocks/components/facet-picker.tsx`, `BE/market/application/board.go` |
| D3 | Lọc theo ngành | P2 | xong | Ngành từ file CSV admin nhập (C9). Ô Ngành ở `FE/features/stocks/components/facet-picker.tsx`, `GET /market/board?sector=`, `GET /market/sectors` |
| D4 | Sắp xếp theo giá, khối lượng, % thay đổi | P1 | xong | `FE/features/stocks/lib/board.ts`, `BE/market/application/board.go` |
| D5 | Tìm nhanh mã theo tên hoặc mã | P1 | xong | `FE/features/dashboard/components/quick-search.tsx` |
| D6 | Chỉ số VN-Index, HNX-Index, UPCOM-Index | P1 | xong | `FE/features/dashboard/components/dashboard-view.tsx` (INDICES) |
| D7 | Màu giá và nháy khi đổi giá | P3 | xong | `board-table.tsx` (PriceCell) |

## §3 Chi tiết một mã

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| M1 | Tên, sàn, rổ chỉ số, ngày niêm yết | P1 | xong | `FE/features/stocks/components/stock-view.tsx:218` |
| M2 | Ngành, vốn hóa, ban lãnh đạo, cổ đông lớn | P2 | xong | `FE/features/stocks/components/company-panel.tsx`, `BE/market/application/company_query.go`, migration `000013`; nhập ở `/admin/company` (`company-import.tsx`, `company_import.go`) |
| M3 | Biểu đồ nến/đường theo ngày và tuần, MA, RSI, MACD, Bollinger | P1 | xong | `FE/features/stocks/components/price-chart-panel.tsx:130` |
| M4 | Biểu đồ theo tháng và năm | P2 | xong | `BE/market/application/long_sync.go`, `BE/market/domain/aggregate.go`, `FE/features/stocks/components/price-chart-panel.tsx` |
| M5 | Tin liên quan và AI tóm tắt | P1 | xong | `BE/news/application/articles.go:90`, `summary.go:35` |
| M6 | Lịch chia cổ tức, đại hội cổ đông | P1 | xong | `BE/market/adapter/out/dnse/corporate_source.go`, `FE/features/stocks/components/events-panel.tsx`; chưa thử với DNSE thật |
| M7 | Giải thích thuật ngữ: trang `/glossary`, thuật ngữ trong app là liên kết tới đó (trước là thẻ nổi) | P1 | xong | `FE/features/glossary/`, `FE/shared/components/ui/term.tsx` |
| V1 | Vẽ trên biểu đồ nến: đường xu hướng, mức giá, kênh song song, vùng chữ nhật, Fibonacci; lưu trong trình duyệt theo tài khoản và mã | P1 | xong | `FE/shared/components/charts/drawings.ts`, `use-drawing-tool.ts`, `drawing-layer.tsx`; `FE/features/stocks/hooks/use-drawings.ts` |

## §4 Gợi ý từ AI

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| I1 | Điểm mạnh/yếu, rủi ro, nhận định kèm lý do, phân tích theo phong cách, Kết luận cho admin | P1 | xong | `BE/insight/application/analysis.go:102`, `BE/insight/domain/signal.go:37` |
| I2 | Hỏi đáp với AI về một mã | P1 | xong | `BE/insight/application/ask.go`, `FE/insight/components/ask-panel.tsx` |
| I3 | Tóm tắt tin mới nhất | P1 | xong | `BE/news/application/summary.go:35` |
| I4 | Dòng nhắc chỉ mang tính tham khảo ở mọi khối AI | P1 | xong | `FE/shared/components/ai/ai-disclaimer.tsx:5` |
| I5 | AI_QUALITY P4: kiểm số trong thân bài | P1 | xong | `BE/insight/domain/body.go`, test `body_test.go` |
| I6 | AI_QUALITY P5: sụt giảm từ đỉnh, so với VN-Index, giá trị giao dịch, hỗ trợ/kháng cự | P1 | xong | `BE/insight/domain/technical.go`, `trendline.go` |
| I7 | AI_QUALITY P6: ngưỡng chấm tiêu chí | P1 | xong | `BE/insight/domain/criteria.go`, `FE/features/insight/components/criteria-list.tsx`, test `criteria_test.go` |
| I8 | AI_QUALITY P7: nhận định gắn với ảnh chụp số liệu, khối lượng so cùng giờ | P1 | xong | `BE/insight/domain/volume_time.go`, `moved.go`, `BE/bootstrap/worker_stocks.go` (nến 15 phút), `FE/features/insight/components/reading-numbers.tsx` |
| I9 | AI_QUALITY P8: viết lại Q1-Q11 cho đúng phạm vi, bộ eval Q4 (phần không gọi model) | P2 | xong | `BE/cmd/ai-eval`, `BE/insight/application/eval.go`, `docs/AI_QUALITY.md` |
| I10 | AI_QUALITY P8: tự lưu nhận định kèm ảnh biểu đồ | P1 | xong | `BE/insight/application/saved.go`, migration `000012`, `FE/features/insight/components/saved-panel.tsx`, `FE/shared/utils/capture-svg.ts` |
| I11 | Đo baseline bằng model thật (Q4) | P1 | xong | Chạy 21/12/2026 với `insight-v10`: 81,9% số khớp, hỏi lại 100%, 0,61 USD. Phần lớn là bộ kiểm bắt nhầm, đã sửa ở `BE/insight/domain/evidence.go` |
| I12 | Đo lại sau khi sửa bộ kiểm số | P1 | xong | Chạy 21/12/2026 với `insight-v11`: 89,0% số khớp (47/426), hỏi lại 81,8%, 0,56 USD. Chưa đạt mục tiêu C10, xem I13 |
| I13 | Bộ kiểm số đạt mục tiêu C10 (hỏi lại dưới 30%, số khớp trên 95%) | P1 | xong | `BE/insight/domain/evidence.go`: thêm đơn vị kỳ "thanh", "daily bars"; tên fact viết thẳng (`maxDrawdownPct`, `minusDi14`, `vsIndex…`, `closeInRange…`); "closed", "lows", "changes", "mức sụt", "giảm tối đa"; "không thỏa", "… failed" sau số; "hơn", "kém hơn"; danh sách kỳ chỉ dùng trong cùng câu; câu "A thấp hơn [chỉ báo] B". Đo offline trên 11 câu trả lời đầu của lần I12: số khớp 89,0% → 100% (398 số), hỏi lại 9/11 → 0/11; bộ câu trả lời I11 vẫn 0 số bắt nhầm. Có test cho cả câu đúng và câu sai tương ứng |
| I14 | Đo live xác nhận I13 trên câu trả lời mới | P1 | chờ tôi | Số của I13 đo trên chính các câu đã dùng để sửa nên có thể lạc quan. Xem câu hỏi C11 |

## §5 Danh sách theo dõi

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| W1 | Nhiều danh sách, thêm/bớt mã, xem giá, realtime trong giới hạn | P1 | xong | `BE/watchlist/application/service.go:56`, `BE/market/application/watch_plan.go` |

## §6 Cảnh báo

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| N1 | Cảnh báo giá chạm ngưỡng, khối lượng tăng đột biến | P1 | xong | `BE/alert/application/evaluate.go`, `FE/features/alerts/components/alerts-view.tsx` |
| N2 | Thông báo khi có tin quan trọng | P1 | xong | `BE/alert/application/news.go` |
| N3 | Thông báo trên web | P1 | xong | `FE/features/alerts/components/notification-bell.tsx` |
| N4 | Thông báo qua email (phần code, tắt khi chưa có SMTP) | P2 | xong | `BE/alert/application/email.go`, `BE/platform/mail/mail.go`; gửi thật cần C2 |

## §7 Bộ lọc cổ phiếu

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| S1 | Dữ liệu cuối ngày cho toàn danh mục (giá, %, khối lượng, thanh khoản) | P1 | xong | `BE/market/application/eod_sync.go`, `BE/bootstrap/worker_eod.go` |
| S2 | Lọc theo sàn, rổ, giá, % thay đổi, khối lượng, thanh khoản | P1 | xong | `FE/features/screener/components/screener-view.tsx` |
| S3 | Lưu bộ lọc để dùng lại | P1 | xong | `BE/screener/`, `FE/features/screener/components/saved-filters.tsx` |
| S4 | Lọc theo ngành, vốn hóa | P2 | xong | `FE/features/screener/lib/criteria.ts` (`minCap`, `maxCap` theo tỷ đồng), `BE/screener/domain/filter.go`, `BE/market/domain/board.go` (`MarketCap`) |

## §8 Nhật ký giao dịch

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| J1 | Ghi, sửa, xóa, lọc, ảnh, danh mục, lãi/lỗ, thống kê, nhận xét, AI xem lại | P1 | xong | `BE/journal/application/service.go:80`, `review.go:13` |
| J2 | Xuất nhật ký ra CSV (mở được bằng Excel) | P1 | xong | `BE/journal/domain/csv.go` (WriteCSV) |
| J3 | Nhập giao dịch từ CSV | P1 | xong | `BE/journal/application/import.go`, `FE/features/trading-journal/components/csv-import.tsx` |
| J4 | Đọc/ghi trực tiếp file `.xlsx` | P3 | xong | Chốt 20/12/2026: không làm, CSV là đủ (C7) |

## §8b Chơi ảo, §9 Quản trị

| ID | Mục | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| V1 | Chơi ảo: vốn, khớp lệnh, phí, T+2, chơi lại | P1 | xong | `BE/paper/application/service.go:80` |
| Q1 | Quản trị: chưa có màn hình riêng (đúng BUSINESS §9) | P3 | xong | `BE/auth/adapter/in/http/middleware.go` (`IsAdmin`) |

## Giao diện và trải nghiệm (UI/UX)

> Kiểm tra bằng trình duyệt thật (Edge) trên stack riêng, ba phiên, bắt đầu 22/12/2026: chụp mọi trang ở máy tính 1366px và điện thoại 375px, sáng và tối, khách và đã đăng nhập; quét axe-core (WCAG 2.2 AA); đo tràn ngang, chữ bị cắt, vùng bấm nhỏ.

### Phiên 1: nhìn tĩnh (tương phản, bố cục, chữ)

| ID | Lỗi | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| U1 | Khung "Danh sách theo dõi" ở Tổng quan hiện các mã hệ thống đang lấy giá realtime, không phải danh sách của người đang đăng nhập | P1 | xong | `FE/features/dashboard/components/dashboard-view.tsx:74` |
| U2 | Nhãn % tăng giá không đủ tương phản ở bản sáng (4.18, cần 4.5) | P1 | xong | `FE/shared/components/data/delta-badge.tsx:20` |
| U3 | Sổ lệnh: giá xanh trên thanh đỏ chỉ đạt 3.64 | P1 | xong | `FE/features/stocks/components/order-book.tsx:41` |
| U4 | Bộ lọc cổ phiếu ghi "Chưa lọc được theo ngành và vốn hóa vì chưa có nguồn dữ liệu" trong khi đã lọc được từ C9 | P1 | xong | `vi.json`, `en.json` khóa `screener.note` |
| U5 | Nút phóng to, thu nhỏ biểu đồ bị ép còn 18px trên điện thoại | P1 | xong | `FE/shared/components/charts/candle-chart.tsx` |
| U6 | % thay đổi lúc 1 lúc 2 số thập phân trong cùng một cột (0,0%, +1,5%, +1,33%) | P2 | xong | `FE/shared/components/data/delta-badge.tsx:14` |
| U7 | Số rút gọn tiếng Việt khó hiểu: `T` (tỷ) dễ nhầm với `Tr` (triệu), `N` (nghìn) | P2 | xong | `FE/shared/utils/format.ts:43` |
| U8 | Mục "Nhập hồ sơ doanh nghiệp" xuống hai dòng, đè sát tên cụm ở sidebar | P2 | xong | `vi.json` khóa `nav.adminCompany` |
| U9 | Trang Phân tích: thẻ Hỏi AI bị kéo dài thành khung trắng hơn 2.000px | P2 | xong | `FE/features/insight/components/insight-view.tsx:182` |
| U10 | Nhật ký: bảng theo chiến lược bị cắt cột Tổng lãi/lỗ ở màn hình 1366px | P2 | xong | `FE/features/trading-journal/components/overview.tsx:124` |
| U11 | Điện thoại: bảng cuộn ngang không giữ cột mã, cuộn sang phải thì không biết đang xem mã nào (DESIGN B12) | P2 | xong | `overview.tsx`, `trade-table.tsx`, `paper-view.tsx` |
| U12 | Danh sách định nghĩa ở bảng chỉ báo sai cấu trúc HTML, trình đọc màn hình không ghép được tên với giá trị (74 chỗ) | P2 | xong | `FE/features/insight/components/technical-table.tsx:197` |
| U13 | Điện thoại: nút khoảng thời gian của biểu đồ VN-Index rớt `1Y` xuống dòng hai | P3 | xong | `dashboard-view.tsx` |
| U14 | Lối tắt ở Tổng quan bị cắt chữ, thiếu Cảnh báo và Bộ lọc | P3 | xong | `dashboard-view.tsx:100` |
| U15 | "Tính năng tin tức chưa được cấu hình" hiện màu đỏ như lỗi, trong khi đây là trạng thái | P3 | xong | `FE/features/news/components/news-panel.tsx:44` |
| U16 | Lịch sử lệnh ảo: cột chữ (Mã, Loại) căn phải như số | P3 | xong | `FE/features/paper-trading/components/paper-view.tsx:29` |
| U17 | Bộ lọc: cặp từ/đến bị tách ra hai hàng | P3 | xong | `FE/features/screener/components/screener-view.tsx:43` |
| U18 | Nhật ký: thẻ "Đang nắm giữ" và "AI xem lại" bị kéo cao bằng thẻ bên cạnh, để trắng khoảng 350px | P3 | xong | `FE/features/trading-journal/components/journal-view.tsx` |

Kiểm tra lại: axe-core 0 lỗi ở 8 trang đã sửa (trước đó: lỗi tương phản ở 6 trang, cấu trúc danh sách ở Phân tích), test 205/205.

### Phiên 2: tương tác (bàn phím, form, xoá, trang lỗi, mất kết nối)

| ID | Lỗi | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| U19 | Mất kết nối máy chủ thì hệ thống nói sai sự thật: "Bạn chưa có danh sách nào", "Chưa lưu bộ lọc nào", số mã tăng/giảm là 0, "Chưa có mã nào đang theo dõi", biểu đồ "Worker chưa lấy dữ liệu"; không có nút thử lại | P1 | xong | `FE/features/watchlist`, `screener`, `stocks`, `insight`, `news` |
| U20 | Nhật ký ở màn hình 1366px: cột nút xem chi tiết, sửa, xoá nằm ngoài khung, không có dấu hiệu phải cuộn ngang | P1 | xong | `trading-journal/components/trade-table.tsx` |
| U21 | Trang không tồn tại hiện trang tiếng Anh mặc định của Next.js, không có lối về; không có trang báo lỗi khi giao diện hỏng; thiếu biểu tượng tab (favicon 404) | P1 | xong | `app/[locale]` |
| U22 | Thanh bên thu gọn: Ctrl+K không làm gì; bấm biểu tượng tìm kiếm thì mở rộng nhưng con trỏ không vào ô tìm | P1 | xong | `dashboard/components/sidebar.tsx`, `quick-search.tsx` |
| U23 | Xoá cảnh báo và xoá bộ lọc đã lưu chạy ngay, không hỏi lại (nhật ký và danh sách theo dõi có hỏi); xoá cảnh báo xong con trỏ bàn phím rơi về đầu trang | P2 | xong | `alerts-view.tsx`, `saved-filters.tsx` |
| U24 | Form giao dịch: báo lỗi một câu chung cho mọi ô, không chỉ ô nào sai; mở form không đưa con trỏ vào ô đầu | P2 | xong | `trade-form.tsx` |
| U25 | Mã không có thật: trang mã nhắc người dùng biến cấu hình `MARKET_SYMBOLS`; trang Phân tích nói hai lần rằng đang lấy giá | P2 | xong | `vi.json`, `stock-view.tsx`, `insight-view.tsx` |
| U26 | Tải lại trang lúc máy chủ mất kết nối: người đã đăng nhập bị hiện là "Khách", Nhật ký, Cảnh báo, Chơi ảo và Tài khoản để trống mãi, không báo lỗi | P1 | xong | `auth/session.ts` |
| U27 | Điện thoại: phần chi tiết của một giao dịch cuộn ngang theo bảng nên bị cắt chữ | P2 | xong | `trade-table.tsx` |
| U28 | Dùng bàn phím phải đi qua cả thanh bên mới tới nội dung (không có liên kết "Tới nội dung chính") | P3 | xong | `(main)/layout.tsx` |

Kiểm tra lại trên trình duyệt thật (1366 và 375px): tắt máy chủ thì mọi trang báo "Không tải được dữ liệu" kèm nút Thử lại và tự hồi phục khi máy chủ chạy lại; địa chỉ lạ trả 404 tiếng Việt; bảng giao dịch vừa khung (571/571px). Test 237/237 (thêm 32).

### Phiên 3: các cỡ màn hình, giao diện tối, tiếng Anh, kiểm tra lại phiên 1 và 2

| ID | Lỗi | Ưu tiên | Trạng thái | Bằng chứng |
|---|---|---|---|---|
| U29 | Trang mã ở 1024px: trong Sổ lệnh, giá và khối lượng dính vào nhau, đọc thành một số khác ("47,755.400") | P1 | xong | `stocks/components/order-book.tsx` |
| U30 | Trang chủ ghi "GT khớp (đ): 14,6 nghìn": số của DNSE tính bằng tỷ đồng (đối chiếu: 673,8 triệu cp, 14.559 thì giá trung bình là 21,6 nghìn đồng/cp), nên đang sai một tỷ lần | P1 | xong | `landing/components/market-panel.tsx` |
| U31 | Nhật ký ở 768 và 1024px: cột lãi/lỗ và khối lượng nằm khuất sau cột nút, số ở bảng chiến lược bị cắt giữa chừng ("-241") | P1 | xong | `trading-journal/components/` |
| U32 | Phân tích ở 768 và 1024px: cột giải thích chỉ rộng 1 đến 3 chữ mỗi dòng, bảng dài gấp ba | P1 | xong | `insight/components/signal-list.tsx`, `criteria-list.tsx` |
| U33 | Danh sách theo dõi ở 768 và 1024px: các cột không có khoảng cách, khối lượng dính vào chữ "Realtime" | P2 | xong | `watchlist/components/` |
| U34 | Bảng bộ lọc: ở 1024px tên công ty chỉ còn "CTCP…", ở 768px bảng tràn ra khỏi lề thẻ | P2 | xong | `stocks/components/board-table.tsx` |
| U35 | Đăng nhập, đăng ký ở giao diện tối: liên kết nằm trong câu không phân biệt được với chữ quanh (tương phản 2,2:1) | P2 | xong | `auth/components/` |
| U36 | Chữ còn lẫn từ kỹ thuật ("chưa được cấu hình"); ký hiệu ₫ rơi xuống dòng riêng trên điện thoại | P3 | xong | `vi.json`, `en.json` |

Kiểm tra lại: 13 trang ở 5 cấu hình (375, 768, 1024, 1280, 1366px; sáng và tối; tiếng Việt và tiếng Anh) cùng trang chủ, đăng nhập, đăng ký: axe-core 0 lỗi, không trang nào tràn ngang, các hành vi của phiên 2 vẫn đúng. Test 243/243.

## Màu sắc biểu thị ý đồ

> Yêu cầu của chủ dự án 22/12/2026: dùng màu linh hoạt hơn để thấy được ý đồ, làm trong 2 phiên. Quy tắc: DESIGN.md A3 "Màu ý đồ".

### Phiên 1: bảng màu và trang Phân tích

| ID | Việc | Trạng thái | Bằng chứng |
|---|---|---|---|
| M1 | Bảng màu ý đồ tách khỏi màu giá, một chỗ định nghĩa, khung thông báo chung | xong | `globals.css`, `FE/shared/components/ui/tone.ts`, `notice.tsx` |
| M2 | Nhận định theo nhóm: Tích cực, Trung lập, Tiêu cực có màu riêng | xong | `insight/components/signal-list.tsx` |
| M3 | Tiêu chí của phong cách: Đạt, Đạt một phần, Chưa đạt và từng dấu ✓ ✕ có màu riêng | xong | `insight/components/criteria-list.tsx` |
| M4 | Bảng chỉ báo: thay đổi giá và so với VN-Index dùng màu giá theo dấu; RSI tô vùng dưới 30 và trên 70 | xong | `insight/components/technical-table.tsx`, `reading-numbers.tsx` |
| M5 | Dữ liệu cũ, số liệu đã đổi, ý AI bị bỏ: khung cảnh báo màu hổ phách thay khung xám | xong | `data-notice.tsx`, `insight-view.tsx`, `ask-panel.tsx` |
| M6 | Bài AI: mục Rủi ro, Ký quỹ và Điều cần theo dõi có dấu riêng; mọi khối AI có dấu ✦ tím | xong | `reading-sections.tsx`, `ai-disclaimer.tsx` |
| M7 | Lỗi thấy khi kiểm tra: tiêu đề trong bài AI nhảy từ h2 xuống h4 | xong | `reading-sections.tsx` |

### Phiên 2: các trang còn lại

| ID | Việc | Trạng thái | Bằng chứng |
|---|---|---|---|
| M8 | Chấm kết nối realtime: xanh dương khi đang chạy, hổ phách khi đang nối, xám khi mất | xong | `FE/shared/components/data/stream-status.tsx` |
| M9 | Dấu phiên đang mở ở Tổng quan, trang chủ, Chơi ảo có màu | xong | `dashboard-view.tsx`, `market-panel.tsx`, `paper-view.tsx` |
| M10 | Danh sách theo dõi: mã realtime và mã cập nhật chậm có dấu ● ○ và màu | xong | `watchlist/components/watchlist-row.tsx` |
| M11 | Cảnh báo đang bật hay tạm dừng, thông báo chưa đọc, số trên chuông | xong | `alerts/components/` |
| M12 | Lưu xong, nhập xong, khớp lệnh ảo xong: khung thành công; tính năng đang tắt: khung cảnh báo; lỗi nhập tệp: khung lỗi (trước đây cùng một kiểu xám) | xong | `auth/components/`, `csv-import.tsx`, `company-import.tsx`, `order-form.tsx` |
| M13 | Mua và Bán phân biệt bằng màu ở nhật ký, lịch sử chơi ảo, khối ngoại, khớp lệnh gần nhất | xong | `trade-table.tsx`, `paper-view.tsx`, `foreign-panel.tsx`, `recent-trades.tsx` |
| M14 | Thanh báo mất kết nối có viền và dấu cảnh báo | xong | `auth/components/auth-bootstrap.tsx` |

Kiểm tra lại trên trình duyệt thật: 12 trang ở 4 cấu hình (375, 768, 1366px; sáng và tối; tiếng Việt và tiếng Anh) cùng trang chủ, đăng nhập, đăng ký, quên mật khẩu, và trang Phân tích khi có bài AI: axe-core 0 lỗi, không tràn ngang. Test 265/265.

## Câu hỏi cho chủ dự án

| Mã | Câu hỏi | Phương án đề xuất |
|---|---|---|
| C1 | Đăng nhập Google cần OAuth client (Client ID/secret, redirect URI). Bạn tạo trên Google Cloud được không? | Tạo OAuth client loại Web, đặt vào `backend/.env`; luồng authorization code + PKCE ở backend, tài khoản trùng email đã xác minh thì gộp. |
| C2 | Dùng SMTP nào để gửi thư quên mật khẩu và cảnh báo? | Gmail App Password cho dùng cá nhân; điền các biến `SMTP_*` trong `backend/.env`. Code chạy được ngay khi có. |
| C3 | Ngành, vốn hóa, ban lãnh đạo, cổ đông lớn lấy từ nguồn nào? DNSE không có. | Nhập file CSV ngành (ICB) và số cổ phiếu lưu hành do bạn cung cấp, cập nhật theo quý; hoặc mua API (FiinGroup, SSI). Không cào web khi chưa xem điều khoản. |
| C4 | Duyệt bảng ngưỡng chấm tiêu chí cho P6? | Đề xuất ở cuối file này. |
| C5 | Nhận định và bảng chỉ báo chỉ tính trên phiên đã đóng (P7)? Đổi lại bảng số không chạy theo giá trong phiên. | Đồng ý: hai nơi luôn cùng một bộ số, ghi rõ "tính đến phiên ngày X". |
| C6 | Lưu nhận định: làm nốt hay xoá code? | Làm nốt, tối đa 50 bản mỗi người, gộp với Q5 (bảng `ai_insights`). |
| C7 | Có cần đọc/ghi thẳng `.xlsx` không? Cần thêm một thư viện Go. | Không cần: CSV UTF-8 có BOM mở đúng bằng Excel và Excel lưu lại được CSV. |
| C8 | Cho chạy bộ đo AI với model thật không? Tốn tiền gọi model, 11 ca × 1-2 lượt. | Đồng ý một lần: trong `backend/`, nạp `.env` rồi `go run ./cmd/ai-eval -live -out eval.json`, ghi kết quả vào Nhật ký của AI_QUALITY.md. |

### Trả lời của chủ dự án (20/12/2026)

| Mã | Quyết định |
|---|---|
| C1 | Làm OAuth. Chủ dự án tự tạo client và điền env. |
| C2 | Gmail App Password. |
| C3 | Thêm service Python dùng vnstock. **Chưa làm được, xem C9.** |
| C4 | Duyệt bảng ngưỡng bên dưới. |
| C5 | Bảng chỉ báo vẫn chạy realtime. Nhận định AI gắn với ảnh chụp số liệu, ghi giờ phân tích và hiện bộ số AI đã dùng; chỉ gọi lại model khi số liệu đổi đáng kể (RSI qua 30/70, giá cắt SMA, giá lệch hơn 2%). Tỷ lệ khối lượng trong phiên so với trung bình 20 phiên trước **tính đến cùng giờ**. |
| C6 | Làm tiếp phần lưu nhận định; mỗi lần phân tích lưu kèm ảnh biểu đồ lúc đó vào MinIO. |
| C7 | Không cần `.xlsx`. |
| C8 | Cho phép chạy bộ đo với model thật. |

### Câu hỏi mới

| Mã | Câu hỏi | Phương án đề xuất |
|---|---|---|
| C9 | PyPI đã **cách ly toàn bộ vnstock từ 24/09/2026** để rà soát bảo mật, `pip install vnstock` không chạy. Giấy phép vnstock chỉ cho dùng cá nhân/học tập/nghiên cứu và đòi thoả thuận riêng nếu sản phẩm chủ yếu cho bên thứ ba truy xuất dữ liệu; thế hệ 6 cần gói trả phí và khoá của từng nguồn. Vẫn dùng, đổi nguồn, hay nhập CSV? **Chủ dự án (21/12/2026): cho nhập CSV, có file mẫu để tải về và điền.** Đã làm: chỉ admin nhập (dữ liệu dùng chung cho mọi người), sai một dòng thì không nhập gì, file mẫu chỉ có dòng tiêu đề. Không dùng vnstock. |
| C10 | Chạy bộ đo AI thêm một lần để biết bộ kiểm số sau khi sửa còn bắt nhầm bao nhiêu? C8 mới duyệt một lần, đã dùng. **Chủ dự án (21/12/2026): cho phép.** Đã chạy (I12), 0,56 USD. Mục tiêu: hỏi lại dưới 30%, số khớp trên 95%. |
| C11 | Chạy bộ đo AI live thêm một lần (khoảng 0,6 USD) để xác nhận I13 trên câu trả lời mới? | Đề xuất: đồng ý. Chưa trả lời |

### Bảng ngưỡng đã duyệt (C4)

| Tiêu chí | Đạt | Đạt một phần | Không đạt |
|---|---|---|---|
| Xu hướng dài hạn | giá và SMA50 cùng trên SMA200 | một trong hai | cả hai dưới SMA200 |
| Thay đổi 120 và 250 phiên | cả hai dương | một dương | cả hai âm |
| Biến động (ATR14, % giá) | dưới 2,5% | 2,5% đến 4% | trên 4% |
| Thanh khoản (giá trị bình quân 20 phiên) | từ 20 tỷ đồng | 5 đến 20 tỷ | dưới 5 tỷ |
| Xu hướng ngắn hạn | giá trên SMA20 và SMA20 trên SMA50, ADX từ 20 | một điều kiện | không điều kiện nào |
| Động lượng | RSI 50 đến 70 và histogram MACD dương | một điều kiện | không điều kiện nào |

## Đề xuất (ngoài BUSINESS.md, không làm khi chưa duyệt)

- **Cảnh báo khối lượng so cùng giờ**: cảnh báo hiện so khối lượng cộng dồn trong ngày với trung bình cả ngày, nên không báo sai nhưng báo muộn. Có thể dùng lại cách so cùng giờ của I8.
- **Chạy lại nhận định khi tỷ lệ khối lượng đổi nhiều**: hiện `Moved` (C5) chỉ xét RSI, SMA và giá lệch 2%; nhận định viết lúc 09:30 với khối lượng gấp 3 lần cùng giờ có thể được dùng lại tới 6 giờ khi tỷ lệ đã về 0,7 (số và chữ vẫn khớp nhau vì trả kèm bộ số lúc viết). Có thể thêm điều kiện tỷ lệ vượt qua 1 hoặc đổi cách đo; cần chủ dự án duyệt vì tăng số lần gọi model.
- **Xác minh email khi đăng ký**: hiện ai cũng đăng ký được bằng email của người khác và thư cảnh báo sẽ tới địa chỉ đó. Cần SMTP (C2). Đề xuất: chỉ gửi email cảnh báo cho địa chỉ đã xác minh.

## Nhật ký vòng

| Vòng | Ngày | Nội dung | Lỗi tìm thấy khi rà soát |
|---|---|---|---|
| 1 | 19/12/2026 | Sửa B1, B2, B3 | Không có lỗi mới ngoài B3 (tìm thấy khi lập backlog) |
| 2 | 19/12/2026 | Cảnh báo (§6): giá, khối lượng, tin, thông báo web, email | Gửi lại email khi QUIT lỗi; email chậm chặn vòng kiểm tra giá. Đã sửa cả hai |
| 3 | 19/12/2026 | Bảng giá (§2) và bộ lọc (§7), ô tìm nhanh, 3 chỉ số; chạy thử stack riêng với dữ liệu giả | Số trang quá lớn làm tràn số (đã sửa); B4 (tìm thấy khi chạy thử) |
| 4 | 19/12/2026 | Tài khoản (§1), nhập/xuất CSV (§8), B4 | Liên kết đặt lại mật khẩu cũ vẫn dùng được sau khi đã đổi mật khẩu (đã sửa, có test) |
| 5 | 19/12/2026 | Nến tháng/năm và sự kiện quyền (§3) | Phân trang dừng sớm khi thiếu `totalRecords`; lỗi ghi Redis làm worker tải lại lịch sử liên tục. Đã sửa cả hai |
| 6 | 19/12/2026 | Kiểm số cả bài (P4), thêm chỉ báo (P5), hỏi đáp AI (§4) | Nhận định viết lúc thiếu VN-Index bị giữ 6 giờ; "mạnh hơn" bị đọc thành dấu dương làm loại số đúng. Đã sửa, có test cho lỗi thứ hai |
| 7 | 19/12/2026 | Bộ đo AI (Q4), viết lại Q1-Q11 (P8) | Bộ đo tính số so với VN-Index là sai dù đúng (đã sửa, có test) |
| 8 | 20/12/2026 | Đăng nhập Google (A3) | Không có lỗi mới; thêm test Postgres thật cho `LinkGoogle` |
| 9 | 21/12/2026 | Ngưỡng tiêu chí (I7), nhận định gắn với số liệu lúc phân tích, khối lượng so cùng giờ (I8) | TimescaleDB **không** có khối lượng theo khung giờ như C5 giả định: worker lấy thêm nến 15 phút từ DNSE vào Redis (khoảng 2% hạn mức) |
| 10 | 21/12/2026 | Tự lưu nhận định kèm ảnh biểu đồ (I10), hướng dẫn Gmail (A6); thử chụp biểu đồ trong Edge thật | Nút mở nhận định có `aria-label` che mất ngày và phong cách với trình đọc màn hình (đã sửa) |
| 11 | 21/12/2026 | Chạy bộ đo AI với model thật (I11) | Bộ kiểm số bắt nhầm câu giải thích ngưỡng và danh sách kỳ, làm mất dòng chấm tiêu chí và gọi model hai lần (đã sửa, có test) |
| 12 | 21/12/2026 | Rà soát: chạy trọn luồng trên stack riêng (Redis, MinIO, Postgres, AI giả) và trong Edge: phân tích, lưu, chụp, xem lại, đo 11 trang ở 375 px | Trang Phân tích tràn ngang khi thu nhỏ cửa sổ (đã sửa) |
| 13 | 21/12/2026 | Agent Opus rà soát độc lập toàn nhánh | 2 lỗi vừa, 7 lỗi nhẹ, đã sửa hết: bộ kiểm số nới quá tay; nhận định đầu phiên (chưa có tỷ lệ khối lượng) bị dùng lại 6 giờ; mất ảnh khi rời trang lúc AI đang chạy; nhận định riêng còn trên màn hình sau khi đăng xuất; OpenAPI có khóa thừa; mất tiêu điểm bàn phím khi xóa (cả nhật ký và chơi ảo); đăng nhập Google bị giới hạn thì hiện JSON |
| 14 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 3): diff từ vòng 12 và một lượt mỗi feature (riêng tư theo `user_id`, route đã lưu, Google, OpenAPI) | 2 lỗi nhẹ, đã sửa: câu "RSI14 ở ngưỡng trung tính hiện là 50" lọt bộ kiểm số khi RSI thật là 44.8 (có test); nút đặt lại tiền ảo bấm được hai lần khi đang chạy |
| 15 | 21/12/2026 | Rà soát phần vòng 14 chưa xem: worker, market (DNSE, SSE), news, alert, watchlist, platform, các feature FE còn lại | 3 lỗi nhẹ về giới hạn gọi API, đã sửa (có test): lần thử lại TinyFish không trừ ngân sách mỗi phút; lời gọi DNSE đã giữ chỗ vẫn chạy trong lúc tạm dừng sau 429; `Retry-After` dạng ngày giờ bị bỏ qua. Ghi chú: `proxy.ts` chưa kiểm tra role admin (chưa có trang `/admin`, BE vẫn kiểm tra); cần làm khi thêm trang admin |
| 16 | 21/12/2026 | Rà soát hai bản sửa vòng 14-15 và phần còn sót: vòng EOD, lịch sử dài, sự kiện doanh nghiệp, lịch, cảnh báo mất tick, handler bảng giá/danh mục, OpenRouter, tóm tắt tin, handler watchlist/cảnh báo, FE bộ lọc | 1 lỗi vừa, 1 nhẹ, đã sửa (có test): sau khi hết tạm dừng 429, các lời gọi DNSE bị giữ lại cùng bắn một lúc (lỗi do bản sửa vòng 15); "ngưỡng rồi là 70" vẫn lọt bộ kiểm số |
| 17 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 3): bản sửa vòng 16, các panel của trang mã, bộ lọc đã lưu, khớp khóa vi/en (963 khóa, khớp hết), đối chiếu tài liệu với code | 4 lỗi nhẹ, đã sửa: giá trong sổ lệnh và khớp gần nhất chỉ có màu, không có mũi tên; khối ngoại mua/bán dùng màu giá; mất tiêu điểm bàn phím khi xóa bộ lọc đã lưu (có test); tài liệu thiếu mã lỗi `google_unavailable` |
| 18 | 21/12/2026 | Rà soát bản sửa vòng 17, bảng giá, danh sách mã, tìm mã, trang bộ lọc, khối lượng cùng giờ và đồng bộ nến 15 phút so với quy tắc của chủ sản phẩm, cột trạng thái BACKLOG (49 xong, 4 chờ tôi, mọi file dẫn chứng đều có) | 2 lỗi nhẹ, đã sửa (có test): xóa bộ lọc thất bại thì mất tiêu điểm; phiên mã không giao dịch bị bỏ qua thay vì tính 0 khi so khối lượng cùng giờ (phiên lấy từ nến ngày VNINDEX, vì lịch DNSE chỉ có ngày từ hôm nay) |
| 19 | 21/12/2026 | Rà soát bản sửa vòng 18, cách đưa tỷ lệ khối lượng và `criteriaGrades` vào prompt, biểu đồ giá, phần đọc số của bộ kiểm | 3 lỗi đã sửa (có test): "-0,131" (MACD viết dấu phẩy) bị đọc thành 131 và câu đúng bị bỏ; "1.234,5" đọc thành 12345; số 1990-2100 có đơn vị ("2030 tỷ đồng") bị coi là năm nên không kiểm. Câu mô tả tỷ lệ cùng giờ cho model nói "hôm nay" cả khi phiên cuối là ngày cũ (đổi sang phiên của `lastBarDate`, prompt `insight-v11`). Dùng lại nhận định khi tỷ lệ khối lượng đổi nhiều: ghi vào đề xuất |
| 20 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 3): bản sửa vòng 19, env giữa config, `.env.example` và compose, migration 000012 lên/xuống, sqlc khớp bảng, route khớp OpenAPI, Dockerfile | 2 lỗi đã sửa (có test): câu có năm theo sau là "cổ phiếu", "shares" hay "đồng thời" bị loại oan (lỗi do vòng 19); số có cả nhóm nghìn và phần thập phân ("1.284,56") bị tách làm hai vì mẫu tìm số không nhận. Phần env, migration, sqlc, route, Dockerfile: không có lỗi |
| 21 | 21/12/2026 | Trả lời C9, C10 của chủ dự án: làm C9 (nhập hồ sơ doanh nghiệp từ CSV, ngành và vốn hóa ở bảng giá, bộ lọc, trang mã), chạy lại bộ đo live (I12), sửa bắt nhầm của bộ kiểm số và đo offline (I13); rà soát diff | 2 lỗi vừa do I13, đã sửa (có test): "kém hơn/yếu hơn ngưỡng 50" bị đọc thành "lớn hơn"; "Giá 20,75 cao hơn SMA20 0,5%" (thật ra thấp hơn) được nhận. C9 không có lỗi. Thêm "tỷ lệ", "đồng thời" không phải đơn vị (trước vòng này) |
| 22 | 21/12/2026 | Rà soát lại toàn bộ thay đổi bộ kiểm số từ vòng 20 và phần C9 | 1 lỗi do I13, đã sửa (có test): "hơn" đứng một mình được đọc là "lớn hơn" nên "nhẹ hơn ngưỡng 2,5%", "chậm hơn ngưỡng 25" bị loại oan; thêm đủ nhóm tính từ hướng xuống. C9: không có lỗi |
| 23 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 3): bản sửa vòng 22, toàn bộ thay đổi từ vòng 13 (giới hạn DNSE, TinyFish, khối lượng cùng giờ, bộ kiểm số, C9, FE), ghép nối bootstrap, tài liệu, migration, sqlc | Không có lỗi. Chỉ sửa câu chữ OpenAPI: `maxCap` cũng loại mã chưa có vốn hóa |
| 24 | 21/12/2026 | Rà soát phần vòng 23 chưa đọc: bộ đọc CSV hồ sơ doanh nghiệp, handler, company-import/panel, facet-picker, i18n, các thay đổi bộ kiểm số I13 | 8 lỗi, đã sửa kèm test. Bộ kiểm số (hồi quy từ I13): `fallen`/`falls` chặn nhầm thay đổi giá; `;` giữa các giá trị liệt kê làm mất danh sách phiên; `hơn` đứng trước từ khác ("sâu hơn ngưỡng -10%") bị hiểu là lớn hơn. CSV: xuống dòng trong ô (Alt+Enter) ghép sai người; người giữ hai chức vụ bị tách ở ` - ` cuối; cột trống thừa ở tiêu đề làm hỏng cả file; ô chữ chưa chuẩn hóa NFC. FE: ô ngành hiện "Tất cả ngành" khi bộ lọc đã lưu trỏ tới ngành không còn. Cổng I12 vẫn 100% (398) |
| 25 | 21/12/2026 | Rà soát bản sửa vòng 24, luồng nhập hồ sơ doanh nghiệp đầu cuối (danh mục, giới hạn dòng, chạy thử, transaction, xóa cache), `csvx` sau khi chuyển | 3 lỗi hồi quy từ bản sửa vòng 24, đã sửa kèm test: `hơn` không hướng làm lọt "ADX14 19,9, mạnh hơn ngưỡng 25" (trả lại hướng lớn hơn, thêm `ít … hơn`, `sâu hơn` vào phía thấp); `;` trước một từ vẫn tách mệnh đề; `fallen`/`falls` mang dấu âm. Phần nhập CSV và `csvx` không có lỗi. Cổng I12 100% (398), I11 0/347 |
| 26 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 4): bản sửa vòng 24-25, ghép nối bootstrap, route admin C9, tài liệu/OpenAPI | 1 lỗi hồi quy từ vòng 24, đã sửa kèm test: "the largest fall from the peak was 3.6%" nhận nhầm thay đổi 60 phiên làm mức sụt (thêm `peak` vào nhóm đỉnh). Thêm: "ít nhất/ít ra/ít nhiều … cao hơn" bị `ít … hơn` đọc là phía thấp, đã đặt các cụm này trước. Thêm bộ test câu song sinh (số đúng giữ, số sai bỏ). Giới hạn đã biết: "X% below its peak" đứng sau chỉ báo khác bị bỏ (phía an toàn). Test FE chạy song song với build Go bị quá giờ (5/186), chạy riêng 186/186 qua. Cổng I12 100% (398), I11 0/347 |
| 27 | 21/12/2026 | Rà soát gộp các bản sửa vòng 24-26, dựng câu song sinh số sai cho mọi câu giữ mới | 2 lỗi, đã sửa kèm test: danh sách phiên trước `; -6,8% trong 120 phiên` lấn sang số đã có phiên riêng (giờ bỏ qua danh sách khi số có phiên ngay sau trong mệnh đề); `sâu hơn` so theo độ lớn thay vì "thấp hơn". Cổng I12 100% (398), I11 0/347 |
| 28 | 21/12/2026 | Rà soát gộp vòng 24-27 (đặc biệt `windowOf` với `hi` là cuối mệnh đề, `sâu hơn` có phủ định), câu song sinh cho mọi câu giữ mới, CSV, facet-picker | Không có lỗi |
| 29 | 21/12/2026 | Rà soát toàn hệ thống (vòng thứ 5): lọc `user_id` dữ liệu riêng tư (journal, alert, insight và ảnh MinIO, screener), DNSE (limiter, Retry-After, TLS, log), TinyFish, migration 000013 và sqlc, route C9 và OpenAPI, i18n, Google OAuth, đặt lại mật khẩu, thu hồi phiên | Không có lỗi. Dưới ngưỡng: hai lần tải ảnh cùng lúc cho một nhận định ghi đè cùng key (chỉ ảnh của chính người dùng). Hai vòng sạch liên tiếp (28, 29) |
