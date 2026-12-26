# Thiết kế giao diện: Web phân tích chứng khoán

> Bản nháp, thoải mái chỉnh sửa. Dựng theo khung "Mẫu triển khai frontend" (GSAP + Lenis + Apple / React Bits), đã điền sẵn cho dự án này. Kiến trúc code ở [FE_ARCHITECTURE.md](FE_ARCHITECTURE.md), nghiệp vụ ở [BUSINESS.md](BUSINESS.md).
>
> Quy ước trong file: mục ghi **(đề xuất)** là giá trị gợi ý, chưa chốt. Chốt xong thì bỏ chữ "đề xuất" và cập nhật bảng.

---

## A. Thông tin đã chốt cho dự án

### A1. Thông tin dự án

| Mục | Giá trị |
|---|---|
| Tên sản phẩm | Web phân tích chứng khoán (tên thương mại chốt sau) |
| Repo / thư mục | `stock-analysis` (FE: Next.js, BE: Go) |
| Framework | Next.js (App Router) + TypeScript |
| Ngôn ngữ giao diện | Tiếng Việt (mặc định) và tiếng Anh, qua `next-intl` |
| Người dùng chính | Nhà đầu tư cá nhân Việt Nam, xem bảng điện, phân tích kỹ thuật, ghi nhật ký giao dịch |
| Font | **Plus Jakarta Sans** cho toàn app (từ 18/12/2026, thay Inter): có đủ dấu tiếng Việt, chữ số rộng bằng nhau. Tự host bằng `@fontsource-variable/plus-jakarta-sans`, không dùng CDN lúc chạy. Nhãn nhỏ (tên nhóm menu, nhãn ở landing) dùng font monospace của hệ thống |
| Icon | `lucide-react` |
| Biểu đồ | **SVG tự vẽ** (không dùng thư viện biểu đồ bên ngoài); xem mục B8 |

### A2. Thư viện component

Chọn **Kết hợp**:

- **Apple-style** cho toàn bộ UI: tự viết các primitive kiểu shadcn trong `src/shared/components/ui/` (mỗi file một component, re-export qua `index.ts`). Viền mảnh, bo góc vừa, kính mờ cho thanh điều hướng.
- **React Bits** chỉ dùng ở landing / trang giới thiệu (nếu có): tiêu đề tách chữ, số đếm. Không dùng trong bảng điện, trang chi tiết mã, nhật ký, admin.

Khác với app học tập dùng nhiều khoảng trắng, đây là app **dày dữ liệu**: ưu tiên mật độ thông tin, bo góc nhỏ hơn (`rounded-lg` / `rounded-xl` thay cho `rounded-3xl`), padding gọn trong bảng.

Quy tắc khi dùng React Bits: đọc source trước khi thêm, không dùng nền WebGL/canvas trang trí, không dùng hiệu ứng lặp vô hạn, mọi component phải tôn trọng chế độ giảm chuyển động. Quy tắc "không canvas" chỉ áp cho **nền trang trí**, không áp cho thư viện biểu đồ (Lightweight Charts vẽ bằng canvas là được phép).

### A3. Theme màu toàn cục

**Nền sáng là mặc định** (FE_ARCHITECTURE §8). Từ 18/12/2026, theo yêu cầu của người dùng, toàn app dùng phong cách của landing (A4): đen trắng, viền mảnh, gần như không đổ bóng; thay cho bảng màu đỏ EntradeX trước đó. Nền tối: người dùng tự bấm nút mặt trời/mặt trăng, lựa chọn lưu trong trình duyệt; **không** theo theme của máy. Bản tối là theme thiết kế riêng: xám trung tính, lớp càng nổi càng sáng (`bg` → `surface` → `surface-2` → `raised`), không dựa vào bóng. Chữ và màu giá đạt tương phản ≥ 4.5:1 trên `bg`, `surface`, `surface-2` ở cả hai theme. Không đặt chữ màu giá trên `raised` ở bản tối (`price-down` chỉ đạt 3.98:1).

#### Màu nền tảng

| Token | Vai trò | Tối | Sáng (mặc định) |
|---|---|---|---|
| `bg` | Nền trang (app bản sáng dùng `surface-2` làm nền trang để thẻ trắng nổi lên) | `#0a0a0a` | `#ffffff` |
| `surface` | Sidebar, card, panel, bảng | `#141414` | `#ffffff` |
| `surface-2` | Header bảng, ô input, ô chọn | `#1c1c1c` | `#fafafa` |
| `raised` | Đoạn đang chọn của công tắc/tab, menu nổi, thẻ giải thích | `#303030` | `#ffffff` |
| `hairline` | Viền | `#262626` | `#eaeaea` |
| `text` | Chữ chính | `#ededed` | `#111111` |
| `text-muted` | Chữ phụ | `#a1a1a1` | `#666666` |
| `primary` | Nút chính (chữ dùng `primary-text`), mỗi màn hình chỉ nên có một | `#ededed` | `#111111` |
| `accent` | Chấm trang trí nhỏ, không dùng cho chữ | `#ff6338` | `#ff4b1f` |
| `focus` | Viền focus bàn phím | `#ededed` | `#111111` |
| `danger` | Lỗi, xoá (không phải giá giảm) | `#ff7a70` | `#ca1010` |
| `warning` | Đạt một phần, cần đọc cẩn thận: dữ liệu cũ, RSI ở vùng cực trị, mã bị tạm ngừng | `#f5b83d` | `#875a00` |
| `chart-line` | Biểu đồ thống kê (không phải giá) | `#7b8fd0` | `#3a519a` |

