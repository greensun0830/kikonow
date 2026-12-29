---
title: "Bảo mật, phân quyền và quản trị doanh nghiệp"
seoTitle: "Bảo mật và quản trị RBAC, phạm vi quyền, mã hóa và SSRF"
description: "Tìm hiểu cách KIKO phân quyền, mã hóa thông tin xác thực, xác minh danh tính, bảo vệ liên kết chia sẻ và giới hạn quyền truy cập mạng riêng của MCP."
directAnswer: "Dịch vụ backend kiểm soát mọi quyết định cấp quyền. KIKO có ba vai trò trong không gian làm việc và gói năng lực theo phiên bản với quyền riêng cho tin nhắn trực tiếp, nhóm và trình kích hoạt. Nền tảng mã hóa thông tin xác thực, dùng cookie HttpOnly, bảo vệ chống CSRF, đặt chính sách no-referrer cho liên kết mời và tác vụ, đồng thời giới hạn điểm cuối MCP trong mạng riêng bằng danh sách CIDR."
category: governance
order: 2
updatedAt: "2026-12-29"
publishedAt: "2026-12-06"
translationKey: security-governance
tags: ["Bảo mật", "Quyền", "RBAC", "Quản trị", "Quyền riêng tư"]
keywords: ["Bảo mật nhân viên AI", "kiểm soát truy cập AI doanh nghiệp", "sự tuân thủ của nhân viên kỹ thuật số", "Kiến trúc bảo mật KIKO", "Bảo mật MCP"]
related:
  - /vi/docs/human-in-the-loop/
  - /vi/docs/im-channels/
  - /vi/docs/self-hosted-deployment/
faq:
  - q: "Thành viên không gian làm việc thông thường có thể xem hoặc xuất khóa API mô hình và bí mật plugin không?"
    a: "No. Not only are members restricted to read-only access on configuration pages, even owners and admins cannot view plaintext secrets via API or UI once saved (for models, SMTP, OAuth, or MCP). Tất cả bí mật được mã hóa ở phần còn lại trong cơ sở dữ liệu bằng KIKO_AUTH_SECRET."
  - q: "Tại sao KIKO thực thi Chính sách giới thiệu: không có người giới thiệu trên toàn cầu theo mặc định?"
    a: "Liên kết chia sẻ nhiệm vụ (/tasks/<token>) và liên kết mời không gian làm việc (/invite/<token>) có thể mang mã Bearer nhạy cảm. Unauthenticated visits to task share links only return task status and confirmed published report summaries, while full execution logs and artifacts require an authenticated account with task access; keeping Referrer-Policy: no-referrer, Cache-Control: no-store, and X-Robots-Tag: noindex, nofollow, noarchive prevents tokens from leaking through outbound Referer headers or search engine indexing."
  - q: "Làm cách nào để doanh nghiệp ngăn chặn việc lạm dụng cấu hình MCP nội bộ để quét cổng SSRF?"
    a: "Theo mặc định, việc triển khai tự lưu trữ sẽ chặn các địa chỉ mạng riêng. Operators can permit specific trusted private subnets in the MCP private network settings, while loopback and link-local addresses are permanently blocked and never permitted."
---

Built for production enterprise teams, **KIKO (KIKONOW, `kikoteam.com`)** enforces four security engineering principles: **default deny, least privilege, server-side enforcement, and honest status reporting**. The frontend renders only actions permitted by server responses, while `backend` enforces all authentication, authorization, and boundary checks before execution.

## 1. Kiểm soát truy cập dựa trên vai trò và xác thực (RBAC)

| Phạm vi | Vai trò | Quyền cốt lõi |
| :--- | :--- | :--- |
| **Trường hợp** | `is_platform_admin` (Quản trị viên nền tảng) | Manages official templates, official hosted models & credits, SMTP mail & registration policy, GitHub plugin OAuth, public landing pages, and user platform roles |
| **Không gian làm việc** | `owner` / `admin` | Manages không gian làm việc settings, member invites & activation, shared model pool, Skill/MCP libraries, nhân viên AI configs, CapabilityPackage grants, IM channel bindings, and triggers |
| **Không gian làm việc** | `member` | Trò chuyện với nhân viên AI được ủy quyền, ủy quyền nhiệm vụ, kiểm tra hồ sơ và tạo tác nhiệm vụ của riêng hoặc được ủy quyền cũng như các câu trả lời được giao phê duyệt thủ công; chế độ xem cấu hình ở chế độ chỉ đọc |

- **Session model**: Real deployments use **HttpOnly Cookies** (with `Secure` enabled automatically over HTTPS) and never store session bearer tokens in `localStorage`. Tất cả các thao tác ghi đều xác thực **tiêu đề bảo vệ CSRF**.
- **Optimistic concurrency control (CAS)**: Không gian làm việc settings, member roles, model profiles, employee configs, usage scopes, and landing pages carry a resource `version` to prevent concurrent edits from silently overwriting one another.

## 2. Ma trận ủy quyền độc lập bốn lớp

