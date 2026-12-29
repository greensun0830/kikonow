---
title: "Khái niệm cơ bản và mô hình đối tượng"
seoTitle: "Tác nhân, gói năng lực, cuộc trò chuyện, tác vụ và TaskSpace"
description: "Tìm hiểu mối liên hệ giữa tác nhân, CapabilityPackage, Skill, plugin MCP, cuộc trò chuyện, tác vụ, WorkItem và TaskSpace trong KIKO."
directAnswer: "Nhân viên AI trong KIKO sử dụng gói năng lực đã cố định phiên bản. Mỗi gói gồm Skill và plugin MCP với quyền riêng cho từng ngữ cảnh. Một cuộc trò chuyện có thể giao nhiều tác vụ nền độc lập chạy song song. Khi cần bàn giao giữa các nhân viên, KIKO dùng WorkItem và TaskSpace."
category: getting-started
order: 3
updatedAt: "2026-12-06"
publishedAt: "2026-12-06"
translationKey: core-concepts
tags: ["Khái niệm cốt lõi", "Kiến trúc", "Gói năng lực", "Không gian tác vụ"]
keywords: ["Khái niệm cốt lõi của KIKO", "Kiến trúc nhân viên AI", "Gói năng lực", "Không gian tác vụ", "WorkItem"]
related:
  - /vi/docs/overview/
  - /vi/docs/skills-and-mcp/
  - /vi/docs/human-in-the-loop/
faq:
  - q: "Việc dừng Cuộc trò chuyện ở nền trước có dừng chạy Nhiệm vụ ở chế độ nền không?"
    a: "Không. Cuộc trò chuyện chính và mỗi Nhiệm vụ nền chạy trong các Phiên riêng biệt. Việc dừng trò chuyện trên nền trước không làm gián đoạn tác vụ nền đang hoạt động và việc dừng hoặc lưu trữ một tác vụ chỉ ảnh hưởng đến tác vụ đó."
  - q: "Tại sao KIKO giới thiệu CapabilityPackage thay vì chuyển đổi công cụ trực tiếp cho nhân viên?"
    a: "CapabilityPackage giải quyết cả tính ổn định của phiên bản và quyền truy cập có ít đặc quyền nhất. Các định nghĩa Skill và MCP được thêm vào gói được ghim vào các phiên bản không thể thay đổi để các chỉnh sửa ngược dòng không bao giờ phá vỡ vai trò sản xuất một cách âm thầm và mỗi phạm vi gói có thể gọi tập hợp con công cụ của nó một cách độc lập trên DM, trò chuyện nhóm và trình kích hoạt."
  - q: "Tại sao không có nút \"Trò chuyện mới\" trong Web DM của nhân viên AI?"
    a: "Trong KIKO, mỗi bộ dữ liệu (không gian làm việc, thành viên, nhân viên AI) chia sẻ một Cuộc hội thoại Web DM liên tục, phản ánh mối quan hệ làm việc liên tục với một đồng nghiệp thực sự. Các công việc nhiều bước dài hơn được chia thành các Nhiệm vụ nền có thể lưu trữ và theo dõi riêng lẻ."
---

Việc hiểu **8 đối tượng cốt lõi** trong **KIKO (KIKONOW, `kikoteam.com`)** cho phép bạn cấu trúc nhân viên kỹ thuật số AI giống như một bộ phận thực sự — với ranh giới vai trò rõ ràng, quyền truy cập công cụ có ít đặc quyền nhất và chuyển giao có thể kiểm tra được.

## 1. Lớp cấu hình: Xác định Nhân viên AI

```mermaid
flowchart LR
    Agent["AI Employee (Agent)"] --> Model["Model Config (ModelProfile)"]
    Agent --> Prompt["Role Instructions (systemPrompt)"]
    Agent --> Scope["Employee-Level Usage Scope"]
    Agent --> PkgA["CapabilityPackage A (e.g. Daily Reports)"]
    Agent --> PkgB["CapabilityPackage B (e.g. Release Ops)"]

    PkgA --> Skill1["Skill (Version-Pinned Dir)"]
    PkgA --> Plugin1["MCP Plugin + Allowed Tool Subset"]
    PkgA --> PkgScope["Scenario Scope: DM / Group / Trigger"]

    Agent --> Auth["Plugin Account Auth (PluginAuth)"]
    Plugin1 -.->|"Shared account across packages"| Auth
```