`accent` cam đỏ **gần với màu giá giảm**: chỉ dùng làm chấm trang trí nhỏ, không dùng cho số liệu. Mục menu và tab đang chọn dùng nền trung tính (`fill`, `raised`), không dùng màu. Biểu đồ vùng của giá và chỉ số tô xanh, đỏ hoặc cam theo điểm cuối so với điểm đầu của khoảng đang xem.

#### Màu ý đồ (mọi thứ không phải giá, từ 22/12/2026)

Màu để nhìn là hiểu ý, thay cho đen trắng toàn bộ. Tách khỏi màu giá: xanh dương và cam gạch thay cho xanh lá và đỏ, để một nhận định không trông như tín hiệu mua/bán, và người mù màu đỏ - lục vẫn phân biệt được.

| Token | Ý | Dùng cho | Tối | Sáng |
|---|---|---|---|---|
| `tone-good` | Tốt, đang chạy, xong | Tích cực, Đạt, ✓, realtime, thao tác thành công | `#6ea8ff` | `#1b5fc1` |
| `warning` | Một phần, cẩn thận | Đạt một phần, dữ liệu cũ, mục Rủi ro và Ký quỹ của bài AI | `#f5b83d` | `#875a00` |
| `tone-bad` | Chưa tốt (không phải lỗi) | Tiêu cực, Chưa đạt, ✕ | `#ff8a5c` | `#b83a06` |
| `danger` | Lỗi, xoá | Lời báo lỗi, nút xoá | `#ff7a70` | `#ca1010` |
| `tone-ai` | Do AI viết | Dấu ✦ ở `AiDisclaimer`, mục Điều cần theo dõi | `#b79cff` | `#6b3fc0` |
| `text-muted` | Trung tính, chưa có dữ liệu | Trung lập, Không xét hướng, đã tắt | `#a1a1a1` | `#666666` |

- Lấy class từ `TONE_TEXT` (`shared/components/ui/tone.ts`); khung thông báo dùng `Notice` (`success` / `warning` / `danger`), không tự ghép màu.
- Hai chiều của một lệnh (chữ Mua / Bán ở nhật ký, chơi ảo, khối ngoại, khớp lệnh gần nhất) dùng `SIDE_TEXT`: xanh dương cho mua, cam gạch cho bán. Đây là để phân biệt chiều, không phải khen chê. Giá trong sổ lệnh và khớp lệnh vẫn dùng màu giá.
- Trạng thái đang chạy (realtime, phiên đang mở, cảnh báo đang bật, thông báo chưa đọc) dùng `tone-good`; đang nối lại dùng `warning`; đã tắt để xám.
- Màu không đứng một mình: luôn có ký hiệu, icon hoặc chữ cùng nghĩa bên cạnh.
- Chỉ tô phần mang ý (chữ trạng thái, dấu, icon). Phần giải thích giữ `text-muted`; không tô cả hàng hay cả thẻ.
- Chữ đạt ≥ 4.5:1 trên `bg`, `surface`, `surface-2` và trên nền nhạt 10% của chính nó.

#### Màu giá (cố định theo BUSINESS.md §2)

| Token | Ý nghĩa | Tối | Sáng |
|---|---|---|---|
| `price-up` | Tăng | `#34c85e` | `#197532` |
| `price-down` | Giảm | `#ff4a4a` | `#ca1010` |
| `price-ref` | Bằng tham chiếu | `#ffad0d` | `#8a6100` |
| `price-ceil` | Giá trần | `#f365ff` | `#b01abd` |
| `price-floor` | Giá sàn | `#40cbf9` | `#08698a` |

Quy tắc màu giá:
- Chỉ dùng các token `price-*` cho **dữ liệu giá và lãi/lỗ**. Không dùng chúng cho nút, link, trạng thái hệ thống. Lỗi hệ thống dùng `danger`, không dùng `price-down`.
- **Màu không bao giờ là tín hiệu duy nhất**: luôn kèm dấu (`+1,25%` / `−0,80%`) hoặc mũi tên (▲ ▼), để người mù màu và màn hình đen trắng vẫn đọc được. Giá trần / sàn có thêm nhãn nhỏ hoặc `title` "Trần" / "Sàn".
- Lãi/lỗ trong nhật ký giao dịch dùng lại `price-up` / `price-down`.
- Kiểm tra tương phản tối thiểu 4.5:1 cho chữ số trên `surface` và `surface-2` ở cả hai theme trước khi chốt mã màu.
- Màu giá đặt trên chính nền nhạt 10% của nó (`DeltaBadge`) cũng phải đạt 4.5:1.