Mọi lệnh gọi công cụ đa kênh trong KIKO phải xóa **4 cổng độc lập**:

1. **Employee usage scope**: The member, department, or group must match the employee's **Unified Usage Config** allowlist and must not hit any denylist rule (**deny takes precedence**);
2. **Phạm vi kịch bản CapabilityPackage**: CapabilityPackage phải cho phép ngữ cảnh gốc (`DM`, `group chat` hoặc `trigger`);
3. **Tập hợp con vận hành công cụ**: Công cụ MCP được yêu cầu phải thuộc danh sách hoạt động được chọn rõ ràng bên trong CapabilityPackage đó;
4. **Group history sharing policy**: If reading context from another group, the request must match an explicitly configured interconnected project group or one-way sync policy.

> [!NOTE]
> **Ràng buộc kỷ nguyên nhận dạng bên ngoài**: Mỗi IM chính bên ngoài ghi lại cả `binding_id` và `identity_epoch`. Khi thông tin xác thực bot được luân chuyển hoặc khôi phục, các tham chiếu từ kỷ nguyên trước đó sẽ tự động hết hạn. Các ID cũ chưa được giải quyết vẫn hiển thị trong giao diện người dùng để quản trị viên dọn dẹp rõ ràng và không bao giờ được âm thầm ánh xạ lại theo tên hiển thị.

## 3. Bảo vệ thông tin xác thực & bí mật

- **Được mã hóa ở trạng thái lưu trữ, không bao giờ lặp lại**: Khóa API LLM, bí mật plugin MCP, bí mật bot IM, mật khẩu SMTP và bí mật máy khách OAuth được mã hóa bằng `KIKO_AUTH_SECRET` có entropy cao ( ≥32 byte). Để trống trường bí mật khi chỉnh sửa sẽ giữ lại văn bản mã hóa hiện có; việc thay đổi URL mục tiêu hoặc giao thức buộc phải kiểm tra lại và thay thế thông tin xác thực để bí mật hiện có không bao giờ vô tình được gửi đến máy chủ mới.
- **Bí mật Webhook một lần**: Khi tạo trình kích hoạt sự kiện bên ngoài, bí mật được tạo sẽ hiển thị một lần trong bộ nhớ trình duyệt và bị xóa ngay lập tức khi hộp thoại đóng.
- **Biên nhận đầu dò mô hình chống giả mạo**: Trước khi lưu hồ sơ mô hình, `backend` chạy đầu dò kết nối trực tiếp và đưa ra biên nhận trong thời gian ngắn. Việc chỉnh sửa điểm cuối hoặc thông tin xác thực sẽ làm mất hiệu lực biên nhận và máy chủ sẽ xác minh lại biên nhận đó khi lưu.

## 4. Bảo vệ ranh giới liên kết và mạng

| Bề mặt được bảo vệ | Điều khiển nền tảng tích hợp | Khuyến nghị từ phía triển khai |
| :--- | :--- | :--- |
| Liên kết chia sẻ nhiệm vụ `/tasks/<token>` | Khách truy cập không được xác thực chỉ nhìn thấy tiêu đề, trạng thái và tóm tắt báo cáo đã xuất bản đã được xác nhận; lịch sử thực thi, tải xuống giả tạo và đột biến tác vụ yêu cầu phiên xác thực có quyền truy cập tác vụ, cùng với `Cache-Control: no-store`, `Referrer-Policy: no-referrer` và `X-Robots-Tag: noindex, nofollow, noarchive` | Vô hiệu hóa ghi nhật ký URI thô cho đường dẫn này trong Nginx/CDN/WAF (xem [Hướng dẫn triển khai tự lưu trữ](/vi/docs/self-hosted-deployment/)) |
| Lời mời `/invite/<token>` không gian làm việc | Bị loại bỏ khỏi thanh địa chỉ ngay lập tức khi đọc, chỉ được lưu trong bộ nhớ trang, không bao giờ được ghi vào Bộ nhớ hoặc nhật ký, cùng với các tiêu đề bảo mật ở trên | Tránh ghi lại đầy đủ các URL lời mời trong nhật ký truy cập proxy ngược |
| Hợp tác nội bộ & đường dẫn MCP nội bộ | Chỉ chấp nhận các yêu cầu `KIKO_ENGINE_TOKEN` / `KIKO_HUB_TOKEN` nội bộ | Trả về HTTP `403` tại proxy ngược công khai cho `/api/internal/v1/` và tất cả 6 tiền tố `/mcp/*` nội bộ |
| Yêu cầu gửi đi MCP từ xa | Chặn các mạng riêng theo mặc định; vĩnh viễn từ chối các địa chỉ loopback và link-local | Để truy cập các máy chủ MCP nội bộ của công ty, hãy liệt kê các CIDR chính xác trong Quản trị nền tảng → Tích hợp |
| Kết xuất đánh dấu | Vô hiệu hóa HTML thô trong cả tài liệu trò chuyện và tài liệu tĩnh, chặn URI `javascript:` và `data:`, tách biệt các liên kết bên ngoài trong tab mới | — |
