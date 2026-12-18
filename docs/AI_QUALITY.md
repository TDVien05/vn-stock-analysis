# Chất lượng phân tích AI: giảm bịa, tăng độ chi tiết

> Kế hoạch cải thiện các nội dung AI: phân tích theo phong cách (`insight`), tóm tắt tin (`news`), nhận xét nhật ký (`journal`). Mỗi lần làm, chọn **một** hạng mục, đọc mục "Cách làm", làm xong thì đánh dấu `[x]`, ghi ngày và kết quả đo vào **Nhật ký**.
>
> Mục chưa đánh dấu `[x]` là chưa chốt (CLAUDE.md): hỏi lại trước khi xây tiếp trên nó.

> **15/12/2026: tính năng BCTC đã gỡ** (feature `financial`, extractor). `insight` chỉ còn dùng chỉ báo kỹ thuật. Q12 đã bỏ; các phần về BCTC trong Q1-Q11 và trong Nhật ký không còn áp dụng, cần rà lại trước khi làm hạng mục đó.

## 0. Nguyên tắc không đổi

Mọi hạng mục dưới đây phải giữ:

- Không khuyến nghị mua/bán/giữ, không giá mục tiêu, không giá vào/ra lệnh (BUSINESS.md §4). **Ngoại lệ (chốt 14/12/2026)**: mục Kết luận của `insight` cho tài khoản admin được nói *Nên mua / Chưa nên mua / Không đủ dữ liệu để kết luận*, bắt buộc dẫn chứng từ facts (`insight/domain/verdict.go`). Giá mục tiêu, giá vào/ra, cắt lỗ, tỷ lệ ký quỹ vẫn cấm với mọi tài khoản. Lớp chặn `insight/domain/guard.go` vẫn chạy sau mọi bước mới (`ContainsAdvice` cho người dùng thường, `ContainsTradePrice` cho admin).
- Không có dẫn chứng thì không kết luận: mọi bước mới phải giữ được quy tắc này cho mục Kết luận của admin.
- Số liệu đưa cho model chỉ lấy từ DB (nến ngày trong Redis) hoặc từ nội dung bài đã lưu (tin tức). Model chỉ diễn giải.
- Model chỉ lấy từ env. Model mới (VD verifier) thì thêm biến env mới, không hard-code.
- FE luôn có `AiDisclaimer`. Nội dung AI render dạng text, không render HTML.
- Đổi prompt thì tăng `PromptVersion`; cache key đã chứa version nên không cần xoá cache.
- Không log prompt hay câu trả lời đầy đủ; chỉ log token, chi phí, mã luật, số ý bị loại.

## 1. Hiện trạng (14/12/2026)

| Feature | Model (env) | Đầu vào model | Kiểm tra sau khi model trả lời | Prompt | Chi phí đo được |
|---|---|---|---|---|---|
| `insight` (phân tích phong cách) | `LLM_MODEL_CHAT` | Chỉ báo kỹ thuật do code tính | Mọi tài khoản: kiểm số cả bài (P4). Người dùng thường: lớp chặn khuyến nghị, hỏi lại 1 lần. Admin: lớp chặn giá + kiểm số trong mục Kết luận (xem dưới) | `insight-v9` (`insight/application/prompts.go`) | 0,0029 USD (Haiku 5.5, FPT, v4); 0,031 USD (Sonnet 5.5, TCB, v7) |
| `news` (tóm tắt tin) | `LLM_MODEL_CHAT` | 5 bài đầu danh sách đã xếp hạng (nội dung TinyFetch hoặc snippet) | Lớp chặn khuyến nghị (bỏ `[n]` trước khi kiểm tra) | `news-v2` (`news/application/prompts.go`) | 0,0025 USD (1 bản) |
| `journal` (nhận xét nhật ký) | `LLM_MODEL_CHAT` | Tỷ lệ %, ngày, tag, cảm xúc, ghi chú | Lớp chặn khuyến nghị | `journal-v1` | chưa đo |

**Đã làm từ 13/12 (ảnh hưởng tới khảo sát chất lượng)**
- **Kết luận cho admin** (`insight-v4`): mục cuối "Kết luận", dòng đầu là một trong 3 nhãn cố định. `domain.CheckEvidence` đối chiếu mọi số trong mục Kết luận với facts (cho phép làm tròn theo số chữ số thập phân đã viết, bỏ dấu âm, bỏ năm và số dính chữ như `RSI14`), cần ít nhất 2 số khớp. Sai thì hỏi lại một lần nêu số sai; vẫn sai thì thay Kết luận bằng "Không đủ dữ liệu để kết luận". Đây là **phiên bản đầu của Q3**, nhưng mới chỉ cho mục Kết luận và chỉ ở chế độ admin. Lần chạy thật đầu tiên (FPT, dài hạn): đúng ngay lần 1, 10/10 số khớp, kết luận "Chưa nên mua".
- **Tin tức có thêm nguồn DNSE và xếp hạng theo tác động** (`news/domain/rank.go`): thêm một lượt tìm riêng trên `NEWS_DEDICATED_DOMAINS` (mặc định `dnse.com.vn`), rồi chấm điểm theo từ khoá (mã/tên công ty trong tiêu đề, sự kiện doanh nghiệp, dòng tiền; trừ điểm bài tổng hợp phiên). Tóm tắt AI đọc 5 bài đầu nên **đầu vào của `news` đã đổi**: cần đo lại khi có bộ eval.
- **Dọn dữ liệu tin**: nội dung bài (`news_articles.content`) bị xoá sau `NEWS_CONTENT_RETENTION` (7 ngày), bài sau 90 ngày, tóm tắt sau 365 ngày. Ảnh hưởng Q5 (lưu bản phân tích để xem lại) và Q10 (RAG cần nội dung bài).