Thang `gray-50 … gray-950`: tạo đủ 11 bậc từ `text-muted` (ví dụ dùng uicolors.app), ghi lại ở đây khi chốt: ____

### A4. Theme theo từng trang

| Trang / route | Chế độ | Ghi chú |
|---|---|---|
| Landing `/[locale]` | **Luôn sáng** | Feature `features/landing/`. Từ 18/12/2026, theo yêu cầu của người dùng, phong cách lấy theo agentnative.vn (chỉ lấy phong cách, không lấy logo, chữ hay hình). Dùng chung token bản sáng ở A3; bản tối trong `globals.css` bỏ qua trang có class `landing` (`.dark:not(:has(.landing))`). Dải xen kẽ `surface-2`. Không có nút đổi theme ở trang này. Thứ tự: thanh điều hướng phẳng cao 64px dính trên cùng, đường kẻ dưới canh theo khung 1200px, công tắc ngôn ngữ VI/EN; hero căn giữa trên lưới mờ; khung cửa sổ trên nền chấm chứa panel VN-Index **dữ liệu thật** (hook của feature `dashboard`, không có dữ liệu thì hiện `—`); dải 3 cam kết; câu giới thiệu lớn; Tính năng là các hàng xếp dọc (chữ trái, hình minh hoạ phải, ghi rõ "không phải dữ liệu thật"); Cách dùng là 3 tab bấm; Hỏi đáp một cột hẹp căn giữa; CTA; footer có câu miễn trừ và nguồn dữ liệu. Chuyển động: hero và từng mục hiện mờ dần, trượt lên nhẹ một lần; Lenis chỉ ở trang này; tắt hết khi giảm chuyển động |
| Dashboard `(main)/dashboard` | Theo theme | Khung app: sidebar trái (logo, ô tìm kiếm, nhóm menu theo chức năng: "Thị trường" (Tổng quan, Cổ phiếu, Bộ lọc, Tin tức), "Phân tích & theo dõi" (Phân tích, Danh sách theo dõi, Cảnh báo), "Giao dịch của tôi" (Nhật ký, Chơi ảo), "Trợ giúp" (Thuật ngữ), "Quản trị" chỉ cho admin; nút tròn trên đường viền phải của sidebar thu gọn còn icon (tên mục hiện khi rê chuột, ô tìm thay bằng icon kính lúp bấm vào thì mở lại), lựa chọn nhớ bằng cookie `sidebar-collapsed` để lần tải sau không nháy, tài khoản + ngôn ngữ ở đáy), thẻ chỉ số có badge thay đổi (chấm màu + % có dấu), biểu đồ vùng đơn sắc. Chưa có dữ liệu thì hiện `—`, không bịa số. Đăng nhập xong chuyển về đây |
| Đăng nhập / đăng ký `(auth)` | Theo theme | Form gọn, không animate form |
| Bảng điện (trang chủ `(main)/page.tsx`) | Theo theme | Mật độ cao, header bảng dính (`sticky`), không smooth scroll |
| Chi tiết mã `stocks/[symbol]/*` | Theo theme | Biểu đồ nến + tab Tổng quan / AI / Tin tức (hiện Tin tức là panel xếp dọc, chưa có hệ tab) |
| Cổ phiếu `stocks` | Theo theme | Bảng giá chung `BoardTable`: trần, TC, sàn (từ `lg`), giá, thay đổi, khối lượng; bấm tiêu đề để sắp xếp; giá đổi thì nháy nền bằng CSS (`flash-up`, `flash-down`). Tab Toàn thị trường thêm GTGD và ngày của giá |
| Watchlist, Screener | Theo theme | Dùng chung component bảng với bảng điện |
| Cảnh báo `alerts` | Theo theme | Trái: form đặt cảnh báo; phải: danh sách đang đặt và hộp thông báo, mục mới có chấm `primary`. Số chưa đọc trên chuông ở sidebar và thanh trên điện thoại |
| Nhật ký giao dịch `journal` | Theo theme | Bảng giao dịch, thống kê, biểu đồ lãi/lỗ |
| Chơi ảo `paper` | Theo theme | Tài khoản tiền ảo, đặt lệnh, danh mục; luôn ghi rõ là tiền ảo |

Ngoài landing (luôn sáng), không có trang nào ép sáng hoặc ép tối riêng. Theme chỉ có một nguồn là `next-themes`.

### A5. Mức độ chuyển động

