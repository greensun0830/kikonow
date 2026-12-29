---
title: "Tự động hóa bằng lịch chạy và webhook"
seoTitle: "Hướng dẫn lập lịch Cron, tạo lời nhắc và dùng webhook"
description: "Cấu hình lịch Cron, lời nhắc một lần, webhook GitHub, GitLab và webhook tùy chỉnh trên KIKO. Tìm hiểu cách chống trùng lặp và giới hạn quyền."
directAnswer: "KIKO có thể khởi chạy tác vụ nền theo lịch Cron, lời nhắc hoặc sự kiện từ webhook và gửi kết quả tới nhóm được chỉ định. Dịch vụ event-hub dùng khóa PostgreSQL để mỗi kỳ chỉ chạy một lần và dùng mã sự kiện ổn định để loại bỏ bản trùng."
category: channels
order: 2
updatedAt: "2026-12-06"
publishedAt: "2026-12-06"
translationKey: automation-triggers
tags: ["Tự động hóa", "Cron", "Webhook", "GitHub", "GitLab"]
keywords: ["Nhiệm vụ theo lịch trình của nhân viên AI", "Tác nhân kích hoạt Webhook", "Tự động hóa sự kiện GitHub", "Trình kích hoạt KIKO"]
related:
  - /vi/docs/im-channels/
  - /vi/docs/human-in-the-loop/
  - /vi/docs/core-concepts/
faq:
  - q: "Các nhiệm vụ đã lên lịch có bị bỏ lỡ trong quá trình khởi động lại hoặc ngừng hoạt động sau đó không?"
    a: "Không. event-hub giữ Khóa tư vấn PostgreSQL cấp phiên để phối hợp lập lịch, đảm bảo rằng mỗi giai đoạn chỉ kích hoạt một lần trong quá trình khởi động lại luân phiên. Lịch trình lịch sử đã hết hạn trong thời gian ngừng hoạt động sẽ tự động bị bỏ qua để thông báo hoặc thông báo hàng ngày không bao giờ tràn ngập kênh của bạn."
  - q: "Tôi có thể xem bí mật Webhook bên ngoài ở đâu và tôi có thể truy xuất nó sau không?"
    a: "Khi bạn tạo hoặc xoay thông tin xác thực kích hoạt, bí mật sẽ được hiển thị một lần trong bộ nhớ trình duyệt bằng nút sao chép và bị xóa ngay khi hộp thoại đóng lại. Máy chủ không bao giờ lặp lại các bí mật văn bản gốc sau đó. Nếu bị mất, hãy thu hồi chứng chỉ cũ và cấp lại chứng chỉ mới."
  - q: "Các tác vụ được khởi chạy bằng trình kích hoạt có thể gọi mọi plugin được gán cho nhân viên AI không?"
    a: "Không. Mỗi CapabilityPackage phải khai báo rõ ràng ID kích hoạt nào được phép gọi nó (hỗ trợ danh sách cho phép và danh sách từ chối, với quyền ưu tiên từ chối). Các gói năng lực không được phê duyệt sẽ bị chặn trong quá trình chạy tác vụ tự động."
---

Ngoài việc ủy quyền `@` thủ công trong cuộc trò chuyện, **KIKO (KIKONOW, `kikoteam.com`)** cho phép bạn định cấu hình **Nhiệm vụ tự động hóa (Trình kích hoạt)** để nhân viên AI hoạt động chủ động theo lịch trình hoặc phản hồi các sự kiện kinh doanh bên ngoài — chẳng hạn như xuất bản tóm tắt kết thúc thị trường cổ phiếu A hàng ngày, biên soạn bản thông báo kỹ thuật thứ Sáu hoặc xử lý các vấn đề GitHub và GitLab mới.

## Các loại kích hoạt được hỗ trợ

Mở **Nhân viên AI → chọn nhân viên → Nhiệm vụ tự động hóa** để định cấu hình trình kích hoạt:

| loại | Các trường hợp sử dụng điển hình | Các trường cấu hình chính | Quyền bình đẳng và đảm bảo an ninh |
| :--- | :--- | :--- | :--- |
| **Nhiệm vụ theo lịch trình của Cron** | Tóm tắt kết thúc thị trường hàng ngày, thông báo hoạt động buổi sáng, kiểm toán hàng tuần | Biểu thức lịch biểu, **múi giờ IANA** rõ ràng (ví dụ: `Asia/Shanghai`), chế độ khóa doanh nghiệp (trống / cố định / khoảng thời gian theo lịch: phút, giờ, ngày, tuần bắt đầu thứ Hai, tháng hoặc năm), lời nhắc, nhóm kết quả mục tiêu | Khóa `event-hub` ở chế độ chờ chủ động đảm bảo bắn một lần mỗi kỳ; các lần chạy đã hết hạn trong thời gian ngừng hoạt động sẽ bị bỏ qua |
| ** Lời nhắc đã sửa ** | Theo dõi các mốc quan trọng, nhắc nhở cuộc họp định kỳ, nhắc nhở thời hạn | Đã sửa lỗi dấu thời gian kích hoạt, múi giờ, nhóm thông báo mục tiêu được yêu cầu | Trạng thái bàn giao và trạng thái thực hiện nhiệm vụ được ghi riêng biệt |
| **Sự kiện bên ngoài trong nước (Webhook)** | Sự kiện GitLab, cảnh báo giám sát, cập nhật CRM và các hệ thống bên ngoài khác | Sao chép URL gọi lại được tạo trên trang kích hoạt: `POST /api/triggers/events/{trigger_id}`, chữ ký / thông tin xác thực một lần, lời nhắc xử lý, nhóm kết quả tùy chọn | Xác minh chữ ký + giới hạn tỷ lệ + **tự động loại bỏ trùng lặp bình thường bằng ID sự kiện ổn định** |
| **Vấn đề mới của GitHub** | Các vấn đề mới trong kho lưu trữ GitHub | Kho lưu trữ cộng với mã thông báo truy cập có quyền ghi Webhooks; KIKO tự động định cấu hình webhook của kho lưu trữ và tạo URL gọi lại `POST /api/triggers/github/{trigger_id}` cho bạn | Xác minh `X-Hub-Signature-256` + giới hạn tốc độ + **chỉ `issues.opened`; Sự kiện Yêu cầu Kéo không được đăng ký** |