**Lỗ hổng chính còn lại**
- Phần thân bài phân tích (ngoài mục Kết luận) và tóm tắt tin chưa được kiểm số: model có thể chép sai số, tự tính sai phần trăm hoặc nói nhận định không có trong dữ liệu.
- **Trích xuất BCTC chưa được đo**: đây là đầu vào của mọi phân tích, sai ở đây thì kiểm số phía sau vẫn "khớp" với số sai. Từ 14/12 đã có kiểm tra số học tự động (xem Q12) nhưng chưa có số đo độ chính xác.
- **Thiếu dữ liệu để đo**: mới có 1 BCTC đã duyệt (FPT FY2025, hợp nhất). Bộ eval (Q4) cần nhiều mã, nhiều kỳ. Ngân hàng, chứng khoán, bảo hiểm phi nhân thọ đã có đường đọc (14/12/2026). Chạy thử `bctc-extract-v4` với `anthropic/claude-sonnet-5.5`, 20 trang đầu: ACB Q3/2026 mọi phép cộng khớp (0,19 USD); VNDirect 2025 mọi phép cộng khớp (0,20 USD); Bảo Minh Q3/2026 lần đầu trả về rỗng (bị chặn là `llm_invalid_output`, 0,13 USD), lần hai đọc đủ (0,19 USD), hai dòng đỏ là do chính báo cáo (một tổng lệch 267 đồng, cổ tức in thiếu dấu ngoặc). Mới đối chiếu với trang in ở ba trang của ACB và các dòng bị báo đỏ của Bảo Minh, chưa soát từng ô; mỗi loại mới có một mã. Bảo Minh in B02/B03 đến trang 18, VNDirect đến trang 17: nhiều hơn mức cắt 15 trang đang đặt.
- Một model chat (`LLM_MODEL_CHAT`) dùng chung cho 4 việc có yêu cầu khác nhau (Q13).

## 2. Lộ trình

| Giai đoạn | Hạng mục | Tác động | Chi phí |
|---|---|---|---|
| 0 | Nạp dữ liệu (mục 2.1) | Có dữ liệu đúng để đo; đầu vào của mọi phân tích chính xác hơn | Thời gian duyệt BCTC; 1-2 USD so model |
| 1 | Q1, Q2, Q3 | Giảm mạnh sai số, FE hiện được nguồn từng ý | Thấp |
| 2 | Q4, Q5, Q13 | Đo được hiệu quả, đổi model an toàn | Thấp |
| 3 | Q6, Q7 | Phân tích chi tiết hơn rõ rệt | Token tăng 2-3 lần (có cache) |
| 4 | Q8, Q9, Q10 | Sâu hơn, bắt được suy diễn sai | Thêm dữ liệu, thêm một lời gọi model |
| Bất kỳ | Q11, Q14 | Chỉnh nhỏ | Rất thấp |

> **Từ 18/12/2026**: làm mục 2b (P1-P8) trước. Thứ tự dưới đây viết khi còn BCTC; bỏ 2.1 và Q12.

Thứ tự đề xuất cũ: **2.1 → Q12 → Q4 (baseline) → Q3 → Q13**, rồi mới tới Q1/Q2. Lý do: chưa có dữ liệu và số đo thì không biết thay đổi nào có ích; Q3 đã có sẵn nền (`CheckEvidence`) nên mở rộng rẻ.

### 2.1 Dữ liệu cần có trước khi đo

Theo hướng dẫn chọn file đã thống nhất (chỉ báo cáo **hợp nhất**, công ty không có công ty con thì riêng lẻ; không nạp báo cáo công ty mẹ, không nạp bán niên soát xét vì hệ thống chỉ có Q1-Q4 và FY; nạp từ cũ đến mới để có kiểm tra biến động):

- [ ] Mỗi mã: FY 2023, FY 2024, FY 2025 (kiểm toán) và Q1, Q2, Q3 năm 2026.
- [ ] Ít nhất 5 mã khác ngành, không phải ngân hàng/chứng khoán/bảo hiểm. Gợi ý: FPT (đã có FY2025), HPG, VNM, PNJ, một mã đang lỗ, một mã ít dữ liệu giá.
- [ ] Khi duyệt báo cáo quý: kiểm tra kết quả kinh doanh lấy **cột quý này**, không phải lũy kế (đến khi Q12 xong).
- [ ] Ghi lại cho mỗi bản: số dòng admin phải sửa. Đây là số đo đầu tiên của chất lượng trích xuất (Q12).

---

## 2b. Việc cần làm cho tab Phân tích (rà soát 18/12/2026)

> Kết quả rà soát code, dữ liệu thật trong Redis và một nhận định thật (TCB, `insight-v7`). Làm lần lượt **P1 → P8**; P1-P3 trước vì ảnh hưởng thẳng đến độ tin của mục Kết luận. Phần này ưu tiên hơn lộ trình Q ở trên. Đây là đề xuất, người dùng chưa duyệt từng mục: khi được giao làm mục nào thì mục đó coi như đã duyệt, trừ chỗ ghi "Hỏi trước".
>
> Ràng buộc chung: mục 0 ở trên. Sửa prompt hoặc facts thì tăng `PromptVersion`. Không gọi model thật (tốn tiền) khi chưa hỏi người dùng. Phân công model theo AGENTS.md.

### [x] P1. Giá cũ không được báo (xong 19/12/2026)

**Kết quả**: `insight/domain/freshness.go` (`AssessData`) trả `in_progress | closed | stale | no_new_trades | unknown`, có ở API (`data`), facts (`dataStatus`), khoá cache và dòng cảnh báo trên FE. Mốc phiên gần nhất lấy từ nến ngày VN-Index, vì lịch DNSE chỉ liệt kê ngày từ hôm nay trở đi. Thử trên dữ liệu thật: TCB (16/12) và BID (11/12) báo `stale`, 25 giây sau worker đã lấy đủ 272 phiên và chuyển thành `closed`. Phần mô tả dưới đây là hiện trạng trước khi sửa.

