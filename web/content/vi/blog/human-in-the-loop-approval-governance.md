---
title: "Cách kiểm soát quyền của nhân viên AI bằng quy trình phê duyệt"
seoTitle: "Thiết kế quy trình phê duyệt cho nhân viên AI trong doanh nghiệp"
description: "Cách dừng các thao tác rủi ro cao, chỉ định người duyệt và tiếp tục đúng tác vụ sau khi nhận phản hồi."
directAnswer: "Lời nhắc yêu cầu mô hình hỏi trước khi hành động vẫn cần cơ chế kiểm soát ở cấp nền tảng. KIKO tạm dừng tác vụ rủi ro cao ở trạng thái requires_action. Chỉ người được chỉ định mới có thể xem chi tiết và phản hồi. Sau đó công việc tiếp tục tại đúng bước trong tác vụ và phiên ban đầu."
category: architecture
order: 7
diagram: hitl-flow
publishedAt: "2026-12-06"
updatedAt: "2026-12-06"
translationKey: human-in-the-loop-approval-governance
tags: ["Phê duyệt thủ công", "Phê duyệt", "Quản trị an ninh", "Kiến trúc"]
keywords: ["phê duyệt thủ công AI", "Quy trình phê duyệt đại lý AI", "máy trạng thái require_action", "bảo mật nhân viên kỹ thuật số AI doanh nghiệp", "đang chờ xác nhận của con người", "KIKO", "KIKONOW"]
related:
  - /vi/docs/human-in-the-loop/
  - /vi/docs/security-governance/
  - /vi/blog/enterprise-ai-employee-platform-guide/
faq:
  - q: "Tại sao việc thêm \"luôn hỏi tôi trước khi gửi tin nhắn\" vào Dấu nhắc hệ thống không đủ an toàn?"
    a: "Trong cuộc trò chuyện bằng văn bản đơn giản, mô hình có thể bỏ qua xác nhận do ngữ cảnh dài, cách diễn đạt không rõ ràng hoặc các lệnh gọi công cụ nhiều bước song song. Bong bóng trò chuyện cũng thiếu kiểm tra ủy quyền chính thức của người phê duyệt, hồ sơ kiểm tra không thể hủy ngang và cảnh báo hộp thư đến đa kênh. HITL cấp nền tảng biến quá trình phê duyệt thành máy trạng thái do máy chủ thực thi và hộp thư đến chuyên dụng."
  - q: "Các cổng phê duyệt của con người có làm chậm nhân viên AI và xóa bỏ lợi ích tự động hóa không?"
    a: "Không. Ủy quyền theo cấp ủy quyền cho công việc chỉ đọc tiêu tốn 80%–90% thời gian (thu thập ngữ cảnh, đối chiếu bảng, soạn thảo đề xuất, tóm tắt các khác biệt) chạy tự động trong nền, chỉ đưa ra 10% quyết định cuối cùng không thể đảo ngược (xuất bản, nhắn tin bên ngoài, thay đổi hồ sơ, tiêu tiền). Con người chuyển từ làm việc hai giờ sang xem xét và phê duyệt trong 30 giây."
  - q: "Nếu người phê duyệt mất hàng giờ để phản hồi, liệu nhiệm vụ có hết thời gian và mất tiến độ không?"
    a: "Không có bối cảnh bị mất. Khi một tác vụ bước vào require_action, nó sẽ tạm dừng hoàn toàn với trạng thái được duy trì trong PostgreSQL và ổ lưu trữ không gian làm việc. Khi người phê duyệt trả lời sau qua Web hoặc DM, nền tảng sẽ tải toàn bộ lịch sử và tiếp tục thực hiện trên Nhiệm vụ và Phiên ban đầu."
---

Khi nói chuyện với các nhà lãnh đạo kỹ thuật đang triển khai **nhân viên kỹ thuật số AI**, một vấn đề nan giải liên tục xuất hiện:

> **"Không có quyền ghi, AI chỉ là một món đồ chơi viết quảng cáo. Có quyền ghi, tôi không thể ngủ được vào ban đêm."**

Đây là **khoảng cách tin cậy** trong việc áp dụng AI của doanh nghiệp. Việc đóng nó không có nghĩa là giả định các mô hình sẽ không thể sai lầm 100%. Nó có nghĩa là mã hóa mô hình mà các tổ chức thực sự đã dựa vào trong nhiều thế kỷ — **ủy quyền theo cấp độ cộng với phê duyệt rõ ràng** — trực tiếp vào kiến trúc nền tảng.

## Phân loại hành động thành 3 cấp độ rủi ro thay vì tất cả hoặc không có gì