| Đối tượng | Mô tả | Đặc điểm chính |
| :--- | :--- | :--- |
| **Không gian làm việc** | Ranh giới cách ly tổ chức và dữ liệu | Ba vai trò thành viên (`owner` / `admin` / `member`); sở hữu mô hình, nhân viên, nhiệm vụ và mẫu |
| **Tác nhân (Nhân viên AI)** | Đồng đội hợp tác dựa trên vai trò | Giữ tên, hình đại diện, hướng dẫn vai trò, tham chiếu mô hình và các ràng buộc kênh; mỗi lần lưu sẽ tăng thêm một `config_version` có thể theo dõi |
| **Hồ sơ mô hình** | Điểm cuối LLM được chia sẻ Không gian làm việc | Hỗ trợ `Chat Completions`, `Responses` và `Anthropic Messages`; yêu cầu biên nhận thăm dò trực tiếp trước khi lưu |
| **Gói năng lực** | Đơn vị năng lực và ủy quyền nguyên tử | Gói các tập hợp con công cụ Skill và MCP được ghim theo phiên bản với phạm vi **DM / trò chuyện nhóm / trình kích hoạt ** độc lập |
| **Skill** | Thư mục SOP được chuẩn hóa | Sử dụng `SKILL.md` làm điểm vào, tùy chọn với `scripts/`, `templates/` và `references/`; được lưu trữ trong các phiên bản bất biến |
| **Plugin MCP** | Đầu nối hệ thống kinh doanh bên ngoài | Kết nối qua HTTP/HTTPS MCP từ xa; hỗ trợ `none`, API Key/Bearer và OAuth 2.0 |

> [!NOTE]
> **Tài khoản dùng chung, phạm vi công cụ độc lập**: Nếu cả hai Gói năng lực trên cùng một nhân viên AI đều đính kèm plugin GitHub MCP thì chúng sẽ sử dụng lại một thông tin xác thực tài khoản (`PluginAuth`), trong khi Gói A chỉ có thể cho phép tra cứu PR chỉ đọc và Gói B cho phép tạo Sự cố trong nhóm phát hành được chỉ định.

## 2. Lớp thời gian chạy: Cuộc trò chuyện và nhiệm vụ song song

| Đối tượng | Mô tả | Ranh giới vòng đời |
| :--- | :--- | :--- |
| **Cuộc trò chuyện** | Chuỗi trò chuyện liên tục với nhân viên | Một Web DM cố định cho mỗi không gian làm việc, thành viên và nhân viên; cuộc trò chuyện nhóm và chuỗi Feishu (Lark) giữ các bối cảnh riêng biệt |
| **Nhiệm vụ** | Đơn vị nền nhiều bước độc lập | Bị ràng buộc với `Session` của chính nó; hỗ trợ thẻ tiến trình, đầu vào tiếp theo, dừng, lưu trữ và tải xuống tệp kết quả bất biến |
| **Yêu cầu của con người** | Cổng phê duyệt Phê duyệt thủ công | Di chuyển nhiệm vụ vào `requires_action` và tạm dừng an toàn; sau khi người phê duyệt phản hồi, việc thực thi **tiếp tục diễn ra trên Nhiệm vụ/Phiên ban đầu** |
| **WorkItem** | Phiếu bàn giao nhân viên chéo | Đóng gói các mục tiêu, ghi chú tiến độ và các tệp được ghim đã được phê duyệt vào `Assignment` cho nhân viên cấp dưới — **không chia sẻ các phiên hoặc thông tin đăng nhập riêng tư** |
| **Không gian tác vụ** | Thư mục làm việc bị cô lập bởi khóa doanh nghiệp | Quyền `Grant` rõ ràng kiểm soát nhân viên AI nào có thể chạy các tác vụ trong cùng khóa doanh nghiệp không gian làm việc |

## 3. Luồng thời gian thực và ngữ nghĩa trạng thái

Giao diện người dùng KIKO đăng ký các luồng **SSE (Server-Sent Events)** có cùng nguồn gốc đáng tin cậy và hợp nhất các ảnh chụp nhanh thông báo và công cụ theo thứ tự trình tự nghiêm ngặt, tuân theo ba nguyên tắc chống gây hiểu lầm:

1. **Được chấp nhận ≠ Đã hoàn thành**: Việc chấp nhận trình kích hoạt Webhook, đưa ra lệnh dừng hoặc kết thúc một `Turn` không bao giờ được coi là hoàn thành nhiệm vụ kinh doanh;
2. **Kết quả thực thi ≠ Phân phối kênh**: Khi tác vụ nền hoàn tất việc tạo báo cáo nhưng việc đăng lên nhóm IM tạm thời không thành công, cả hai trạng thái đều được hiển thị riêng biệt và các tệp kết quả vẫn có thể tải xuống được trong trung tâm tác vụ;
3. **Đã lưu cấu hình ≠ Kết nối trực tuyến**: Thẻ kênh hiển thị **Đã lưu cấu hình**, **Đã xác minh thông tin xác thực**, **Kết nối trực tuyến** và dấu thời gian gửi/nhận chính hãng mới nhất một cách độc lập.