**Vấn đề**
- 15/22 mã trong Redis có nến cuối từ 9 đến 16/12 (kiểm tra ngày 18/12). Chỉ `StockQuery` (`market/application/stock_query.go`, hàm `touch`) yêu cầu worker theo dõi lại mã. Trang `/analysis` gọi `/insight/{mã}` và `/market/ohlc`, cả hai không gọi `touch`, nên mã hết hạn theo dõi (`MARKET_DYNAMIC_TTL`) vẫn được phân tích trên nến cũ.
- Nhận định TCB tạo ngày 18/12 dùng nến 16/12 nhưng viết "phiên này có thể chưa kết thúc": prompt luôn nói nến cuối có thể đang chạy.
- 15 mã này có tối đa 247 nến nên `Change250` là `nil` và bị bỏ khỏi facts. Model không được báo là thiếu, dù "thay đổi 250 phiên" là tiêu chí của phong cách dài hạn.

**Cách làm**
1. Mở `/analysis?symbol=` thì mã được `touch` như ở `/stocks/{mã}` (API vẫn chỉ đọc Redis, không gọi DNSE theo request). FE tải lại snapshot khi có nến mới.
2. Xác định trạng thái nến cuối theo lịch và pha giao dịch DNSE đã có (`/market/status`), qua port của `insight` và adapter trong bootstrap: `đang giao dịch | đã đóng | cũ`. Thiếu lịch thì ghi là không rõ, không đoán.
3. Đưa trạng thái này và danh sách chỉ số thiếu vào facts. Prompt chỉ được nói "phiên chưa kết thúc" khi facts ghi vậy.
4. API trả trạng thái; FE hiện cảnh báo khi dữ liệu cũ (i18n vi/en).

**Tiêu chí xong**: mở mã đã hết hạn theo dõi ở `/analysis` thì nến được cập nhật ở vòng lấy dữ liệu kế tiếp của worker; trong lúc chờ có cảnh báo ghi ngày dữ liệu. Có test: cuối tuần, ngày lễ, trong phiên, sau phiên, nến cũ, thiếu lịch. Mã ít giao dịch (nến cuối cũ vì không có khớp lệnh) không bị báo sai là lỗi hệ thống.

### [x] P2. Kiểm tra dẫn chứng của mục Kết luận quá lỏng (xong 19/12/2026)

**Kết quả**: `insight/domain/evidence.go` đối chiếu từng số với đúng chỉ báo, kỳ và hướng; độ dài kỳ và ngưỡng của app không tính là dẫn chứng. Kết luận TCB ngày 18/12 vẫn đạt. Giới hạn còn lại: không có từ chỉ hướng thì chấp nhận mọi dấu; số viết trước tên chỉ báo ("44.8 là RSI14") bị loại; làm Q2 thì bỏ được các giới hạn này.

**Vấn đề** (`insight/domain/verdict.go`: `CheckEvidence`, `factNumbers`): số được đối chiếu với **toàn bộ văn bản prompt**, gồm cả tên trường (`rsi14`, `sma200`) và câu mô tả tiêu chí ("120 and 250 bars"), rồi bỏ dấu. Đã thử với RSI 28.7, thay đổi 60 phiên -19.6, thay đổi 20 phiên -8.1:

| Câu trong Kết luận | Kết quả hiện tại | Kết quả đúng |
|---|---|---|
| "Giá giảm trong 20 phiên và 60 phiên gần đây." | 2 dẫn chứng, đạt | 0 dẫn chứng |
| "Giá tăng 19.6% trong 60 phiên." | 2 dẫn chứng, đạt | sai dấu, loại |
| "RSI là 8.1, rất thấp." | khớp | 8.1 là số của chỉ báo khác, loại |

**Cách làm**
1. Tập số hợp lệ lấy từ giá trị của `domain.Technical`, không lấy từ chuỗi prompt.
2. Độ dài kỳ (20, 60, 120, 250 phiên; SMA200; RSI14) được phép viết nhưng không tính là dẫn chứng.
3. Đối chiếu số với đúng chỉ báo và đúng dấu. "giảm 19.6%" khớp -19.6, "tăng 19.6%" thì không. Cách chắc nhất là Q2 (model trả mã fact cho từng ý); nếu chưa làm Q2 thì khớp theo tên chỉ báo trong cùng dòng.
4. Câu phủ định hoặc so sánh không nhận ra được hướng thì không loại oan: ghi rõ quy tắc trong test.

**Tiêu chí xong**: ba câu trên thành test và bị loại; mục Kết luận của nhận định TCB ngày 18/12 (các số 3.5%, 20.86, 21.51, 19.9, 25.7, 16.9, -13.1%, 0.69, 44.8, 0.031, 18%) vẫn đạt.

### [x] P3. Lớp chặn câu chữ vừa sót vừa chặn nhầm (xong 19/12/2026)

**Kết quả**: mọi câu dưới đây thành test trong `guard_test.go` và cho kết quả đúng. Câu trả lời bị chặn trả mã `advice_blocked` và có thông báo riêng (chỉ `insight`; `news`, `journal` giữ nguyên). Vẫn là so khớp câu chữ: cách viết mới có thể lọt hoặc bị chặn nhầm, gặp thì thêm vào bảng test.

**Vấn đề** (`insight/domain/guard.go`, thử bằng câu tự đặt, chưa thấy trong câu trả lời thật):
- Sót giá vào lệnh (cấm với mọi tài khoản): "Vùng hỗ trợ 43, mua vào khi về 44."
- Sót khuyến nghị (chỉ ảnh hưởng tài khoản thường): "nên nắm giữ", "nên chốt lời dần", "cơ hội mua hấp dẫn", "cân nhắc giải ngân", "nên tránh mua", "nên tích lũy", "should consider buying", "a good time to buy".
- Chặn nhầm, cả ở chế độ admin: "vùng bán quá mức (dưới 30)", "mức bán ròng 39.9% khối lượng", "áp lực giá bán tháo 20 phiên". Bị chặn hai lần thì trả `ErrAdvice`, người dùng thấy lỗi chung `llm_failed` sau hai lượt gọi trả tiền. Mã có RSI dưới 30 và khối lượng ròng âm (VCB ngày 18/12) dễ gặp nhất.