| Cấp rủi ro | Hành động đại diện | Chính sách được đề xuất |
| :--- | :--- | :--- |
| **L1 · Chỉ đọc & Bản nháp** | Tra cứu thị trường, đọc các khác biệt PR, hợp nhất/xác thực các tệp Excel, tóm tắt phản hồi hỗ trợ, tạo báo cáo hoặc bảng dự thảo | **Cho phép tự động qua tác vụ nền song song** |
| **L2 · Công việc nội bộ có thể đảo ngược** | Tạo bản nháp nội bộ, cập nhật nhãn dàn dựng, lưu các mục cơ sở kiến thức ban đầu | **Phạm vi cho mỗi gói năng lực** (giới hạn ở các nhóm/thành viên trong danh sách cho phép) |
| **L3 · Không thể đảo ngược / Bên ngoài / Tài chính / Chi phí cao** | Danh sách cửa hàng trực tiếp hoặc chỉnh sửa giá, hoàn tiền/thanh toán, ngừng sản xuất, gửi tin nhắn cho khách hàng bên ngoài, tạo hình ảnh/video hàng loạt | **Tạm dừng bắt buộc thông qua Xác nhận của con người đang chờ xử lý** |

## 5 chi tiết kỹ thuật về cơ chế chờ phê duyệt của KIKO

Trong **KIKO (KIKONOW, `kikoteam.com`)**, sự chấp thuận của con người không phải là một tin nhắn trò chuyện thông thường — đó là một giao thức chính thức trải dài trên `agent-engine`, `backend` và Web bàn làm việc:

1. **Trạng thái tạm dừng rõ ràng (`requires_action`)**: Khi tác vụ nền gọi công cụ `human-confirmations` MCP (Giao thức bối cảnh mô hình) nội bộ, `Session` của nó sẽ chuyển hoàn toàn sang trạng thái chờ, mang theo câu hỏi có cấu trúc, ngữ cảnh hỗ trợ và các tùy chọn được đề xuất.
2. **Hộp thư đến dành riêng và cảnh báo trực tiếp**: Huy hiệu liên tục ở thanh trên cùng hiển thị các xác nhận chưa được giải quyết trên không gian làm việc (`Tasks → Pending Human Confirmation`), được kết hợp với lời nhắc kênh tin nhắn trực tiếp tới những người phê duyệt được chỉ định để yêu cầu đăng xuất không bao giờ biến mất trong các cuộc trò chuyện nhóm ồn ào.
3. **Khả năng hiển thị ít đặc quyền nhất**: **Chỉ những người phê duyệt được chỉ định (hoặc thành viên có quyền truy cập đọc vào tác vụ nguồn) mới có thể xem chi tiết yêu cầu đầy đủ và gửi quyết định.** Các thành viên không gian làm việc khác chỉ xem bản tóm tắt trạng thái tối thiểu, ngăn chặn việc lộ bảng lương, giá cả của khách hàng hoặc chi tiết thanh toán khiếu nại.
4. **Biên nhận sử dụng một lần, không thể hủy ngang**: Mỗi xác nhận chấp nhận chính xác một phản hồi ràng buộc. Không giống như các đầu vào trò chuyện xếp hàng thông thường, **không thể rút biên lai xác nhận**, duy trì dấu vết kiểm tra rõ ràng về ai đã phê duyệt nội dung gì và khi nào.
5. **Tiếp tục tại chỗ mà không mất ngữ cảnh**: Sau khi được chấp nhận, hệ thống sẽ gửi `Input` mới tới `Task` và `Session` ban đầu, tải lại lịch sử trước đó để tiếp tục `Turn` tiếp theo — không dán lại hàng tá thông báo nền.

## Ghép nối phê duyệt với gói năng lực & ghim phiên bản

Chỉ riêng sự xác nhận của con người chỉ là một lớp. Kết hợp nó với hai lan can cấu trúc (xem [Bảo mật, Quyền & Quản trị doanh nghiệp](/vi/docs/security-governance/)):

- **Cắt bớt tập hợp con công cụ**: Nếu Người quản lý câu hỏi thường gặp về hỗ trợ không có lý do gì để xóa tài liệu, hãy bỏ chọn công cụ `delete` trong Gói năng lực của nó. **Một mô hình không bao giờ có thể vô tình gọi một công cụ không tồn tại trong phạm vi thời gian chạy của nó.**
- **Nâng cấp phiên bản được ghim**: Định nghĩa Skill và MCP khóa các phiên bản của chúng khi được liên kết vào Gói năng lực, ngăn các chỉnh sửa ngược dòng hoặc các tham số công cụ có rủi ro cao mới được thêm vào âm thầm thay đổi vai trò sản xuất.

Sau khi bạn thiết lập **AI thực hiện 90% công việc + nền tảng thực thi các ranh giới cứng nhắc + con người thực hiện 10% quyết định cuối cùng**, các nhóm có thể tin tưởng giao công việc vận hành thực tế cho nhân viên kỹ thuật số AI.
