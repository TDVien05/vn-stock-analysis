# Nghiệp vụ: Web phân tích chứng khoán

> Tài liệu này liệt kê những gì người dùng có thể làm trên hệ thống. Viết ngắn gọn, dễ hiểu, sẽ chỉnh sửa dần.

## 1. Tài khoản
- Đăng ký, đăng nhập (email/mật khẩu hoặc Google). *(Google chưa làm.)*
- Quên mật khẩu (gửi liên kết dùng một lần qua email, hiệu lực 30 phút), đổi mật khẩu. Đổi hay đặt lại mật khẩu thì mọi thiết bị khác bị đăng xuất.
- Cập nhật thông tin cá nhân.
- Khách chưa đăng nhập vẫn xem được bảng điện và thông tin cơ bản.

## 2. Bảng điện (Price board)
- Xem giá các mã cổ phiếu theo thời gian thực: giá trần, sàn, tham chiếu, giá khớp, khối lượng, % tăng/giảm.
- Lọc theo sàn: HOSE, HNX, UPCOM; theo nhóm: VN30, HNX30, theo ngành.
- Màu sắc quen thuộc: xanh tăng, đỏ giảm, vàng tham chiếu, tím trần, xanh lam sàn.
- Sắp xếp theo giá, khối lượng, % thay đổi.
- Tìm nhanh một mã theo tên hoặc mã (VD: `FPT`, `Vinamilk`).
- Xem chỉ số thị trường: VN-Index, HNX-Index, UPCOM-Index.

## 3. Xem chi tiết một mã
Khi bấm vào một mã, người dùng xem được:
- **Tổng quan doanh nghiệp**: tên, ngành, vốn hóa, ban lãnh đạo, cổ đông lớn. *(DNSE chỉ có tên, sàn, rổ chỉ số, ngày niêm yết. Ngành, số cổ phiếu lưu hành, ban lãnh đạo, cổ đông lớn do admin nhập từ file CSV theo mẫu ở `/admin/company` (quyết định C9, 21/12/2026); vốn hóa = số cổ phiếu lưu hành × giá khớp hiện tại.)*
- **Biểu đồ giá**: nến, đường, theo ngày/tuần/tháng/năm, có các chỉ báo kỹ thuật cơ bản (MA, RSI, MACD, Bollinger).
- **Vẽ trên biểu đồ nến** (chủ dự án yêu cầu 26/12/2026): ở trang mã và tab Phân tích, người dùng tự vẽ đường xu hướng, mức giá, kênh song song, vùng chữ nhật và Fibonacci thoái lui; chọn, kéo, sửa điểm và xoá được. Hình là ghi chú của riêng người dùng, hệ thống không diễn giải và không đưa cho AI. Hình lưu trong trình duyệt theo tài khoản và mã, chưa đồng bộ giữa các máy. Ảnh biểu đồ kèm nhận định đã lưu chụp cả hình vẽ đang hiện.
- **Tin tức & sự kiện**: tin liên quan, lịch chia cổ tức, đại hội cổ đông (các sự kiện sắp tới do DNSE công bố, không có sự kiện đã qua). Tin liên quan lấy từ tìm kiếm trên các trang tin tài chính và trang tin của DNSE trong 30 ngày gần nhất, ưu tiên tin có thể tác động đến giá cổ phiếu của mã (kết quả kinh doanh, cổ tức, tăng vốn, giao dịch cổ đông lớn, nhân sự, hợp đồng, pháp lý; sau đó là dòng tiền khối ngoại, thanh khoản), chỉ hiện tiêu đề, đoạn trích và link tới bài gốc; cần đăng nhập để xem (mỗi lần tìm mới tốn lượt của dịch vụ tìm kiếm). Có thể bấm để AI tóm tắt các bài chính, kèm trích dẫn nguồn (đã chốt ngày 13/12/2026).
- **Thuật ngữ**: trang `/glossary` (mục *Thuật ngữ* ở thanh bên, không cần đăng nhập) giải thích mọi thuật ngữ, khái niệm dùng trong hệ thống, chia theo nhóm, có ô tìm, kèm công thức nếu có. Thuật ngữ gạch chân chấm ở các trang là liên kết tới đúng mục đó, không hiện thẻ nổi (chủ dự án đổi ngày 26/12/2026).