**Cách làm**
1. Đưa mọi câu trên vào test dạng bảng (`guard_test.go`), rồi sửa pattern. `news` và `journal` dùng chung lớp chặn này: chạy test của cả hai.
2. Nguyên tắc chung như "đặt mức cắt lỗ trước khi vào lệnh" vẫn phải qua.
3. Mã lỗi riêng cho trường hợp bị chặn, FE có thông báo riêng (vi/en), cập nhật `openapi.yaml`.

**Tiêu chí xong**: mọi câu ở trên cho kết quả đúng; test của `insight`, `news`, `journal` đều qua.

### [x] P4. Thân bài chưa được kiểm tra (xong 19/12/2026)

**Kết quả**: `domain.CheckBody` kiểm mọi số của bài cho mọi tài khoản; sai thì hỏi lại một lần, vẫn sai thì bỏ dòng hoặc câu đó và FE báo số ý đã bỏ. "Gần đỉnh hay gần đáy hơn" do code tính (`closerTo20Bar`, `closerTo60Bar`). Mới thử bằng câu trả lời giả, chưa đo bằng model thật. Không kiểm được nhận định không có số.

**Vấn đề**: chỉ mục Kết luận của admin được kiểm số. Nhận định TCB viết giá "sát vùng đáy 20 và 60 phiên hơn" so với đỉnh, trong khi ở vùng 20 phiên giá cách đỉnh 5,0% và cách đáy 5,6%.

**Cách làm**: dùng bộ đối chiếu của P2 cho mọi mục, cả tài khoản thường (xử lý ngưỡng như RSI 30/70 và cách viết số kiểu Việt, xem Q3). Các so sánh hay bị viết sai thì code tính sẵn thành fact (VD "gần đỉnh hay gần đáy hơn").

**Tiêu chí xong**: số sai trong thân bài bị hỏi lại một lần, vẫn sai thì bỏ dòng đó và FE báo có dòng bị bỏ.

### [x] P5. Thêm dữ liệu đầu vào (xong 19/12/2026)

Đều tính được từ nến ngày đã có trong Redis, không cần nguồn mới:
- [x] **Mức sụt giảm từ đỉnh** (lớn nhất và hiện tại, kèm số phiên của dữ liệu). `marginRule` yêu cầu dùng "drawdown figures" nhưng facts không có. Tham khảo giá đóng cửa 272 nến: FPT -53,2%, VCB -38,0%, HPG -25,3%.
- [x] **So với VN-Index**: chênh lệch thay đổi giá 20/60/120/250 phiên, căn theo ngày (`mkt:ohlc:INDEX:VNINDEX:1D`).
- [x] **Giá trị giao dịch bình quân 20 phiên** (tỷ đồng; giá là nghìn đồng nên nhân 1000). Là số gần đúng: khối lượng × giá đóng cửa.
- [x] **Hỗ trợ/kháng cự**: FE `trendlines` trong `shared/components/charts/indicators.ts`, backend `insight/domain/trendline.go`. Hai nơi phải cùng công thức. Chỉ nêu như dữ kiện, không thành giá vào/ra lệnh.

**Tiêu chí xong**: mỗi chỉ số có test với số tính tay, có ở bảng số liệu, API, facts và từ điển thuật ngữ (vi/en).

### [ ] P6. Code chấm tiêu chí, AI chỉ giải thích (nối với Q7)

**Vấn đề**: `criteria` trong `prompts.go` không có ngưỡng, nên model tự quyết thế nào là "đáp ứng một phần".

**Cách làm**: hàm thuần trong `insight/domain` trả `met | partial | not_met | no_data` cho từng tiêu chí của từng phong cách, như `Assess` trong `signal.go`. Đưa kết quả vào facts, prompt cấm chấm lại; FE hiện được bảng tiêu chí mà không cần gọi AI. **Hỏi trước**: trình người dùng bảng ngưỡng trước khi code, và cập nhật BUSINESS.md §4.

**Tiêu chí xong**: cùng dữ liệu luôn cho cùng mức chấm; thiếu dữ liệu thì luôn là `no_data`.

### [ ] P7. Số liệu lệch nhau trong phiên

**Vấn đề**: `cacheKey` chỉ theo ngày và số nến, giữ 6 giờ, nên trong phiên bảng số đổi còn nhận định giữ số cũ, và FE báo "chưa có phiên giao dịch mới". `VolumeRatio20` so khối lượng của phiên đang chạy với trung bình cả ngày nên trông thấp; khối lượng ròng 20 phiên cũng tính cả nến đang chạy.

**Cách làm** (cần trạng thái nến của P1): đơn giản nhất là tính chỉ báo và nhận định chỉ trên các phiên **đã đóng**. **Hỏi trước** vì bảng số sẽ không còn chạy theo giá trong phiên. FE ghi rõ nhận định dùng số liệu đến ngày nào.

**Tiêu chí xong**: nhận định và bảng số không bao giờ hiện hai bộ số khác nhau mà không ghi chú.

### [ ] P8. Dọn dẹp

- [ ] **Lưu nhận định**: `application/saved.go`, `domain/saved.go`, `SavedStore`, `ReadingID`, `MaxSaved` có code nhưng không có route, migration hay adapter. **Hỏi trước**: làm nốt (gộp với Q5) hay xoá.
- [ ] Các hạng mục Q1-Q11 còn nhắc BCTC: viết lại cho đúng phạm vi hiện tại.
- [ ] Làm Q4 (bộ eval): chưa có thì không biết đổi prompt tốt lên hay xấu đi.

---

## Giai đoạn 1: Kiểm chứng đầu ra

