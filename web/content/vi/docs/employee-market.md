---
title: "Kho nhân viên AI và các mẫu chính thức"
seoTitle: "Mẫu vị trí chính thức và cách tùy chỉnh nhân viên AI"
description: "Tìm hiểu 7 mẫu vị trí tích hợp trong bản mã nguồn mở, 4 mẫu thương mại điện tử trên KIKO Cloud, bộ lọc và 12 trường cấu hình mẫu tùy chỉnh."
directAnswer: "Kho nhân viên AI có mẫu chính thức và mẫu riêng của không gian làm việc. Bản mã nguồn mở có 7 vị trí. KIKO Cloud có 11 vị trí, bao gồm thiết kế, vận hành, tăng trưởng và hỗ trợ khách hàng thương mại điện tử. Bạn có thể triển khai từng mẫu qua ba bước."
category: marketplace
order: 1
updatedAt: "2026-12-11"
publishedAt: "2026-12-06"
translationKey: employee-market
tags: ["Kho nhân viên AI", "Mẫu vai trò", "Thương mại điện tử Nhân viên AI", "Thông số mẫu"]
keywords: ["Mẫu nhân viên AI", "vai trò của nhân viên kỹ thuật số", "Chuyên viên phân tích dữ liệu kinh doanh AI", "Trợ lý phát hành phần mềm AI", "thương mại điện tử nhân viên AI"]
related:
  - /vi/docs/quickstart/
  - /vi/docs/skills-and-mcp/
  - /vi/blog/ai-employee-workflow-cases/
faq:
  - q: "Tại sao phiên bản tự triển khai mã nguồn mở bao gồm 7 mẫu trong khi KIKO Cloud có 11 mẫu?"
    a: "Theo mặc định, danh mục mẫu nguồn mở có 7 mẫu nền tảng đa ngành. Thị trường kikoteam.com được lưu trữ liên tục ươm tạo và xuất bản các mẫu vai trò dọc — bắt đầu với 4 mẫu thương mại điện tử chính thức vào tháng 12 năm 2026 với tổng số là 11 mẫu."
  - q: "Tôi có thể tùy chỉnh các hướng dẫn và công cụ của nhân viên AI sau khi tạo nó từ mẫu không?"
    a: "Đúng. Trong quá trình tạo, các Gói năng lực đặt trước được xem trước ở chế độ chỉ đọc và được sao chép rõ ràng vào nhân viên mới của bạn. Sau đó, nhân viên được tách khỏi mẫu, do đó chủ sở hữu và quản trị viên không gian làm việc có thể chỉnh sửa hướng dẫn vai trò, hoán đổi mô hình, thêm hoặc xóa CapabilityPackages và liên kết các kênh IM bất cứ lúc nào."
  - q: "Làm cách nào để chia sẻ nhân viên AI được tinh chỉnh tốt với các thành viên không gian làm việc khác?"
    a: "Mở Kho nhân viên AI -> Mẫu Không gian làm việc để đóng gói một nhân viên đã được chứng minh dưới dạng mẫu được tiêu chuẩn hóa (với phần giữ chỗ {{parameter}}). Bản sao mẫu không bao giờ bao gồm thông tin xác thực tài khoản riêng tư bên ngoài hoặc ánh xạ nhận dạng kênh, giúp việc sử dụng lại được an toàn."
---

**Kho nhân viên AI** là trang đích mặc định sau khi đăng nhập vào **KIKO (KIKONOW, `kikoteam.com`)**. Nó biến các SOP vận hành đã được chứng minh thành các mẫu có thể tái sử dụng chỉ bằng một cú nhấp chuột để các nhóm không phải soạn thảo lời nhắc và nối dây công cụ từ đầu.

Các mẫu được sắp xếp theo phân loại **Ngành → Tập trung vai trò** hai cấp (6 ngành cốt lõi: `E-Commerce`, `Software Dev`, `Content & Marketing`, `Enterprise Services`, `Finance & Research`, `General Office`, cùng với 3 ngành mở rộng: `Manufacturing`, `Healthcare`, `Education`, chẳng hạn như `E-Commerce - Visual Design`, `E-Commerce - Operations` và `Software Dev - Full-Stack Engineer`) cùng với **thư viện thẻ đa chiều được kiểm soát** trải rộng trên 3 chiều (`Capabilities`, `Collaboration`, `Tools & Readiness`; 2–5 thẻ cho mỗi mẫu trên ít nhất 2 thứ nguyên khi xuất bản, với OR trong một thứ nguyên và AND trên nhiều thứ nguyên).

