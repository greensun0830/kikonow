---
title: "Ba quy trình với nhân viên AI trong hỗ trợ khách hàng, họp và đối soát Excel"
seoTitle: "Cách dùng nhân viên AI để xử lý khiếu nại, theo dõi sau cuộc họp và đối soát Excel"
description: "Cùng xem đầu vào, cách thực hiện, kết quả và các bước phê duyệt của ba quy trình trên KIKO."
directAnswer: "Hãy bắt đầu với công việc thường xuyên lặp lại, có đầu vào phi cấu trúc và kết quả dễ kiểm chứng. Bạn có thể thử xử lý khiếu nại song song và theo dõi sau cuộc họp trên trang chủ kikoteam.com. Với công việc đối soát thanh toán thương mại điện tử trên Excel, hãy dùng mẫu có sẵn."
category: practice
order: 8
diagram: parallel-lanes
publishedAt: "2026-12-06"
updatedAt: "2026-12-06"
translationKey: ai-employee-workflow-cases
tags: ["Nghiên cứu điển hình", "Hỗ trợ khách hàng", "Theo dõi cuộc họp", "Đối chiếu Excel", "Nhân viên AI"]
keywords: ["Phân loại hỗ trợ khách hàng AI", "Điều phối viên công việc sau cuộc họp AI", "AI Excel đối chiếu", "nhà phân tích dữ liệu kinh doanh AI", "Các trường hợp sử dụng nhân viên AI", "KIKO", "KIKONOW"]
related:
  - /vi/docs/employee-market/
  - /vi/docs/quickstart/
  - /vi/blog/personal-ai-assistant-to-ai-employee/
faq:
  - q: "Tôi có phải kết nối cơ sở dữ liệu sản xuất hoặc mặt tiền cửa hàng trực tiếp trước khi thử các quy trình công việc này không?"
    a: "Không. Phân loại khiếu nại song song, theo dõi sau cuộc họp (cộng với khắc phục sự cố cảnh báo thanh toán qua đêm) được gửi dưới dạng môi trường thử nghiệm tương tác được tải sẵn dữ liệu mẫu đã được vệ sinh trên trang chủ kikoteam.com ngay sau khi đăng ký. Mẫu Nhà phân tích dữ liệu doanh nghiệp cũng hoạt động ngay lập tức với các tệp Excel mẫu được tải lên cục bộ."
  - q: "Khi đối chiếu các bảng tính Excel, nhân viên AI có gây ảo giác cho các con số giống như một LLM trò chuyện đơn giản không?"
    a: "Trong KIKO, mẫu Nhà phân tích dữ liệu nghiệp vụ liên kết Skill chính thức (minimax-xlsx để hợp nhất Excel và xác thực công thức, cộng với đối chiếu để khớp sổ cái) thực thi các tập lệnh xác định bên trong một nền môi trường thử nghiệm biệt lập thay vì tính nhẩm bằng LLM - cắt giảm đáng kể ảo giác số."
  - q: "Ngoài 3 vòng này, KIKO còn có những vai trò sẵn sàng khởi chạy nào khác?"
    a: "KIKO Cloud cung cấp 11 mẫu vai trò chính thức được tuyển chọn: cùng với Chuyên gia phân tích dữ liệu kinh doanh và Điều phối viên công việc sau cuộc họp, danh mục này bao gồm Chuyên viên bản tin thị trường, Biên tập viên vận hành nội dung, Trợ lý theo dõi khách hàng, Nhà phân tích phản hồi của người dùng, Trợ lý phát hành phần mềm, cùng với bốn vai trò thương mại điện tử (Nhà thiết kế, Kỹ sư vận hành, Kỹ sư tăng trưởng và Hỗ trợ khách hàng)."
---

Cách nhanh nhất để đánh giá bất kỳ nền tảng **nhân viên AI** nào không phải là một bản trình chiếu - đó là kiểm tra **những đầu vào nào đi vào quy trình công việc thực, cách thực thi chạy ở giữa, những tệp nào xuất hiện và nơi tác nhân dừng lại để con người đăng xuất**.

Dưới đây là **3 quy trình công việc có tần suất cao, có thể lặp lại** từ **KIKO (KIKONOW, `kikoteam.com`)**, mỗi quy trình được hỗ trợ bởi môi trường thử nghiệm tương tác tích hợp sẵn hoặc mẫu vai trò chính thức được tuyển chọn.

## Trường hợp 1. Tiếp nhận và phân loại song song nhiều khiếu nại của khách hàng

- **Điểm vào**: Trang chủ `kikoteam.com` tương tác môi trường thử nghiệm #1 / mẫu chính thức `EC-04 E-Commerce Customer Support`
- **Điểm khó khăn truyền thống**: Trong thời kỳ cao điểm bán hàng lớn, nhiều khiếu nại xảy ra cùng một lúc. Đại lý chuyển qua lại giữa các chuỗi trò chuyện, lịch sử đặt hàng và chính sách hậu mãi; xử lý đơn luồng gây ra tình trạng bỏ lỡ phiếu yêu cầu và phản hồi không nhất quán.
- **Vòng thực thi KIKO**:
  1. Ủy quyền hai (hoặc nhiều) cuộc điều tra khiếu nại liên tiếp trong một cuộc trò chuyện. KIKO **khởi chạy song song các Tác vụ nền độc lập** trong khi vẫn giữ cho cuộc trò chuyện trên nền trước luôn phản hồi.
  2. Đối với mỗi vé, nhân viên AI kiểm tra chi tiết đơn hàng, dữ liệu đo từ xa vận chuyển và tài liệu chính sách sau bán hàng, tạo ra **bảng phân loại song song được xếp hạng mức độ nghiêm trọng**.
  3. Tạo **báo cáo xác minh tính xác thực, đề xuất hoàn tiền/gửi lại hàng được đề xuất và dự thảo trả lời giảm leo thang của khách hàng** cho mỗi yêu cầu.
  4. **Ranh giới HITL**: Cho đến khi chủ sở hữu phê duyệt rõ ràng bên trong **Đang chờ xác nhận của con người**, KIKO **không bao giờ chỉnh sửa đơn đặt hàng trực tiếp, kích hoạt hoàn tiền hoặc gửi tin nhắn cho khách hàng**.