### [ ] Q1. Code tính sẵn mọi số suy ra, model không tự tính

**Mục tiêu**: model không phải làm phép tính nào; mọi số nó được phép viết đều có sẵn trong dữ liệu đầu vào.

**Phạm vi**: `insight`, `financial`.

**Cách làm**
1. Liệt kê các số model đang tự suy từ dữ liệu: tăng trưởng doanh thu/lợi nhuận so với cùng kỳ, CAGR 3 năm, thay đổi biên lợi nhuận giữa các kỳ (điểm %), số kỳ tăng/giảm liên tiếp, tỷ trọng (VD nợ ngắn hạn/tổng nợ), giá so với SMA (đã có), khoảng cách tới đỉnh/đáy (đã có).
2. Viết hàm thuần trong `insight/domain/` (VD `derived.go`) và `financial/domain/`, có test với số tính tay như `technical_test.go`.
3. Đưa kết quả vào `facts(...)` trong `insight/application/analysis.go` (và hàm tương ứng của `financial`).
4. Thêm vào prompt: *"Only use numbers present in the facts. Never compute a new number."*
5. Tăng `PromptVersion`.

**Tiêu chí xong**: một câu trả lời mẫu (FPT, HPG) không còn chứa số nào thiếu trong facts (kiểm tay, hoặc tự động khi đã có Q3).

### [ ] Q2. Câu trả lời dạng JSON, mỗi ý trỏ về mã fact

**Mục tiêu**: mỗi nhận định gắn với dữ liệu nó dựa vào; code loại được ý không có nguồn; FE hiện được nguồn.

**Phạm vi**: `insight` trước, rồi `financial`, `news`.

**Cách làm**
1. **Gắn mã cho từng fact** khi dựng đầu vào, dạng phẳng và ổn định:
   - BCTC: `fin.<chỉ tiêu>.<kỳ>`, VD `fin.netProfit.2025FY`, `ratio.roe.2025FY`, `growth.revenue.2025Q3`.
   - Kỹ thuật: `tech.rsi14`, `tech.vsSma200`, `tech.change60`.
   - Tin tức: `news.1`, `news.2`.
   Đưa cho model dạng bảng `mã | giá trị | đơn vị | kỳ`.
2. **JSON schema** cho câu trả lời (structured output, như phần trích xuất BCTC trong `financial/adapter/out/openrouter/client.go`):
   ```json
   {
     "sections": [
       {
         "heading": "Tăng trưởng",
         "points": [
           { "text": "Lợi nhuận sau thuế 2025 tăng 16,8% so với 2024.",
             "facts": ["growth.netProfit.2025FY"],
             "status": "met" }
         ]
       }
     ],
     "missingData": ["Chưa có BCTC quý 4/2025"]
   }
   ```
   `status` thuộc `met | partial | not_met | no_data | info`.
3. Thêm `CompleteJSON(ctx, system, user, schema)` cho port `Chat` của từng feature; adapter dùng `response_format: json_schema`. Model không hỗ trợ structured output thì trả lỗi rõ ràng: kiểm tra trong `Configured()` hoặc ghi chú trong `.env.example`.
4. **Kiểm tra trong domain** (`insight/domain/claims.go`): loại ý có `facts` rỗng (trừ `status = info`) hoặc chứa mã không tồn tại; đếm số ý bị loại để log.
5. Ghép text từ JSON để chạy lớp chặn khuyến nghị như cũ.
6. **API/FE**: trả thêm `points[]` (giữ `text` một thời gian để tương thích); FE hiện nhãn trạng thái, di chuột vào ý thì xem số gốc. Cập nhật `api/openapi.yaml`, i18n vi/en.

**Tiêu chí xong**: 0 ý có mã fact không tồn tại trên bộ eval; FE hiện nguồn cho từng ý.

### [ ] Q3. Kiểm tra từng con số trong câu trả lời

**Mục tiêu**: bắt được số chép sai hoặc tự bịa, loại sai số phổ biến nhất trong phân tích tài chính.

**Phạm vi**: cả ba feature (cần Q2 để biết ý nào trích fact nào; trước khi có Q2 thì đối chiếu với toàn bộ facts).

**Đã có (14/12/2026, siết lại 19/12/2026 ở P2)**: `insight/domain/evidence.go` (`CheckEvidence`) kiểm số trong mục Kết luận của admin, đối chiếu với đúng chỉ báo, kỳ và hướng. Mở rộng từ đây thay vì viết lại. Giới hạn hiện tại cần xử lý khi mở rộng:
- Chỉ hiểu dấu `.` là thập phân; `62.849` kiểu Việt (hàng nghìn) bị đọc thành 62,849. Mục Kết luận đang ép model viết số dạng dấu chấm thập phân, không phân cách nghìn; phần thân bài thì không, nên phải làm bước 1 bên dưới.
- Chưa hiểu đơn vị: "62849 tỷ" và "62.8 nghìn tỷ" là cùng một số.
- Số nhỏ không có trong facts (ngưỡng RSI 70, "2 kỳ") bị coi là bịa; đang xử lý bằng prompt ("không viết ngưỡng"), cần quy tắc rõ ràng cho thân bài.

**Cách làm**
1. Hàm `domain.ExtractNumbers(text)`: nhận dạng số kiểu Việt và Anh (`1.886`, `16,8%`, `45.000 đồng`, `1,886.5`, `30.000 tỷ`), trả về giá trị và đơn vị (`%`, tỷ đồng, nghìn đồng, lần). Phải phân biệt dấu `.`/`,` theo locale của câu trả lời. Test kỹ cả hai locale.
2. Hàm `domain.VerifyNumbers(point, facts)`: mỗi số phải khớp một fact mà ý đó trích, sai lệch cho phép do làm tròn (VD ±0,5 đơn vị của chữ số cuối). Bỏ qua năm (`2025`), số kỳ (`Q3`), số thứ tự trích dẫn.
3. Có ý sai thì hỏi lại model **một lần**, liệt kê đúng câu sai và số đúng. Vẫn sai thì bỏ ý đó; FE hiện dòng *"Một số ý đã bị loại vì không khớp dữ liệu"* (thêm key i18n).
4. Log: số ý kiểm tra, số ý sai, số ý bị loại; không log nội dung.