## 4. Gợi ý từ AI
- Chỉ ra điểm mạnh, điểm yếu, rủi ro đáng chú ý.
- Đưa ra nhận định tham khảo (tích cực / trung lập / tiêu cực) kèm lý do.
- Hỏi đáp với AI về một mã cụ thể (VD: "Xu hướng của FPT đang thế nào?"), ở tab Phân tích, cần đăng nhập. Câu trả lời chỉ dựa trên chỉ báo tính từ giá và khối lượng của mã đó; hỏi về tin tức, mã khác, dự báo thì trả lời là không có dữ liệu; hỏi có nên mua/bán thì không khuyên, với mọi tài khoản. Mỗi câu hỏi độc lập, không lưu lại.
- Tóm tắt tin tức mới nhất liên quan đến mã.
- **Phân tích theo phong cách đầu tư** (tab Phân tích): người dùng chọn mã, phong cách (dài hạn, theo chu kỳ, lướt sóng) và có dùng ký quỹ hay không. Hệ thống tính chỉ báo kỹ thuật từ giá ngày và nêu nhận định tham khảo (tích cực / trung lập / tiêu cực) kèm lý do cho từng nhóm: xu hướng, động lượng, khối lượng, vị trí giá (độ biến động chỉ mô tả, không có hướng), cùng với mức sụt giảm từ đỉnh, so sánh với VN-Index, giá trị giao dịch và đường hỗ trợ/kháng cự, rồi AI đánh giá dữ liệu **đáp ứng tiêu chí của phong cách đó đến đâu**, điểm mạnh, rủi ro, điều cần theo dõi và nguyên tắc quản trị rủi ro chung. Nếu giá chưa phải mới nhất hoặc phiên chưa kết thúc, màn hình ghi rõ và hệ thống tự lấy giá mới. Mọi con số trong bài được đối chiếu với dữ liệu: sai thì hỏi lại một lần, vẫn sai thì bỏ ý đó và báo số ý đã bỏ. Với người dùng thường: **không** nói có nên mua/bán. **Riêng tài khoản admin** (app do một mình chủ dự án dùng; chốt ngày 14/12/2026): cuối nhận định có mục **Kết luận** là *Nên mua*, *Chưa nên mua* hoặc *Không đủ dữ liệu để kết luận*, kèm lý do; mỗi lý do dẫn số liệu có trong dữ liệu đầu vào, tối thiểu 2 số, có nêu điểm ngược chiều. Số trong Kết luận không khớp dữ liệu thì hỏi lại một lần, vẫn không khớp thì thay bằng *Không đủ dữ liệu để kết luận*: không có dẫn chứng thì không kết luận. Với mọi tài khoản: không đưa giá mục tiêu, giá vào/ra lệnh, mức cắt lỗ hay tỷ lệ ký quỹ. Nếu sau này mở cho người khác dùng thì phải xem lại, vì tư vấn đầu tư chứng khoán cho người khác là hoạt động cần giấy phép.
- **Nhận định được lưu tự động** (chủ dự án chốt): mỗi lần bấm Phân tích, kết quả được lưu cho người đó cùng ảnh chụp biểu đồ giá đang hiện lúc bấm (lưu trong MinIO). Giữ tối đa **50** nhận định gần nhất của mỗi người, bản cũ hơn bị xoá cùng ảnh. Chỉ chủ nhận định xem được (kể cả mục Kết luận của admin); người dùng xem lại từng bản ở mục *Nhận định đã lưu* của mã, thấy văn bản, số liệu AI đã dùng, bảng tiêu chí lúc đó, ảnh biểu đồ và giờ chụp, và xoá được từng bản. Phân tích lại ra đúng bản cache thì không tạo thêm bản. Không chụp được ảnh thì vẫn lưu nhận định, chỉ thiếu ảnh.
- **Xếp loại tiêu chí bằng ngưỡng cố định** (bảng ngưỡng do chủ dự án duyệt, xem docs/BACKLOG.md mục C4): mỗi tiêu chí của phong cách được **code** xếp *đạt / đạt một phần / không đạt / thiếu dữ liệu*, AI chỉ giải thích bằng số và không được chấm lại hay nói ngược. Thiếu một đầu vào thì tiêu chí là *thiếu dữ liệu*. Tiêu chí chưa có ngưỡng (so với VN-Index, sụt giảm, khối lượng, đường hỗ trợ/kháng cự...) AI chỉ mô tả số, không chấm. Phong cách dài hạn gồm xu hướng dài hạn, thay đổi giá 120/250 phiên, biến động, thanh khoản; theo chu kỳ gồm xu hướng dài hạn, thay đổi giá 120/250 phiên, động lượng; lướt sóng gồm xu hướng ngắn hạn, động lượng, biến động, thanh khoản. Bảng xếp loại hiện ngay ở tab Phân tích, không cần gọi AI.

  | Tiêu chí | Đạt | Đạt một phần | Không đạt |
  |---|---|---|---|
  | Xu hướng dài hạn | giá và SMA50 cùng trên SMA200 | một trong hai | cả hai dưới SMA200 |
  | Thay đổi 120 và 250 phiên | cả hai dương | một dương | cả hai không dương |
  | Biến động (ATR14, % giá) | dưới 2,5% | 2,5% đến 4% | trên 4% |
  | Thanh khoản (giá trị bình quân 20 phiên) | từ 20 tỷ đồng | 5 đến 20 tỷ | dưới 5 tỷ |
  | Xu hướng ngắn hạn | giá trên SMA20, SMA20 trên SMA50, ADX từ 20 | một hoặc hai điều kiện | không điều kiện nào |
  | Động lượng | RSI 50 đến 70 và histogram MACD dương | một điều kiện | không điều kiện nào |