**Đăng ký Phát hành GitHub tự động**: Chọn trình kích hoạt Sự cố GitHub, nhập kho lưu trữ (chủ sở hữu/repo hoặc URL GitHub của nó) và mã thông báo truy cập có quyền ghi Webhooks cho kho lưu trữ đó. [Tạo PAT](https://github.com/settings/personal-access-tokens/new) chi tiết, chọn kho lưu trữ và đặt Webhooks thành Đọc và ghi trong quyền của Kho lưu trữ. KIKO sử dụng URL HTTPS công khai để định cấu hình webhook Sự cố và chỉ xử lý các sự cố mới mở. Mã thông báo được sử dụng để thiết lập và không được lưu trữ; truy cập mã yêu cầu GitHub gói năng lực được ủy quyền riêng. Nếu thiết lập không thành công, trình kích hoạt vẫn bị tạm dừng. Chỉnh sửa trình kích hoạt tương tự và nhập lại mã thông báo để thử lại.

> [!TIP]
> **Sử dụng URL gọi lại được tạo trên trang kích hoạt**: webhook sự kiện chung sử dụng `POST /api/triggers/events/{trigger_id}` và đăng ký Phát hành GitHub tự động sử dụng `POST /api/triggers/github/{trigger_id}`. Sao chép URL hiển thị trên trang kích hoạt thay vì xây dựng URL đó bằng tay hoặc đổi đường dẫn này sang đường dẫn khác; trình kích hoạt Sự cố GitHub chỉ đăng ký các sự cố mới mở (`issues.opened`) và không nhận được các sự kiện Yêu cầu Kéo, Đẩy hoặc nhận xét.

> [!TIP]
> **Chế độ ký GitLab**: Trình kích hoạt ký GitLab mới được tạo bắt đầu ở trạng thái **tạm dừng** theo mặc định để quản trị viên có thể sao chép URL gọi lại, định cấu hình Mã thông báo ký GitLab, sau đó kích hoạt trình kích hoạt chỉ bằng một cú nhấp chuột.

## Giải quyết an toàn các nhóm thông báo mục tiêu

Khi chọn một cuộc trò chuyện nhóm để nhận kết quả, giao diện người dùng sẽ tải các ứng viên thông qua điểm cuối được phân trang được bảo vệ bởi các con trỏ đã ký (bao gồm các nhóm Web mà nhân viên thuộc về và các nhóm IM được quan sát tin cậy; Feishu (Lark) cũng hỗ trợ tra cứu nhóm trực tiếp rõ ràng với TTL ứng viên kéo dài 5 phút).

- Sau khi một nhóm ứng cử viên được chọn, máy chủ sẽ phân giải và trả về `conversation_id` nội bộ — giao diện người dùng **không bao giờ trực tiếp xây dựng ID nhóm bên thứ ba**;
- Các nhóm có tên giống nhau hiển thị huy hiệu kênh, ID ứng cử viên và nguồn quan sát của họ để tránh đăng nhầm vào cuộc trò chuyện;
- Quản trị viên không cần phải là thành viên của một nhóm Web để đặt nhóm đó làm mục tiêu thông báo và việc định cấu hình nhóm đó không cấp cho họ quyền đọc tin nhắn của nhóm đó.

## Danh sách kiểm tra ủy quyền ít đặc quyền nhất

Trước khi bật trình kích hoạt tự động, hãy xem lại bốn bước kiểm tra sau:

1. **Phạm vi kích hoạt CapabilityPackage**: Trong **Gói năng lực & Ủy quyền** của nhân viên, chỉ cấp cho `trigger_id` quyền truy cập vào các công cụ cần thiết (ví dụ: các truy vấn chỉ đọc và tính năng ghi không giám sát bị vô hiệu hóa).
2. **Khóa doanh nghiệp của TaskSpace**: Nếu các lịch chạy trong cùng một tuần hoặc cùng tháng nên sử dụng lại một thư mục đang làm việc, hãy chọn khóa doanh nghiệp theo lịch phù hợp.
3. **Sự phê duyệt của con người đối với các bước có rủi ro cao**: Nếu một tác vụ tự động có thể gửi tin nhắn bên ngoài, thay đổi giá hoặc sửa đổi cài đặt sản xuất, hãy yêu cầu tác vụ đó trong hướng dẫn vai trò để yêu cầu [Phê duyệt thủ công](/vi/docs/human-in-the-loop/) trước.
4. **Các trạng thái chấp nhận, thực thi và phân phối riêng biệt**: Nhật ký kích hoạt theo dõi **sự kiện được chấp nhận**, **trạng thái thực thi nhiệm vụ** và **biên nhận phân phối nhóm** một cách độc lập. Ngay cả khi lỗi mạng tạm thời làm gián đoạn quá trình phân phối nhóm, bạn vẫn có thể tải xuống các tệp kết quả hoàn chỉnh từ trung tâm tác vụ.