**Tiêu chí xong**: tỷ lệ số khớp ≥ 99% trên bộ eval; có test cho các cách viết số thường gặp.

---

## Giai đoạn 2: Đo lường

### [ ] Q4. Bộ eval cố định

**Mục tiêu**: mỗi lần đổi prompt hoặc model đều biết chất lượng tốt lên hay xấu đi.

**Cách làm**
1. Chọn 20-30 ca (cần mục 2.1 trước): mã có đủ BCTC đã duyệt và giá (nhiều ngành, có mã lỗ, có mã thiếu dữ liệu) × phong cách (dài hạn, chu kỳ, lướt sóng, có/không ký quỹ). Với tin tức: lưu sẵn một bộ bài cố định để không phụ thuộc kết quả tìm kiếm mỗi ngày.
2. Đóng băng đầu vào (facts JSON) vào `backend/testdata/eval/` để chạy lặp lại được.
3. Lệnh `cmd/ai-eval` (cùng image backend, đọc model từ env): chạy từng ca, tính chỉ số rồi in bảng và ghi file kết quả theo `PromptVersion` + model.
4. Chỉ số:
   - **Number fidelity**: % số khớp facts (Q3).
   - **Citation validity**: % ý có mã fact hợp lệ (Q2).
   - **Guard trip rate**: % câu trả lời bị lớp chặn bắt ở lần đầu.
   - **Unsupported claims**: số ý verifier gắn cờ (khi có Q9).
   - **Coverage**: % tiêu chí của phong cách có nhận định (không tính `no_data`).
   - **Verdict** (chỉ chế độ admin): tỷ lệ bị thay bằng "Không đủ dữ liệu" do sai dẫn chứng, tỷ lệ phải hỏi lại, phân bố 3 nhãn; với ca thiếu dữ liệu thì nhãn phải là "Không đủ dữ liệu để kết luận".
   - **Extraction accuracy** (Q12): % dòng BCTC trích đúng so với bản admin đã duyệt.
   - Token và chi phí trung bình mỗi ca.
5. Không chạy trong `go test ./...` (tốn tiền); chạy tay trước khi đổi prompt hoặc model.

6. Mỗi ca `insight` chạy cả hai chế độ (người dùng thường và admin) vì prompt khác nhau.

**Tiêu chí xong**: có bảng số liệu cho prompt hiện tại (baseline) ghi trong Nhật ký.

### [ ] Q5. Lưu mọi bản phân tích và thu thập lỗi thật

**Mục tiêu**: xem lại được câu sai, biến lỗi thật thành ca eval.

**Cách làm**
1. `news_summaries` bị xoá sau `NEWS_SUMMARY_RETENTION` (365 ngày): bảng `ai_insights` nên có thời hạn giữ tương tự, cấu hình qua env.
2. Migration mới cho bảng `ai_insights` (đã có trong BE_ARCHITECTURE §7): feature, mã, phong cách/locale, model, prompt version, hash facts đầu vào, câu trả lời (JSON), kết quả kiểm chứng (số ý bị loại, luật guard), token, chi phí, thời điểm. `news_summaries` đã gần như vậy; giữ thống nhất cột.
3. Nút "Báo nội dung sai" ở FE (cần đăng nhập, rate limit) gửi `{insightId, lý do}`; admin xem danh sách báo lỗi.
4. Ca bị báo lỗi được thêm vào bộ eval (Q4).
5. Cập nhật BUSINESS.md nếu thêm nút báo lỗi (tính năng mới cho người dùng): cần duyệt trước.

**Tiêu chí xong**: mỗi câu trả lời AI có bản ghi; admin xem được các báo lỗi.

---

## Giai đoạn 3: Chi tiết hơn

### [ ] Q6. Phân tích nhiều bước

**Mục tiêu**: phân tích sâu hơn bằng nhiều câu hỏi hẹp thay vì một lời gọi viết cả bài.

**Phạm vi**: `insight`.

**Cách làm**
1. Các bước, mỗi bước một prompt ngắn và schema riêng (dùng Q2):
   - (a) Tăng trưởng và chất lượng lợi nhuận.
   - (b) Bảng cân đối, thanh khoản, dòng tiền.
   - (c) Kỹ thuật theo tiêu chí phong cách.
   - (d) Tin tức gần đây (lấy từ feature `news` qua port mới, adapter trong bootstrap; không import chéo feature).
   - (e) Tổng hợp: **chỉ** được dùng kết quả của (a)-(d), không thấy dữ liệu gốc.
2. (a)-(d) chạy song song (`errgroup`); một bước lỗi thì phần đó hiện "không phân tích được", không hỏng cả bài.
3. Q3 và lớp chặn khuyến nghị chạy trên kết quả từng bước và bài tổng hợp.
4. Cache từng bước riêng: đổi tin tức không làm mất cache phần BCTC.
5. Cân nhắc `readingWindow` (hiện 3 phút) và WriteTimeout.

**Tiêu chí xong**: coverage tăng, number fidelity không giảm so với baseline; thời gian trả lời không quá 1,5 lần hiện tại.

### [ ] Q7. Cho phép và yêu cầu nói "không đủ dữ liệu"

**Mục tiêu**: model không đoán để lấp chỗ trống.

**Cách làm**
1. Mỗi tiêu chí của phong cách (`insight/application/prompts.go`, biến `criteria`) bắt buộc có một ý trong JSON, `status = no_data` nếu thiếu.
2. Prompt nói rõ: trả `no_data` là đúng, đoán là sai.
3. Code tự kiểm tra: tiêu chí cần dữ liệu X (VD SMA200 cần ≥ 200 phiên) mà fact X là `null` thì ý đó bắt buộc `no_data`, nếu không thì loại.
4. FE hiện các tiêu chí `no_data` gom lại thành "Chưa đủ dữ liệu để đánh giá".