- **Số liệu của nhận định gắn với một thời điểm**: bảng chỉ báo luôn chạy theo giá (tự tải lại mỗi 60 giây); nhận định AI hiện kèm *"Phân tích lúc HH:mm dd/mm"* và đúng bộ số mà AI đã dùng, không đổi theo bảng. Khi số liệu đã đổi đáng kể từ lúc phân tích (RSI14 vượt 30 hoặc 70, giá cắt SMA20/50/200, giá lệch trên 2%, nến cuối đổi), màn hình báo *"Số liệu đã thay đổi đáng kể từ lúc phân tích, bấm Phân tích lại để cập nhật"*; AI không bao giờ tự chạy lại. Nếu số liệu chưa đổi đáng kể, bấm Phân tích lại trả đúng bản cũ (trong 6 giờ) và nói rõ. Trong phiên chưa kết thúc, khối lượng được so với **cùng thời điểm** của 20 phiên trước (nến 15 phút), ghi rõ "tính đến HH:mm"; chưa đủ dữ liệu trong phiên thì để trống chứ không so với cả ngày.
- Luôn có dòng nhắc: *Thông tin chỉ mang tính tham khảo, không phải khuyến nghị đầu tư.*

## 5. Danh sách theo dõi (Watchlist)
- Tạo nhiều danh sách theo dõi, thêm/bớt mã.
- Xem nhanh giá các mã trong danh sách.
- Mã nằm trong danh sách theo dõi được cập nhật giá realtime (trong giới hạn kênh dữ liệu chung; mã vượt giới hạn cập nhật khoảng mỗi phút).

## 6. Cảnh báo
- Đặt cảnh báo khi giá chạm ngưỡng, khi khối lượng tăng đột biến.
- Nhận thông báo khi có tin quan trọng.
- Nhận thông báo qua web hoặc email.