- Cường độ: **Nhẹ** cho toàn app (app làm việc hằng ngày, dày số liệu). Landing (nếu có) được phép mức **Vừa**.
- Smooth scroll bằng Lenis: **chỉ bật ở landing**. **Tắt** ở bảng điện, chi tiết mã, screener, watchlist, nhật ký, admin và mọi trang có bảng dài, header dính hoặc danh sách ảo hoá (virtualized), vì Lenis làm lệch `sticky` và tính toán vị trí của danh sách ảo.
- Hiệu ứng theo cuộn (ScrollTrigger): chỉ ở landing.
- Nháy màu khi giá đổi (price flash): có, nhưng làm bằng **CSS**, không dùng GSAP (xem B7).

---

## B. Phần cố định

### B1. Stack giao diện và chuyển động

| Việc | Thư viện | Ghi chú |
|---|---|---|
| CSS | Tailwind CSS v4 | Token khai báo trong `@theme` (B3) |
| Theme sáng/tối | `next-themes` | Class `dark` trên `<html>`, tự chống nháy màu khi tải trang |
| Animation | `gsap` + `@gsap/react` (`useGSAP`) | Cho dialog, menu, sheet, landing. Không dùng cho từng tick giá |
| Theo cuộn | `gsap/ScrollTrigger` | Chỉ ở landing |
| Cuộn mượt | `lenis` | Chỉ ở landing, do ticker của GSAP điều khiển (`autoRaf: false`) |
| Tách chữ | `gsap/SplitText` (qua SplitText của React Bits) | Chỉ cho tiêu đề tĩnh |
| Biểu đồ giá | SVG tự vẽ (`shared/components/charts/`) | Xem B8 |
| Biểu đồ thống kê | SVG tự vẽ, cùng bộ helper với biểu đồ giá | Cho thống kê nhật ký, so sánh ngành |
| Icon | `lucide-react` | Một bộ duy nhất |

```bash
npm i gsap @gsap/react lenis next-themes lucide-react
```

Mọi component có animation, theme, biểu đồ hoặc realtime là **Client Component** (`'use client'`). Server Component chỉ render dữ liệu tĩnh (thông tin doanh nghiệp).

### B2. Cấu trúc thư mục (phần giao diện)

Theo FE_ARCHITECTURE §3: phần dùng chung nằm trong `src/shared/`, phần riêng của nghiệp vụ nằm trong `src/features/<feature>/components/`.

```text
src/
├── app/
│   ├── globals.css               # @theme tokens, .glass, .surface, price flash, reduced-motion fallback
│   └── [locale]/layout.tsx       # ThemeProvider (next-themes), font, i18n, query client
├── shared/
│   └── components/
│       ├── ui/                   # Apple-style primitives: button, input, select, tabs, dialog,
│       │                         # table, badge-free status text, tooltip... re-exported via index.ts
│       ├── data/                 # PriceCell, ChangeCell, NumberCell, DataTable, Sparkline
│       ├── charts/               # AreaChart, BarChart, CandleChart, Sparkline (SVG), indicators, chart-math
│       ├── ai/                   # AiDisclaimer, AiText (plain text / sanitized markdown)
│       └── motion/
│           ├── reducedMotion.ts  # prefersReducedMotion()
│           ├── useSmoothScroll.ts# the only place that creates Lenis (landing only)
│           ├── gsapMotion.tsx    # presets: animateIn, <Enter>
│           └── (React Bits components for landing: SplitText, CountUp...)
└── features/<feature>/components/ # feature-specific UI, built from shared/components
```

Component trong `features/` không import component nội bộ của feature khác (FE_ARCHITECTURE §2). Thứ gì hai feature cùng cần (ví dụ ô giá dùng ở bảng điện, watchlist, screener) thì đưa vào `shared/components/data/`.

### B3. Token màu (Tailwind v4)

Giá trị nằm ở một chỗ duy nhất: `src/app/globals.css` (`@theme` là bản sáng, `.dark:not(:has(.landing))` là bản tối), khớp với bảng A3. Theme mặc định đặt ở `shared/components/providers/app-providers.tsx`.

Quy tắc dùng token:
- Không hard-code màu cho bề mặt hay chữ: dùng `bg-surface`, `text-text-muted`, `border-hairline`, không dùng `bg-white`, `text-gray-500`.
- Màu giá luôn qua `text-price-up` / `text-price-down`..., không viết mã hex trong component.

### B4. Số liệu và định dạng

- Mọi ô số dùng class `num` (`tabular-nums`) và căn phải trong bảng.
- Định dạng theo locale bằng `Intl.NumberFormat` (qua helper trong `shared/utils/`): `vi` → `1.234,5`, `en` → `1,234.5`. Không tự nối chuỗi số.
- Dấu âm dùng ký tự `−` (U+2212) hoặc để `Intl` tự định dạng, luôn có dấu `+` cho số dương ở cột thay đổi (`signDisplay: 'exceptZero'`).
- Đơn vị rõ ràng ở header cột (VD "KL (cp)", "GT (tỷ)"), không lặp đơn vị trong từng ô.
- Ngày giờ theo múi giờ `Asia/Ho_Chi_Minh`, định dạng theo locale.
- Không có dữ liệu: hiện `—` màu `text-muted`, không hiện `0`.