## 1. Bảy mẫu chính thức cốt lõi (Tích hợp đám mây + nguồn mở)

| Tên vai trò | Công nghiệp - Trọng tâm | Trách nhiệm cốt lõi | Sản phẩm bàn giao chính | Khả năng cài sẵn điển hình |
| :--- | :--- | :--- | :--- | :--- |
| **Chuyên viên phân tích dữ liệu kinh doanh** | Thương mại điện tử - Tăng trưởng & Phân tích | Hợp nhất Excel, xác thực công thức, đối chiếu thanh toán và các cuộc họp giao ban kinh doanh có thể chỉnh sửa | Phân tích SKU, tóm tắt KPI, bài học dự kiến buổi sáng | `Excel Merge & Formula Check` (`minimax-xlsx`), `Ledger Reconciliation` (`reconciliation`) |
| **Chuyên viên bản tin thị trường** | Tài chính & Nghiên cứu - Tóm tắt thị trường | Biên soạn tóm tắt chỉ số A-share và danh sách theo dõi từ dữ liệu trực tiếp cho ngày giao dịch gần nhất | Tóm tắt về ngày giao dịch, dấu thời gian và nguồn dữ liệu | `A-Share Market Close Brief` (`market-close`), `A-Share Quick Quote`, `10jqka A-Share Market Data` |
| **Điều phối viên công việc sau cuộc họp** | Văn Phòng Tổng Hợp - Họp & Hợp Tác | Trích xuất các quyết định, ngày đến hạn và chủ sở hữu từ ghi chú/việc cần làm có trích dẫn vào văn bản nguồn | Nhật ký quyết định, bảng việc cần làm, nhiệm vụ chưa được giao | Gói năng lực phân phối cốt lõi |
| **Biên tập viên vận hành nội dung** | Nội dung & Tiếp thị - Hoạt động nội dung | So sánh cạnh tranh từ các nguồn công khai, bản nháp cho WeChat/WeCom/email và các chỉnh sửa video ngắn | Thông báo nhóm, phần giới thiệu WeChat, sao chép biến thể, cắt MP4 | `Multi-Channel Content Draft` (`draft-content`), `Competitive & Industry Brief` (`competitive-brief`), `Video Editing & Assembly` (`video-editing`) |
| **Trợ lý theo dõi khách hàng** | Dịch vụ Doanh nghiệp - Bán hàng & Theo dõi | Chuẩn bị bản tóm tắt theo dõi tài khoản, gắn cờ các giao dịch bị đình trệ và lên kế hoạch cho các tuyến đường truy cập | Thẻ tài khoản, tin nhắn nháp, mở mục xác minh | `Fxiaoke CRM` (纷享销客 CRM), `Amap` (Bản đồ Gaode) |
| **Nhà phân tích phản hồi của người dùng** | Phát triển phần mềm - Sản phẩm & Nghiên cứu | Tổng hợp các sự cố định kỳ từ nhật ký hỗ trợ và biến các trường hợp đã giải quyết thành Câu hỏi thường gặp tiêu chuẩn | Bảng bằng chứng, chủ đề nhóm, hướng dẫn phỏng vấn | `User Feedback Synthesis` (`synthesize-research`), `Support FAQ Authoring` (`kb-article`) |
| **Trợ lý giao hàng kỹ thuật** | Nhà phát triển phần mềm - Phát hành và phân phối | Tạo các đánh giá PR, danh sách rủi ro và báo cáo phát hành hàng tuần từ các khác biệt và đầu ra thử nghiệm | Tóm tắt thay đổi, bảng kiểm thử, danh sách kiểm tra bàn giao | `GitHub PR Review` (`code-review`), `GitHub`, `Weekly Status & Risk Report` (`status-report`) |

## 2. Bốn mẫu chính thức về thương mại điện tử (Trực tiếp trên KIKO Cloud)

Bắt đầu từ `2026-12-06`, thị trường đám mây `kikoteam.com` chính thức đã bổ sung thêm 4 vai trò thương mại điện tử bán lẻ chuyên dụng - mỗi vai trò được xây dựng với ranh giới phê duyệt thủ công rõ ràng:

