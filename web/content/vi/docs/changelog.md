---
title: "Nhật ký thay đổi"
seoTitle: "Nhật ký phát hành và các mốc phát triển của KIKO"
description: "Theo dõi các bản cập nhật của KIKO về sản phẩm, plugin MCP, mẫu nhân viên AI, tài liệu và blog."
directAnswer: "Các mốc phát hành công khai được sắp xếp từ mới đến cũ, bao gồm tài liệu và blog chính thức, bốn mẫu thương mại điện tử, plugin soạn nháp cho tài khoản WeChat chính thức, trung tâm tác vụ và cộng tác cùng tín dụng dùng mô hình."
category: deployment
order: 3
updatedAt: "2026-12-06"
publishedAt: "2026-12-06"
translationKey: changelog
tags: ["Nhật ký thay đổi", "phát hành", "Cập nhật sản phẩm"]
keywords: ["Nhật ký thay đổi của KIKO", "Ghi chú phát hành KIKONOW", "Cập nhật nhân viên AI"]
related:
  - /vi/docs/overview/
  - /vi/docs/employee-market/
  - /vi/docs/skills-and-mcp/
faq:
  - q: "Tôi có thể kiểm tra lịch sử cam kết mã nguồn chi tiết ở đâu?"
    a: "Toàn bộ lịch sử cam kết nguồn mở và ghi chú phát hành được lưu trữ tại https://github.com/unrealm-ai/kikonow. Các yêu cầu về tính năng và báo cáo lỗi đều được hoan nghênh thông qua GitHub Issues."
---

Trang này theo dõi các mốc quan trọng trong **KIKO (KIKONOW, `kikoteam.com`)** dành cho người dùng không gian làm việc và nhà khai thác tự triển khai. Để biết các thay đổi nguồn ở cấp độ cam kết, hãy xem [Lịch sử kho lưu trữ GitHub](https://github.com/unrealm-ai/kikonow).

## 2026-12

- **Ra mắt trung tâm tài liệu và blog công khai (`/docs/`, `/blog/`, `/en/docs/`, `/en/blog/`)**
  - Đã gửi một tài liệu và trang blog được kết xuất trước tĩnh không phụ thuộc vào JS bao gồm khởi động nhanh, các khái niệm cốt lõi, thị trường mẫu, kết nối lâu dài IM, quản trị Skill/MCP, phê duyệt thủ công và triển khai sản xuất;
  - Mỗi trang công khai đều tự động xuất bản bản sao `.md` văn bản thuần túy, JSON-LD tiêu chuẩn (`TechArticle`, `HowTo`, `BlogPosting`, `FAQPage`, `BreadcrumbList`), liên kết `hreflang`, nguồn cấp dữ liệu RSS 2.0 và `sitemap.xml`, `llms.txt` và `llms-full.txt` được cập nhật tự động.
- **Nền tảng kỹ thuật SEO/GEO/AEO**
  - Đã thêm `robots.txt`, thẻ Đồ thị mở xã hội (`1200×630`) và lược đồ phân định thực thể thống nhất; đã loại bỏ phản hồi Soft 404 trên backend để các tuyến không xác định trả về HTTP `404` chính hãng.
- **4 Mẫu chính thức về thương mại điện tử mới trên KIKO Cloud Marketplace (7 → 11)**
  - Đã xuất bản `EC-01 E-Commerce Designer`, `EC-02 E-Commerce Operations Engineer`, `EC-03 E-Commerce Growth Engineer` và `EC-04 E-Commerce Support Specialist`, mỗi loại đều có kết quả bàn giao rõ ràng và ranh giới phê duyệt HITL tích hợp.
- **Plugin dự thảo tài khoản chính thức của WeChat & Tác nhân bên ngoài MCP**
  - Đã thêm tích hợp hộp nháp Tài khoản chính thức WeChat vào danh mục plugin chính thức, hỗ trợ liên kết nhiều tài khoản trên mỗi CapabilityPackage và quản lý thống nhất các tài khoản xã hội riêng tư;
  - Đã thêm điểm cuối truy cập không gian làm việc MCP cho các tác nhân bên ngoài;
  - Đã thêm hiển thị hoạt động phiên phụ theo thời gian thực vào thẻ tác vụ hội thoại.

## 2026-11

- **Nâng cấp Trung tâm Cộng tác & Nhiệm vụ (2026-11-20)**
  - Hợp nhất điều hướng **Nhiệm vụ** bên trái thành bốn chế độ xem: **Bản ghi nhiệm vụ**, **Bảng WorkItem**, **Đang chờ phê duyệt** và **Không gian nhiệm vụ**; tăng cường cách ly quyền truy cập phê duyệt của con người để chỉ người phê duyệt được chỉ định hoặc thành viên có quyền truy cập đọc vào tác vụ nguồn mới có thể xem chi tiết đầy đủ và gửi câu trả lời.
- **Kho nhân viên AI & Tín dụng mẫu chính thức (2026-11-18)**
  - Ra mắt **Kho nhân viên AI** làm điểm vào không gian làm việc mặc định, hỗ trợ trình hướng dẫn tạo 3 bước trên các mẫu được quản lý chính thức và mẫu không gian làm việc;
  - Giới thiệu proxy mô hình được lưu trữ trên nền tảng (`modelproxy`) và thanh toán tín dụng thống nhất;
  - Đã hoàn thành bộ chọn thành viên/nhóm hợp nhất (`PlatformIdentityPicker`), cấu hình sử dụng hợp nhất của nhân viên (`usage-config`), ủy quyền thư mục TaskSpace và giải quyết nhóm mục tiêu an toàn cho trình kích hoạt tự động hóa.
- **Các trang web DM cố định và các luồng sự kiện SSE đáng tin cậy (17-11-2026)**
  - Ra mắt tính năng nối lại luồng SSE đáng tin cậy được đánh số theo thứ tự với tính năng hợp nhất ảnh chụp nhanh công cụ và thông báo theo thứ tự, cho phép trò chuyện trên nền trước không bị chặn trong khi chạy tác vụ nền, cùng với 6 loại thẻ ủy nhiệm nhiệm vụ và kết xuất Markdown an toàn.