Component chuẩn trong `shared/components/data/`:

| Component | Việc |
|---|---|
| `PriceCell` | Hiện giá, tự chọn màu theo so sánh với tham chiếu / trần / sàn, nháy màu khi đổi (B7) |
| `ChangeCell` | Hiện thay đổi tuyệt đối hoặc %, có dấu và mũi tên, màu `price-up` / `price-down` / `price-ref` |
| `NumberCell` | Số thường (khối lượng, giá trị, chỉ số tài chính), không màu |
| `DataTable` | Bảng có header dính, sắp xếp, ảo hoá hàng khi nhiều mã |

### B5. Giảm chuyển động

```ts
// src/shared/components/motion/reducedMotion.ts
/** True when the user asked the system to reduce motion. Every animation must respect this. */
export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined') return true; // server render: no motion
  return window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;
}
```

Trong test (Vitest setup), giả lập `matchMedia` trả về `reduce: true` để test chạy không có animation.

### B6. GSAP preset và Lenis

Preset GSAP dùng chung (dialog, menu, sheet), rút gọn từ mẫu gốc:

```tsx
// src/shared/components/motion/gsapMotion.tsx (shortened)
'use client';
import { useGSAP } from '@gsap/react';
import { gsap } from 'gsap';
import { prefersReducedMotion } from './reducedMotion';

gsap.registerPlugin(useGSAP);

export type EnterPreset = 'sheet' | 'panel' | 'fade' | 'pop' | 'message' | 'rise';

const PRESETS: Record<EnterPreset, { from: gsap.TweenVars; to: gsap.TweenVars }> = {
  sheet:   { from: { opacity: 0, y: 20, scale: 0.98 }, to: { duration: 0.45, ease: 'expo.out' } },     // dialogs
  panel:   { from: { opacity: 0, x: 48 },              to: { duration: 0.45, ease: 'expo.out' } },     // side sheets (order detail, AI panel)
  fade:    { from: { opacity: 0 },                     to: { duration: 0.25, ease: 'power2.out' } },   // overlays
  pop:     { from: { opacity: 0, y: -6, scale: 0.95 }, to: { duration: 0.28, ease: 'back.out(1.6)' } },// menus, search dropdown
  message: { from: { opacity: 0, y: 12 },              to: { duration: 0.4, ease: 'power3.out' } },    // new AI chat messages
  rise:    { from: { opacity: 0, y: 10 },              to: { duration: 0.35, ease: 'power3.out' } },   // tab content swap
};

/** Plays a preset. Only opacity and transform change; inline styles are cleared afterwards. */
export function animateIn(targets: gsap.TweenTarget, preset: EnterPreset, vars: gsap.TweenVars = {}) {
  if (prefersReducedMotion()) return null;
  const { from, to } = PRESETS[preset];
  return gsap.fromTo(targets, { ...from }, { opacity: 1, x: 0, y: 0, scale: 1, ...to, ...vars, clearProps: 'opacity,transform' });
}
```

Lenis + ScrollTrigger: dùng nguyên hook `useSmoothScroll` của mẫu gốc (GSAP ticker điều khiển Lenis, `autoRaf: false`, `lenis.on('scroll', ScrollTrigger.update)`), đặt tại `shared/components/motion/useSmoothScroll.ts`, và **chỉ gọi ở layout của landing**. Các trang khác cuộn bằng trình duyệt.

Mẫu sử dụng:
- `<dialog>` (thêm giao dịch, sửa cảnh báo): gọi `dialog.showModal()` rồi `animateIn(dialog, 'sheet')`. Chỉ animate `opacity`, không dùng `autoAlpha`, để focus trong dialog không bị mất.
- Ô tìm mã (`FPT`, `Vinamilk`): danh sách gợi ý mở bằng preset `pop`.
- Chat AI: chỉ animate tin **mới thêm vào**. Khi câu trả lời đang stream qua SSE, không animate từng đoạn chữ; chỉ animate khung tin nhắn một lần khi nó xuất hiện.
- Đổi tab trong chi tiết mã: preset `rise` cho nội dung tab mới.

### B7. Nháy màu khi giá đổi (price flash)

Bảng điện có thể nhận hàng trăm cập nhật mỗi giây. Không chạy một tween GSAP cho mỗi tick.

- Khi giá của một ô đổi, thêm class `flash-up` hoặc `flash-down` trong khoảng 400 ms rồi gỡ. Chỉ đổi `background-color`, không đổi kích thước, không dịch chuyển (không gây layout shift).
- Dùng CSS `transition` / `@keyframes` ngắn, không lặp. Đây là ngoại lệ được phép so với quy tắc "mọi animation qua GSAP".
- Chế độ giảm chuyển động: không nháy, chỉ đổi màu chữ ngay lập tức (đã có sẵn nhờ khối `prefers-reduced-motion` ở B3).
- Chỉ ô thay đổi mới render lại (dữ liệu realtime ghi vào cache theo từng mã, FE_ARCHITECTURE §4).

