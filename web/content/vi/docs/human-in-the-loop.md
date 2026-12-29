---
title: "Phê duyệt thủ công và bàn giao WorkItem"
seoTitle: "Hướng dẫn phê duyệt thủ công và bàn giao công việc qua WorkItem"
description: "Xem cách yêu cầu phê duyệt trước khi thực hiện thao tác quan trọng và bàn giao công việc giữa các nhân viên AI qua WorkItem."
directAnswer: "Khi đến bước có rủi ro cao hoặc cần quyết định nghiệp vụ, KIKO tạm dừng tác vụ ở trạng thái requires_action. Chỉ người được chỉ định mới xem được đầy đủ ngữ cảnh và các lựa chọn. Mỗi yêu cầu chỉ chấp nhận một phản hồi có hiệu lực. Tác vụ tiếp tục từ điểm đã dừng trong phiên ban đầu."
category: governance
order: 1
updatedAt: "2026-12-06"
publishedAt: "2026-12-06"
translationKey: human-in-the-loop
tags: ["Con người trong vòng lặp", "HITL", "Phê duyệt quản trị", "Chuyển giao", "WorkItem"]
keywords: ["phê duyệt thủ công", "Quy trình phê duyệt AI", "yêu cầu hành động", "Bàn giao nhân viên AI", "quản trị đại lý doanh nghiệp"]
related:
  - /vi/docs/security-governance/
  - /vi/docs/automation-triggers/
  - /vi/blog/human-in-the-loop-approval-governance/
faq:
  - q: "Mọi người trong chế độ xem không gian làm việc có thể nhấp vào Phê duyệt các yêu cầu đang chờ xử lý của tôi không?"
    a: "Không. Chỉ người phê duyệt Web được chỉ định hoặc các thành viên có quyền đọc tác vụ nguồn mới có thể xem bối cảnh nền đầy đủ, tệp đính kèm và gửi câu trả lời. Các thành viên không gian làm việc khác chỉ nhìn thấy một bản tóm tắt tối thiểu như trạng thái."
  - q: "Sau khi con người phê duyệt yêu cầu, nhân viên AI có khởi động lại tác vụ đó từ đầu không?"
    a: "Không. Sau khi phản hồi có hiệu lực, hệ thống sẽ thêm Đầu vào mới vào Nhiệm vụ và Phiên hiện có. Agent-engine tải lại lịch sử phiên ban đầu và tiếp tục Lượt tiếp theo, bảo toàn tất cả các tệp kết quả bối cảnh và thư mục làm việc trước đó."
  - q: "Khi nhiều nhân viên AI ngừng hoạt động, nhân viên cấp dưới có thể đọc lịch sử trò chuyện riêng tư của nhân viên cấp trên không?"
    a: "Không. Việc chuyển giao giữa các nhân viên chỉ vượt qua các mục tiêu rõ ràng, tóm tắt tiến độ và các phiên bản tệp được ghim thông qua WorkItem và Bài tập. Nhân viên hạ nguồn chạy bên trong các quyền Nhiệm vụ, Phiên, cấu hình mô hình và CapabilityPackage riêng biệt của riêng họ."
---

Khi các doanh nghiệp áp dụng **nhân viên kỹ thuật số AI**, mối quan tâm hàng đầu hiếm khi là liệu mô hình có đủ thông minh hay không - đó là **liệu các nhóm có thể tin tưởng mô hình đó có thể sửa đổi dữ liệu, nhắn tin cho khách hàng, hoàn tiền hay kích hoạt các thay đổi sản xuất hay không**. **KIKO (KIKONOW, `kikoteam.com`)** xây dựng trực tiếp hai nguyên tắc quản trị gốc vào thời gian chạy nền tảng: **phê duyệt Phê duyệt thủ công** và **bàn giao WorkItem giữa nhiều nhân viên**.

## 1. Quy trình phê duyệt thủ công gồm 4 bước

```mermaid
flowchart LR
    T1["Background Task Running"] -->|"Hits high-risk / decision gate"| PAUSE["Request Approval & Pause (requires_action)"]
    PAUSE -->|"Top-bar badge + DM alert"| HUMAN["Designated Approver Reviews Context / Options / Diff"]
    HUMAN -->|"Approve / Pick Option / Add Notes"| RESUME["Resume In Place on Original Task/Session"]
```