## Trường hợp 2. Ghi nhận quyết định và theo dõi công việc sau cuộc họp

- **Điểm vào**: Trang chủ `kikoteam.com` tương tác môi trường thử nghiệm #2 / mẫu chính thức `Meeting Follow-Up Specialist`
- **Điểm khó khăn truyền thống**: Ghi chú thô được đưa vào cuộc trò chuyện nhóm mà không có chủ sở hữu hoặc ngày đến hạn; các nhóm phát hiện ra ở lần đồng bộ hóa hàng tuần tiếp theo rằng các trình chặn quan trọng không bao giờ được di chuyển.
- **Vòng thực thi KIKO**:
  1. Nhập bản ghi hoặc ghi chú cuộc họp (dán trực tiếp hoặc kéo qua plugin **Phiên bản họp Tencent** MCP).
  2. Trích xuất và xuất bản ba kết quả đầu ra có cấu trúc: **bảng quyết định cuối cùng, danh sách kiểm tra việc cần làm (chủ sở hữu, ngày đến hạn và liên kết trích dẫn nguồn) và danh sách các mục chưa được xác nhận**.
  3. Gắn cờ các khoảng trống (chẳng hạn như chủ sở hữu bị thiếu hoặc người phụ thuộc ngược dòng), thông báo nhắc nhở/yêu cầu tài liệu nháp và - sau khi được phê duyệt - thông báo cho người được chuyển nhượng thông qua các nhóm hoặc DM Feishu (Lark), DingTalk hoặc WeCom.
  4. Ghép nối với [trình kích hoạt tự động hóa theo lịch trình](/vi/docs/automation-triggers/) để tự động xem xét các mục đang mở trước thời hạn và gửi cảnh báo sớm.

## Trường hợp 3. Gộp bảng tính Excel, kiểm tra công thức và đối soát thanh toán

- **Điểm đầu vào**: Mẫu chính thức `Business Data Analyst` (gắn với Skill `minimax-xlsx` + `reconciliation` chính thức)
- **Điểm khó khăn truyền thống**: Hàng ngày hoặc hàng tuần, xuất đơn đặt hàng hợp nhất hoạt động và tài chính, báo cáo quyết toán nền tảng và sổ cái thanh toán ngân hàng trên các kênh. Tiêu đề không khớp một cách tinh tế, các công thức ẩn bị hỏng và chênh lệch về phí buộc phải gỡ lỗi `VLOOKUP` thủ công hàng giờ.
- **Vòng thực thi KIKO**:
  1. Kéo và thả bản xuất Excel / CSV thô trực tiếp vào cuộc trò chuyện trên Web DM.
  2. Nền tảng môi trường thử nghiệm thực thi các tập lệnh xác định để **căn chỉnh lược đồ, hợp nhất nhiều trang, phát hiện lỗi công thức và đối chiếu giao dịch theo từng hàng** (tránh lỗi "toán nhẩm" LLM).
  3. Xuất bản các tệp kết quả có thể tải xuống: **sổ cái cấp SKU tổng hợp, bảng đối chiếu phương sai và quá trình vận chuyển, bản tóm tắt KPI và các bài học điều hành dự kiến buổi sáng**.
  4. **Ranh giới HITL**: Phân tích chỉ đọc chạy tự động; các điều chỉnh kế toán, xóa nợ và theo dõi thanh toán bên ngoài vẫn được kiểm soát sau phê duyệt tài chính/hoạt động.

## Tóm tắt tham khảo nhanh

| Quy trình làm việc | Khả năng nền tảng cốt lõi | Sản phẩm bàn giao chính | Cổng phê duyệt được đề xuất |
| :--- | :--- | :--- | :--- |
| **Xử lý khiếu nại song song** | Song song đa tác vụ không chặn | Bảng phân loại song song, báo cáo xác minh tính xác thực, bản nháp trả lời, thẻ xác nhận thanh toán | Hoàn tiền, gửi lại hàng, bồi thường bằng tiền mặt, trả lời khách hàng bên ngoài |
| **Theo dõi sau cuộc họp** | Khai thác phi cấu trúc + phối hợp giữa các nhóm | Bảng quyết định, trình theo dõi việc cần làm, danh sách chưa được xác nhận, liên kết nguồn | Lời nhắc `@mention` giữa các nhóm công khai, ghi tác vụ bên ngoài |
| **Đối chiếu thanh toán Excel** | Thực thi tập lệnh môi trường thử nghiệm xác định | Sổ cái hợp nhất Excel, bảng phương sai, bài học dự phòng | Điều chỉnh sổ cái, ghi sổ xóa sổ, thông báo nhờ thu bên ngoài |

> [!TIP]
> [Phần ví dụ trong thế giới thực](https://github.com/unrealm-ai/kikonow#%E7%9C%9F%E5%AE%9E%E6%A1%88%E4%BE%8B) của kho lưu trữ nguồn mở cũng ghi lại quá trình chạy từ đầu đến cuối trong đó **Trình chỉnh sửa hoạt động nội dung** đã tạo hình ảnh áp phích thương hiệu 1080×1080, thông số thiết kế Markdown và video quảng cáo dọc dài 10 giây trong nền. Hãy tự mình thử với [Bắt đầu nhanh 5 phút](/vi/docs/quickstart/).