## 7. Bộ lọc cổ phiếu (Stock screener)
- Lọc mã theo tiêu chí: ngành, vốn hóa...
- Lưu bộ lọc để dùng lại.

## 8. Nhật ký giao dịch (Trading journal)
Nơi người dùng tự ghi lại quá trình trading của mình. Dữ liệu chỉ người dùng đó xem được.
- Ghi một giao dịch: mã, mua/bán, ngày, giá, khối lượng, phí, thuế.
- Ghi chú lý do vào lệnh, kế hoạch (điểm chốt lời, cắt lỗ), cảm xúc lúc giao dịch, gắn tag chiến lược (VD: lướt sóng, đầu tư dài hạn).
- Đính kèm ảnh chụp biểu đồ.
- Sửa, xóa, tìm kiếm và lọc giao dịch theo mã, thời gian, tag.
- Xem danh mục đang nắm giữ và lãi/lỗ (đã chốt và tạm tính theo giá hiện tại).
- Thống kê: tỷ lệ thắng, lãi/lỗ trung bình mỗi lệnh, lệnh lãi/lỗ lớn nhất, hiệu quả theo từng chiến lược.
- Viết nhận xét, bài học sau mỗi giao dịch.
- Nhờ AI xem lại nhật ký và chỉ ra thói quen tốt/xấu (VD: hay cắt lỗ muộn).
- Nhập giao dịch từ file CSV và xuất ra CSV mở được bằng Excel (file `.xlsx` chưa làm). Nhập có bước kiểm tra trước; có một dòng sai thì không nhập dòng nào; dòng giống hệt giao dịch đã có thì bỏ qua.

Cách tính đã chốt: tiền bằng đồng; giá vốn bình quân gia quyền (gồm phí mua); phí mặc định 0,15% và thuế bán 0,1% được điền sẵn, người dùng sửa được. Chưa tính cổ tức, chia tách.

## 8b. Chơi ảo (đầu tư thử bằng tiền ảo)
Người dùng đã đăng nhập tập đầu tư bằng tiền ảo với giá thị trường (đã chốt ngày 13/12/2026). Đây không phải lệnh thật và không có tiền thật.
- Vốn ảo ban đầu 100 triệu đồng. Có nút **Chơi lại**: xóa danh mục và lịch sử ảo, trả về vốn ban đầu.
- Mua/bán theo lô 100 cổ phiếu, khớp ngay theo giá khớp gần nhất, **chỉ trong phiên khớp lệnh liên tục**. Không có lệnh chờ. Người dùng không tự nhập giá.
- Phí 0,15% mỗi lệnh, thuế 0,1% khi bán.
- Cổ phiếu mua về theo **T+2**: bán được từ 13:00 ngày làm việc thứ hai sau ngày mua (bỏ cuối tuần và ngày lễ). Tiền bán dùng được ngay.
- Xem tiền mặt, tổng tài sản, lãi/lỗ, danh mục, số lượng bán được, lịch sử lệnh. Dữ liệu chỉ người đó xem được, tách riêng khỏi nhật ký giao dịch.
- Không mô phỏng: hết bên mua/bán ở giá trần/sàn, khớp một phần, phiên ATO/ATC, cổ tức, chia tách.

## 9. Quản trị (Admin)
- Chưa có màn hình quản trị riêng. Tài khoản admin chỉ khác ở mục Kết luận của tab Phân tích (mục 4).

## 10. Ngoài phạm vi (hiện tại)
- Không đặt lệnh mua/bán thật (nhật ký giao dịch chỉ là dữ liệu người dùng tự nhập; lệnh ở Chơi ảo chỉ lưu trong hệ thống, không gửi đi đâu).
- Không quản lý tiền của người dùng.
- Không có báo cáo tài chính (BCTC): đã gỡ ngày 15/12/2026, gồm tải PDF, AI trích xuất, duyệt, hiển thị và dùng trong nhận định AI.