**Tiêu chí xong**: không còn nhận định cho tiêu chí thiếu dữ liệu trên bộ eval.

---

## Giai đoạn 4: Thêm dữ liệu và kiểm tra chéo

### [ ] Q8. Dữ liệu so sánh cùng ngành

**Mục tiêu**: có căn cứ để nói "cao/thấp so với ngành" thay vì model tự đánh giá.

**Cách làm**
1. Cần thông tin ngành của mã: kiểm tra danh mục DNSE có trường ngành không (`market/domain/stock.go` hiện chưa có). Nếu không có thì dừng lại hỏi nguồn dữ liệu ngành.
2. Code tính trung vị và phân vị của ROE, ROA, biên gộp, biên ròng, nợ/vốn, tăng trưởng trong ngành, chỉ từ BCTC **đã duyệt**, cùng kỳ. Ngành có dưới N mã (VD 5) thì không đưa vào.
3. Đưa thành fact: `peer.roe.median.2025FY`, `peer.roe.rank.2025FY` ("thứ 3/12").
4. Cache theo ngành và kỳ; duyệt BCTC mới thì xoá key của ngành đó.

**Tiêu chí xong**: phân tích có ý so sánh ngành trích fact `peer.*`; mã thuộc ngành ít dữ liệu hiện `no_data`.

### [ ] Q9. Bước kiểm duyệt bằng model thứ hai (verifier)

**Mục tiêu**: bắt các suy diễn không có số ("đang mất thị phần", "biên lợi nhuận chịu áp lực") mà Q3 không bắt được.

**Cách làm**
1. Env mới `LLM_MODEL_VERIFY` (rỗng thì bỏ qua bước này). Có thể dùng model rẻ.
2. Đầu vào: facts + danh sách ý (JSON từ Q2). Câu hỏi duy nhất: với mỗi ý, facts có ủng hộ không (`supported | unsupported | partially`), kèm lý do ngắn.
3. `unsupported` thì loại; `partially` thì hỏi lại model chính để viết lại ý đó (một lần).
4. Ghi số ý bị gắn cờ vào `ai_insights` và bộ eval.
5. Bật theo feature qua env (VD `INSIGHT_VERIFY=true`) để kiểm soát chi phí.

**Tiêu chí xong**: unsupported claims giảm trên bộ eval; chi phí tăng được đo và ghi trong Nhật ký.

### [ ] Q10. RAG từ thuyết minh BCTC và tin tức

**Mục tiêu**: trả lời được các câu "vì sao" (lợi nhuận giảm vì đâu) bằng trích dẫn tài liệu thật.

**Cách làm**
1. Bảng `documents` với `embedding vector(EMBEDDING_DIMENSIONS)` (BE_ARCHITECTURE §7). Nguồn: `news_articles.content` (đã có, nhưng chỉ được đọc khi có người bấm tóm tắt và **bị xoá sau `NEWS_CONTENT_RETENTION` = 7 ngày**: phải embed trước khi bị xoá, hoặc nới thời hạn), thuyết minh BCTC (cần trích thêm text từ PDF lúc extractor chạy).
2. Chia đoạn khoảng 500-800 từ, embed bằng `EMBEDDING_MODEL` (env), index HNSW `vector_cosine_ops`.
3. Lúc phân tích: tìm top-k đoạn theo mã + chủ đề của từng bước (Q6), đưa vào thành fact `doc.<id>` trong khối dữ liệu không tin cậy (như `<article>` của news).
4. Ý trích `doc.*` phải có đoạn trích nguyên văn ngắn; code kiểm tra đoạn trích có trong văn bản gốc.
5. Đổi số chiều embedding cần migration đổi cột và job re-embed (CLAUDE.md).

**Tiêu chí xong**: phân tích có ý giải thích nguyên nhân kèm trích dẫn kiểm tra được; không lộ nội dung bài ra API ngoài đoạn trích ngắn.

---

## Hạng mục thêm (14/12/2026)

### [ ] Q13. Model riêng cho từng việc

**Mục tiêu**: dùng model mạnh cho việc khó (kết luận mua của admin), model rẻ cho việc đơn giản (tóm tắt tin), thay vì một `LLM_MODEL_CHAT` cho tất cả.

**Cách làm**
1. Env tùy chọn theo feature, rỗng thì dùng `LLM_MODEL_CHAT`: VD `LLM_MODEL_INSIGHT`, `LLM_MODEL_NEWS`, `LLM_MODEL_JOURNAL`, `LLM_MODEL_FINANCIAL_ANALYSIS`. Không hard-code model (CLAUDE.md).
2. Dùng bộ eval (Q4) so `anthropic/claude-haiku-5.5` (hiện tại) với `anthropic/claude-sonnet-5.5` cho `insight` chế độ admin: tỷ lệ verdict bị thay do sai dẫn chứng, coverage, chi phí (ước tính 0,06 USD/lần với Sonnet so với 0,003 với Haiku).
3. Cập nhật `.env.example`, BE_ARCHITECTURE.

**Tiêu chí xong**: mỗi feature có model được chọn theo số đo, ghi trong Nhật ký.

### [ ] Q14. Đo xếp hạng tin theo tác động

**Mục tiêu**: biết `news/domain/rank.go` (theo từ khoá) đưa đúng tin quan trọng lên đầu đến đâu, vì 5 bài đầu là đầu vào của tóm tắt AI.