| ID | Tên vai trò | Công nghiệp - Trọng tâm | Trách nhiệm cốt lõi & Sản phẩm bàn giao | Ranh giới chính của phê duyệt thủ công (HITL) |
| :--- | :--- | :--- | :--- | :--- |
| `EC-01` | **Nhà thiết kế thương mại điện tử** | Thương mại điện tử - Thiết kế trực quan | Sản xuất hình ảnh cho hình ảnh nổi bật/phong cách sống của sản phẩm, chỉnh sửa, hoán đổi trang phục cho mô hình và video ngắn MP4 thương mại điện tử | Yêu cầu xác nhận số lượng hình ảnh/thời lượng video và số lượng tác giả ước tính trước khi chạy hàng loạt hình ảnh ( ≥4 hình ảnh) hoặc tạo video |
| `EC-02` | **Kỹ sư vận hành thương mại điện tử** | Thương mại điện tử - Hoạt động | Xây dựng các trang danh sách được tiêu chuẩn hóa (Excel/CSV) và kiểm tra danh mục trên toàn cửa hàng (liên kết bị hỏng, hình ảnh bị thiếu, giá bất thường, từ bị hạn chế, SKU trùng lặp); hỗ trợ kết nối mặt tiền cửa hàng qua MCP từ xa | **Xuất bản trực tiếp, thay đổi giá, chỉnh sửa hàng loạt hàng tồn kho và hủy niêm yết cần có sự chấp thuận của con người; mặc định lưu bản nháp** |
| `EC-03` | **Kỹ sư tăng trưởng thương mại điện tử** | Thương mại điện tử - Tăng trưởng & Phân tích | Ma trận so sánh đối thủ cạnh tranh, thẻ điểm SKU chiến thắng, sổ làm việc tính toán lại GMV/phễu chuyển đổi/ROI (Excel) và bản PPT hồi cứu | Việc điều chỉnh giá, thay đổi ngân sách quảng cáo và quyết định ra mắt sản phẩm cần có sự phê duyệt của trưởng nhóm vận hành |
| `EC-04` | **Chuyên gia hỗ trợ thương mại điện tử** | Thương mại điện tử - Hỗ trợ khách hàng | Bản nháp phản hồi trước khi bán, bảng phân loại yêu cầu song song, câu trả lời giảm leo thang, leo thang phức tạp cho con người và tuyển chọn Câu hỏi thường gặp; hỗ trợ IM gốc và bán vé từ xa MCP | **Hoàn tiền, gửi lại hàng, bồi thường bằng tiền mặt, chỉnh sửa địa chỉ/đơn hàng và những lời hứa ngoài chính sách cần có sự chấp thuận của con người** |

> [!TIP]
> `EC-02` (Kỹ sư vận hành thương mại điện tử) và `EC-04` (Chuyên gia hỗ trợ thương mại điện tử) làm việc vượt trội tại L1 bằng cách sử dụng bảng tính, bản nháp và cơ sở kiến thức được tiêu chuẩn hóa. Để kết nối trực tiếp với các cửa hàng cụ thể (chẳng hạn như Shopify, Youzan hoặc Douyin Shop) hoặc hệ thống OMS/bán vé tùy chỉnh, hãy đính kèm máy chủ HTTPS MCP từ xa trong **Tài nguyên → Plugin**.

## 3. Trình hướng dẫn ba bước và đặc tả mẫu tùy chỉnh

Việc tạo nhân viên AI từ bất kỳ mẫu nào đều thực hiện ba bước: **Thiết lập vai trò (tên, nhiệm vụ, thông số) → Mô hình và tích hợp → Xác nhận tạo**.

Khi soạn thảo các mẫu có thể sử dụng lại trong **Mẫu Không gian làm việc**, một mẫu tiêu chuẩn sẽ xác định **12 trường có cấu trúc**:

1. Tên vai trò
2. Tóm tắt vai trò
3. Công nghiệp sơ cấp
4. Trọng tâm vai trò (danh mục phụ)
5. Thẻ đa chiều (2–5 thẻ trên ít nhất 2 chiều khi xuất bản)
6. Đối tượng mục tiêu
7. Sản phẩm chính
8. Hướng dẫn vai trò (hỗ trợ các biến mẫu `{{parameter}}`)
9. Thông số vai trò
10. Khả năng cài sẵn (CapabilityPackages)
11. Yêu cầu về mô hình và tích hợp
12. Lời nhắc mẫu và sản phẩm bàn giao (tùy chọn)

> [!IMPORTANT]
> **Mẫu không bao giờ chứa thông tin xác thực nhạy cảm**: Cả Mẫu Không gian làm việc và Mẫu chính thức chỉ lưu trữ cấu trúc CapabilityPackage và khai báo phạm vi công cụ — không bao giờ lưu trữ mã thông báo tài khoản bên ngoài của nhân viên nguồn hoặc danh sách cho phép nhóm IM. Sau khi sao chép mẫu, quản trị viên không gian làm việc mục tiêu hoàn thành ủy quyền thông tin xác thực và lựa chọn nhóm.