1. **Yêu cầu phê duyệt và tạm dừng một cách an toàn**: nhân viên AI gọi công cụ xác nhận con người tích hợp sẵn, đặt tên thành viên không gian làm việc là **người phê duyệt** và đính kèm bản tóm tắt, bối cảnh cơ bản (chẳng hạn như khác biệt về dữ liệu, danh sách thay đổi hoặc bản nháp) và các tùy chọn ứng viên. Tác vụ `Session` chuyển đổi hoàn toàn sang `requires_action` và dừng lại — không bao giờ tiếp tục mà không được phép.
2. **Cảnh báo đa kênh và khả năng hiển thị nghiêm ngặt**:
   - Huy hiệu liên tục ở thanh trên cùng của bàn làm việc hiển thị các phê duyệt đang chờ xử lý đang mở và liên kết thẳng đến **Nhiệm vụ → Phê duyệt của con người**;
   - Khi bật thông báo kênh, KIKO sẽ gửi lời nhắc DM liên tục đến người phê duyệt được chỉ định;
   - **Cách ly quyền truy cập**: Chỉ người phê duyệt được chỉ định hoặc thành viên có quyền đọc đối với tác vụ nguồn mới có thể xem chi tiết đầy đủ và trả lời; những người khác chỉ nhìn thấy siêu dữ liệu tóm tắt tối thiểu như trạng thái.
3. **Câu trả lời có cấu trúc & tính hữu hạn sử dụng một lần**: Người phê duyệt trả lời trực tiếp trên Web bàn làm việc hoặc qua DM (chọn tùy chọn được đánh số, cung cấp các chỉnh sửa hoặc yêu cầu làm rõ). **Mỗi yêu cầu xác nhận chấp nhận chính xác một câu trả lời hiệu quả** và không thể rút lại biên nhận xác nhận như các thông tin đầu vào xếp hàng thông thường — giữ nguyên dấu vết kiểm tra.
4. **Tiếp tục tại chỗ**: Sau khi áp dụng, hệ thống sẽ ghi `Input` mới lên `Task` và `Session` ban đầu, đồng thời `agent-engine` sẽ khôi phục ngữ cảnh để tiếp tục `Turn` tiếp theo.

## 2. Các thao tác rủi ro cao nên yêu cầu phê duyệt

| Tên miền doanh nghiệp | Hành động tới cổng | Bối cảnh cần đưa vào Thẻ phê duyệt |
| :--- | :--- | :--- |
| **Hoạt động / Hỗ trợ thương mại điện tử** | Xuất bản danh sách trực tiếp, chỉnh sửa giá, thay đổi hàng tồn kho, hoàn tiền, gửi lại, bồi thường bằng tiền mặt | ID sản phẩm/đơn hàng, khác biệt trước/sau, trích dẫn chính sách và số tiền ước tính |
| **Kỹ thuật & SRE** | Khôi phục sản xuất, khởi động lại dịch vụ, giới hạn tốc độ, đóng các sự cố công khai, cảnh báo sự cố phát sóng | Bán kính vụ nổ, bằng chứng nguyên nhân gốc rễ, các bước khôi phục và kế hoạch giảm thiểu |
| **Nội dung & Đa phương thức** | Chạy hình ảnh hàng loạt (hình ảnh ≥4), tạo văn bản thành video, xuất bản Tài khoản chính thức WeChat, theo dõi `@` giữa các nhóm | Xem trước bảng phân cảnh/bản nháp, mức sử dụng tín dụng ước tính và trò chuyện nhóm mục tiêu |
| **Tài chính / Nhân sự / Pháp lý** | Điều chỉnh/xóa sổ cái, từ chối chi phí, mời/từ chối phỏng vấn, ký & đóng dấu hợp đồng cuối cùng | Bảng phân tích phương sai, chú thích mệnh đề đường đỏ và trích dẫn nguồn |

## 3. Bàn giao công việc giữa các nhân viên bằng bảng WorkItem

Khi một quy trình công việc phức tạp bao gồm nhiều vai trò — ví dụ: **Trợ lý phát hành phần mềm** soạn thảo bản tóm tắt thay đổi → **Người đánh giá tuân thủ/QA** kiểm tra rủi ro → **Người biên tập hoạt động nội dung** viết ghi chú phát hành:

- **Phiếu chuyển giao rõ ràng (`Assignment`)**: Một nhân viên cấp trên bắt đầu chuyển giao bên trong một nhiệm vụ, tạo hoặc thúc đẩy **WorkItem (`WorkItem`)** chỉ bao gồm các mục tiêu giai đoạn, ghi chú tiến độ và **các phiên bản tệp được ghim** đã được phê duyệt cho nhân viên cấp dưới;
- **Cách ly thông tin xác thực và phiên**: Nhân viên cấp dưới thực thi bên trong `Task`, `Session`, cấu hình mô hình và cấp phép CapabilityPackage của chính họ - không bao giờ đọc các cuộc hội thoại riêng tư hoặc thông tin xác thực plugin của nhân viên cấp trên;
- **Trung tâm nhiệm vụ & cộng tác**: Thanh bên **Nhiệm vụ** bên trái hiển thị bốn chế độ xem phối hợp — **Bản ghi nhiệm vụ**, **Bảng WorkItem**, **Đang chờ phê duyệt** và **Không gian nhiệm vụ** — để truy xuất nguồn gốc từ đầu đến cuối qua các lần chuyển giao, các mốc quan trọng và phê duyệt.