**Cách làm**
1. Lấy danh sách tin của 5-10 mã, tự gắn nhãn tay mỗi bài: tác động cao / vừa / thấp / không liên quan.
2. Chỉ số: trong 5 bài đầu có bao nhiêu bài cao hoặc vừa; có bài không liên quan nào lọt vào 5 bài đầu không.
3. Bổ sung hoặc bớt từ khoá theo lỗi thấy được, thêm thành test trong `rank_test.go`. Nếu từ khoá không đủ, cân nhắc cho model rẻ chấm tác động (thêm chi phí, cần duyệt).
4. Theo dõi số lượt TinyFish Search (mỗi mã giờ tốn 2 lượt vì có lượt riêng cho DNSE).

**Tiêu chí xong**: ≥ 4/5 bài đầu có tác động cao hoặc vừa trên bộ mã đã gắn nhãn.

---

## Chỉnh nhỏ (làm bất kỳ lúc nào)

### [ ] Q11. Cấu hình sinh và ngữ cảnh thời gian

- [ ] Env tùy chọn `LLM_TEMPERATURE` (VD `0.2`): chỉ gửi khi được đặt, vì một số model không nhận tham số này (xem ghi chú trong `openrouter/client.go`).
- [ ] Ghi rõ ngày của dữ liệu trong facts (`asOf` của BCTC, ngày nến cuối, ngày bài) và cấm model viết "hiện nay/hiện tại" mà không kèm ngày.
- [ ] Tin tức: kiểm tra mọi `[n]` trong câu trả lời nằm trong khoảng 1..số bài; ý không có trích dẫn thì loại.
- [ ] Tin tức: bỏ các trang tổng hợp/dữ liệu (`/du-lieu/`, `/{mã}.html`) khỏi danh sách trong `news/domain.Tidy`. (Từ 14/12, `Rank` đã đẩy bài không nêu mã xuống cuối nhưng chưa loại hẳn.)
- [ ] Theo dõi TinyFetch **Highlights** (đang beta): nếu được bật cho tài khoản, dùng để lấy đoạn trích nguyên văn trả lời đúng câu hỏi thay vì cắt 4000 ký tự đầu.

---

## Nhật ký

Mỗi lần xong một hạng mục, thêm một dòng. Số đo lấy từ bộ eval (Q4) nếu đã có.

| Ngày | Hạng mục | Prompt version | Model | Number fidelity | Citation validity | Guard trip | Chi phí TB/ca | Ghi chú |
|---|---|---|---|---|---|---|---|---|
| 13/12/2026 | (khởi tạo) | insight-v3, bctc-analysis-v1, news-v2 | theo env | chưa đo | chưa có | chưa đo | chưa đo | Tạo file kế hoạch |
| 14/12/2026 | Kết luận cho admin (một phần Q3) | insight-v4 | anthropic/claude-haiku-5.5 | 10/10 số trong Kết luận khớp (1 ca, FPT dài hạn) | chưa có | 0 (đúng ngay lần 1) | 0,0029 USD | Chưa phải số đo của bộ eval; chỉ là lần chạy thật đầu tiên |
| 14/12/2026 | Prompt báo cáo quý + kiểm tra số học BCTC (một phần Q12) | bctc-extract-v2 | openai/gpt-6-luna | FPT FY2025 đã duyệt: mọi kiểm tra đạt | chưa có | chưa đo | 0 (không gọi model) | Chưa trích xuất lại bằng v2; đo khi nạp báo cáo mới |
| 14/12/2026 | Hỗ trợ mẫu BCTC 2026 (TT99/TT43) | bctc-extract-v3 | openai/gpt-6-luna | PNJ Q2/2026 (v2): số đọc đúng ở các dòng đã đối chiếu, nhưng 5 mã dòng B02 bị đánh lại theo TT200 và 3 dòng chi phí bị thêm dấu âm | chưa có | chưa đo | 0,0153 USD | Lỗi kiểm tra còn lại đều do code chỉ biết TT200; đã sửa. Cần trích lại PNJ để đo v3 |
| 14/12/2026 | Siết sai số phép cộng dòng | bctc-extract-v3 | openai/gpt-6-luna | PNJ Q3/2026: mã dòng và dấu đúng, nhưng 5 ô B02 đọc sai chữ số (1 ô sai hẳn, 4 ô lệch 260 đến 900.000 đồng) | chưa có | chưa đo | 0,0146 USD | Ngưỡng 0,1% cũ để lọt 4 ô. Cần so model mạnh hơn (Q12 bước 3) |
| 18/12/2026 | Nhận định 5 nhóm do code tính đưa vào facts, thêm ADX/Bollinger/khối lượng ròng | insight-v7 | anthropic/claude-sonnet-5.5 | chưa đo | chưa có | 0 (1 ca) | 0,031 USD | Một lần chạy thật (TCB, lướt sóng, admin), đúng ngay lần 1; thân bài có một so sánh sai, xem P4 |
| 19/12/2026 | P1-P3: trạng thái nến cuối, kiểm dẫn chứng theo chỉ báo/kỳ/hướng, lớp chặn câu chữ | insight-v8 | (không gọi model) | chưa đo | chưa có | chưa đo | 0 | Chỉ kiểm bằng test và dữ liệu giá thật; chưa có nhận định thật nào với v8 |
| 14/12/2026 | Nguồn DNSE + xếp hạng tin (đổi đầu vào `news`) | news-v2 | theo env | chưa đo | chưa có | chưa đo | chưa đo | Đo theo Q14 |

## Khi hoàn thành một hạng mục

1. `go test ./...`, FE `typecheck`, `test`, `build` đều qua.
2. API đổi thì cập nhật `backend/api/openapi.yaml`; chữ hiển thị mới thì thêm cả `vi.json` và `en.json`.
3. Kiến trúc đổi thì cập nhật `docs/BE_ARCHITECTURE.md` / `docs/FE_ARCHITECTURE.md`; tính năng mới cho người dùng thì cập nhật `docs/BUSINESS.md` (cần duyệt trước).
4. Đánh dấu `[x]` hạng mục ở file này và ghi một dòng vào Nhật ký.