```css
@keyframes flash-up   { from { background-color: color-mix(in srgb, var(--color-price-up) 28%, transparent); } }
@keyframes flash-down { from { background-color: color-mix(in srgb, var(--color-price-down) 28%, transparent); } }
.flash-up   { animation: flash-up 400ms var(--ease-apple); }
.flash-down { animation: flash-down 400ms var(--ease-apple); }
```

### B8. Biểu đồ

**Biểu đồ giá** vẽ bằng **SVG tự viết**, không dùng thư viện biểu đồ hay logo bên thứ ba:

- **Phóng to / thu nhỏ (biểu đồ nến)**: lăn chuột hoặc chụm hai ngón quanh vị trí con trỏ, nút `−` `+` và đặt lại, phím `+` `-` `0`; kéo (hoặc `Shift` + lăn) để xem quá khứ; nhấp đúp để đặt lại. Nút khoảng thời gian (1M/3M/6M/1Y) là khung nhìn lúc mở, thu nhỏ được tới hết dữ liệu đã có; tối thiểu 10 nến; trục giá tự co theo nến đang thấy. Biểu đồ đường chưa có phóng to.
- **Vẽ trên biểu đồ nến** (`drawings.ts`, `drawing-layer.tsx`, `drawing-shape.tsx`, `drawing-toolbar.tsx`): thanh công cụ nằm trên biểu đồ; kéo từ điểm đầu tới điểm cuối hoặc nhấn hai lần. Hình neo theo thời gian và giá nên đúng chỗ khi đổi khung ngày/tuần/tháng hay phóng to. Nét liền màu `text`, không dùng màu giá hay màu ý đồ; hình đang chọn dày hơn và có núm tròn. Danh sách hình dưới biểu đồ (để vẽ xong biểu đồ không bị đẩy đi) là đường chọn và xoá bằng bàn phím; phím mũi tên và `Enter` đặt điểm, `Esc` huỷ, `Delete` xoá. Lưu ở `localStorage` (`drawings:{user}:{mã}`, hook `use-drawings.ts` của `stocks`).
- Hiện có `AreaChart` (vùng đơn sắc, lưới, nhãn trục, tooltip khi rê chuột hoặc phím ←/→) và `Sparkline` ở `shared/components/charts/`; phần tính toán (tick, nhãn trục, điểm gần nhất) nằm ở `chart-math.ts` và có test.
- Màu lấy từ token `chart-line` / `chart-fill` / `chart-grid`, nên đổi theme là tự đổi. Biểu đồ vùng của chỉ số dùng màu đơn sắc, không dùng màu giá.
- Chọn khoảng thời gian (1M / 3M / 6M / 1Y) tính theo số phiên của nến ngày; FE chỉ cắt dữ liệu, không tự gộp nến. Riêng biểu đồ VN-Index ở Tổng quan có thêm **1W**, và 1W / 1M vẽ bằng **nến 15 phút** (cùng độ chi tiết với biểu đồ của DNSE): lấy đúng một tuần / một tháng lịch tính ngược từ nến cuối, có cột khối lượng khớp mờ ở đáy, tooltip hiện ngày giờ, điểm và khối lượng.
- `CandleChart` (nến + khối lượng, SVG, `shared/components/charts/candle-chart.tsx`) và các chỉ báo thuần trong `indicators.ts` (có test): MA20 / MA50 và Bollinger (20, 2) vẽ đè trên khung giá; RSI 14 (mốc 30 / 70) và MACD 12/26/9 (đường, tín hiệu, cột) ở pane riêng dưới cùng trục thời gian. Chỉ báo tính trên toàn bộ chuỗi rồi mới cắt theo khoảng đang xem, nên đường MA không bị hụt ở mép trái. Tham số mặc định ghi trên nút bật/tắt và trong chú thích.
- Khung thời gian: **Ngày** và **Tuần** (DNSE chỉ có 1, 3, 5, 15, 30 phút, 1H, 1D, 1W; không có nến tháng/năm, và FE không tự gộp nến), thêm **Tháng** và **Năm** do backend gộp từ nến ngày: luôn hiện cả lịch sử nên không có nút chọn khoảng, trục và ô chú thích ghi tháng/năm. Nến tuần do worker lấy từ DNSE (`1W`, 3 năm). Trang mã chưa có nến phút trong ngày.
- Có `aria-label` tóm tắt cho trình đọc màn hình; không animation khi dữ liệu realtime đổ vào.
- `BarChart` (cột nhóm, SVG, `bar-chart.tsx`): cho số liệu thống kê (nhật ký giao dịch). Màu đơn sắc từ `chart-line` / `text-muted`, không dùng màu giá; mỗi cột ghi giá trị ngay trên cột (không đủ chỗ thì bỏ nhãn, xem ở trục và khi rê chuột), số âm (lỗ) nằm dưới trục 0. Riêng dữ liệu lãi/lỗ (tháng, ở `/journal`) dùng prop `signed`: cột `price-up` / `price-down` theo dấu, nhãn phải có dấu +/− (`formatSignedCompact`).
- Tab Phân tích (`/analysis`): `PriceChartPanel` của trang mã với MA, RSI, MACD bật sẵn (cùng công thức và cùng nến với bảng chỉ báo và dữ liệu đưa cho AI), và nhận định AI tách theo các mục cố định thành từng khối có tiêu đề; dòng "Tiêu chí: nhận xét" in đậm phần tiêu chí. Mọi thứ vẫn render dạng text, không Markdown. Không vẽ đỉnh/đáy 20, 60 phiên thành đường ngang, để không trông như vùng mua hay mức cắt lỗ.

**Biểu đồ thống kê** (nhật ký giao dịch, so sánh ngành): cột, đường đơn giản. Màu lãi/lỗ dùng `price-up` / `price-down`; các chuỗi khác dùng thang xám hoặc một bảng màu trung tính riêng, không dùng 5 màu giá.

### B9. Giao diện AI

- Hỏi đáp AI (`AskPanel`, tab Phân tích): ô câu hỏi, ba câu gợi ý điền sẵn vào ô, câu trả lời mới nhất ở trên. Khi có ý bị bỏ vì sai số thì hiện một dòng `DroppedNotice` dưới bài.
- Mọi khối nội dung AI (tóm tắt, nhận định, chat, nhận xét nhật ký) đi kèm component `AiDisclaimer` cố định, hiện đúng câu trong BUSINESS.md §4: *"Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư."* (và bản tiếng Anh tương ứng trong file i18n). Không cho ẩn đi.
- Nội dung AI hiển thị dạng **text thuần**. Nếu cần Markdown thì phải qua sanitizer, không dùng `dangerouslySetInnerHTML` với dữ liệu chưa làm sạch.
- Nhận định tham khảo (tích cực / trung lập / tiêu cực) hiện bằng chữ kèm ký hiệu, tô màu ý đồ (`tone-good` / `text-muted` / `tone-bad`, mục A3), **không** dùng màu giá xanh/đỏ, để không trông giống tín hiệu mua/bán. Mục Kết luận của admin giữ màu chữ thường.
- Không dùng SplitText hay hiệu ứng gõ chữ giả cho nội dung AI; stream thật qua SSE thì hiện dần theo dữ liệu nhận được.
- Hiện thời điểm sinh nhận định và nguồn số liệu dưới mỗi khối.

### B11. Quy tắc chuyển động

1. Mọi animation phải kiểm tra `prefersReducedMotion()`. Khi tắt chuyển động, giao diện vẫn hiển thị đầy đủ và dùng được.
2. Chỉ animate `opacity` và `transform` (cùng `height` cho accordion; `background-color` cho price flash). Xong thì `clearProps`.
3. Không có animation lặp vô hạn hay nền chuyển động. UI: 0.25–0.45s. Landing: tối đa khoảng 1.2s. Video nền ở hero của landing đã bỏ ngày 18/12/2026.
4. Không animate form, thông báo lỗi hay vùng `aria-live`. Không animate số liệu trong bảng ngoài price flash.
5. SplitText chỉ dùng cho tiêu đề tĩnh, không dùng cho nội dung do người dùng hoặc AI viết.
6. Dùng `useGSAP` (có `scope` hoặc `dependencies`) thay cho `useEffect`, để GSAP tự dọn khi component unmount.
7. Easing chuẩn: `expo.out` khi xuất hiện, `power3.in` khi rời đi, `back.out(1.3–1.6)` cho menu.

### B12. Quy tắc chung khác

- Không dùng nhãn dạng viên thuốc (`rounded-full`) để gắn nhãn section hay card. Nút, tab, avatar, icon tròn thì được.
- Không hard-code text hiển thị: mọi chữ qua key `next-intl` (VD `t('priceBoard.columns.ceiling')`), theo namespace của feature.
- Font tự host, không có link CDN font.
- Mọi điều khiển có tên truy cập được (`aria-label` cho nút chỉ có icon). Bảng điện điều hướng được bằng bàn phím.
- Bố cục di động: bảng cuộn ngang (`ScrollTable`, cuộn được bằng bàn phím) giữ cột mã dính bên trái; chi tiết mã xếp dọc (biểu đồ trên, tab dưới).
- **Bố cục trong cột nội dung đi theo bề rộng khung chứa** (`@container`, `@min-[..]:`), không theo bề rộng màn hình: thanh bên chiếm 240px nên ở 768px cột nội dung chỉ còn khoảng 480px, ở 1024px khoảng 736px. Trang chia hai cột bắt đầu từ `xl`. Hẹp thì bớt cột phụ hoặc xếp chồng, không để hai số dính nhau hay số bị cắt.
- **Ô chọn**: luôn dùng `Select` (`shared/components/ui/select.tsx`), không dùng `<select>` trần. Mũi tên xoay 180° khi danh sách mở, bằng CSS `:open`; trình duyệt chưa hỗ trợ thì chỉ mất hiệu ứng xoay. Mọi nút mở menu hoặc mở rộng khác cũng đổi chiều mũi tên theo trạng thái.
- **Công tắc** (`Segmented`, `RangeTabs`, ngôn ngữ VI/EN): đoạn đang chọn là ô nổi `raised` trên nền `fill`, không tô màu đậm.
- **Lỗi tải dữ liệu**: lần tải đầu thất bại thì hiện `LoadError` (kèm nút Thử lại, `shared/components/data/load-error.tsx`), không hiện trạng thái trống hay số 0; chỉ nói "chưa có" khi máy chủ đã trả lời. Đang có dữ liệu cũ thì giữ nguyên trên màn hình. Lấy lỗi qua `useLoadError` để không nháy khung chờ mỗi lần tự tải lại. Chữ báo lỗi viết cho người dùng, không nhắc tên biến cấu hình hay tiến trình của hệ thống.
- **Xác nhận xoá**: xoá thứ khó làm lại thì hỏi hai bước ngay tại chỗ bằng `ConfirmDelete` (nút đổi thành "Xóa hẳn" và "Hủy", `Escape` là hủy). Hủy hoặc xoá lỗi thì con trỏ về nút xoá; xoá xong thì về dòng bên cạnh hoặc form. Bỏ một mã khỏi danh sách theo dõi không cần hỏi.
- **Lỗi trong form**: báo riêng dưới từng ô sai (`Input invalid`, `FieldError`, nối bằng `aria-describedby`), con trỏ vào ô sai đầu tiên, sửa ô nào thì lỗi ô đó mất. Lỗi từ máy chủ hiện một dòng chung `role="alert"`.
- **Trang 404 và trang lỗi**: tiêu đề ngắn, một câu, liên kết về Tổng quan (404 thêm bảng giá, trang lỗi thêm Thử lại); không hình minh hoạ. 404 nằm trong khung có thanh bên.
- **Bỏ qua điều hướng**: phần tử đầu tiên nhận con trỏ bàn phím ở các trang có thanh bên là liên kết "Tới nội dung chính", trỏ tới `<main id="main">`.
- **Bảng có nút thao tác**: khung bảng đủ rộng để hiện hết các cột thì cột nút dính bên phải; hẹp hơn thì nút nằm trong phần chi tiết mở ra, phần này rộng bằng khung nhìn và không cuộn ngang theo bảng.

### B13. Checklist hoàn thành

- [ ] Đã chốt các mục **(đề xuất)**: font, mã màu (cả hai theme)
- [ ] Token trong `globals.css` khớp với bảng A3; tương phản chữ số ≥ 4.5:1
- [ ] Màu giá chỉ dùng cho dữ liệu giá và lãi/lỗ; luôn kèm dấu hoặc mũi tên
- [ ] Lenis chỉ chạy ở landing; bảng điện, chi tiết mã, nhật ký, admin cuộn bằng trình duyệt
- [ ] Price flash không gây layout shift, tắt khi giảm chuyển động
- [ ] Mọi khối AI có `AiDisclaimer`; nội dung AI render dạng text hoặc đã qua sanitizer
- [ ] Bật "giảm chuyển động" trong hệ điều hành: không còn gì chuyển động, nội dung vẫn hiện đủ
- [ ] `typecheck`, `test`, `build` đều qua; đã kiểm tra hiệu ứng trên trình duyệt thật
- [ ] Font tự host, không có CDN font; icon thống nhất một bộ

### B14. Thuật ngữ

- Trang `/glossary` (`features/glossary/`): mọi khái niệm theo nhóm, có ô tìm bỏ qua dấu; mỗi mục có `id` riêng nên mở được bằng `/glossary#rsi`, mục được mở có viền nổi bật.
- Trong các trang khác, thuật ngữ dùng `Term` (`shared/components/ui/term.tsx`): chữ gạch chân chấm, là **liên kết** tới mục đó, mở ở một tab riêng dùng lại (`target="glossary"`) để không mất form đang điền hay câu trả lời AI. Không dùng thẻ nổi. Không lồng `Term` trong nút hay link.
- Nội dung nằm ở namespace `glossary` trong `vi.json` và `en.json`, mỗi khái niệm một key; thêm key thì thêm vào `features/glossary/groups.ts`. Định nghĩa mô tả đúng cách hệ thống tính (đổi công thức ở backend thì sửa theo) và **không** kèm gợi ý mua/bán (BUSINESS.md §4).
