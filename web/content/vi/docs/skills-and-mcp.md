---
title: "Gói năng lực, Skill và plugin CLI, MCP"
seoTitle: "Hướng dẫn sử dụng 15 Skill, 3 plugin CLI và 12 plugin MCP"
description: "Tìm hiểu 15 Skill, 3 plugin CLI và 12 plugin MCP chính thức, cách nhập Skill riêng và kết nối với máy chủ MCP từ xa qua HTTPS."
directAnswer: "KIKO hỗ trợ nhập Skill từ tệp ZIP, kho GitHub công khai hoặc tệp Markdown. Bạn có thể kết nối máy chủ MCP qua HTTPS mà không cần xác thực hoặc dùng khóa API, mã Bearer hay OAuth 2.0. Các tài nguyên được cố định phiên bản trong gói năng lực trước khi gán cho nhân viên AI."
category: capabilities
order: 1
updatedAt: "2026-12-22"
publishedAt: "2026-12-06"
translationKey: skills-and-mcp
tags: ["MCP", "Skill", "Gói năng lực", "Feishu MCP", "Fxiaoke CRM", "GitHub"]
keywords: ["Các plugin MCP", "Feishu MCP", "DingTalk MCP", "Fxiaoke CRM MCP", "Gói Skill", "Các plugin KIKO"]
related:
  - /vi/docs/core-concepts/
  - /vi/docs/employee-market/
  - /vi/docs/security-governance/
faq:
  - q: "KIKO có thể kết nối với các máy chủ MCP nội bộ, được xây dựng tùy chỉnh của chúng tôi không?"
    a: "Đúng. Mở Tài nguyên -> Plugin, nhấp vào Thêm plugin và cung cấp phương thức xác thực và điểm cuối HTTP/HTTPS MCP từ xa. Khi triển khai trên máy chủ riêng, cho phép rõ ràng các mạng con mạng riêng trong Quản trị nền tảng → Tích hợp; địa chỉ loopback và link-local bị chặn vĩnh viễn."
  - q: "Nếu tôi cập nhật Skill, các tác vụ đang chạy có thay đổi hành vi đột ngột không?"
    a: "Không. Xuất bản Skill luôn tạo ra một thư mục phiên bản không thể thay đổi. Các gói năng lực đính kèm vẫn được ghim vào phiên bản bị ràng buộc của chúng, vì vậy các phiên lịch sử và trong chuyến bay sẽ giữ nguyên ảnh chụp nhanh ban đầu của chúng. Các phiên bản mới chỉ có hiệu lực cho các tác vụ trong tương lai sau khi quản trị viên nâng cấp và lưu gói một cách rõ ràng."
  - q: "Thông tin xác thực plugin MCP có thể được chia sẻ trên không gian làm việc hoặc tách biệt trên mỗi nhân viên AI không?"
    a: "Cả hai đều được hỗ trợ. KIKO cung cấp Kết nối chia sẻ Không gian làm việc và Tài khoản dành riêng cho nhân viên. Thông tin xác thực được xác thực thông qua khởi tạo trực tiếp và công cụ/danh sách thăm dò trước khi lưu trữ được mã hóa và không bao giờ bị lặp lại trong bản rõ sau khi lưu."
---

Trong **KIKO (KIKONOW, `kikoteam.com`)**, **Skill** xác định *cách* công việc nên được thực hiện (tiêu chuẩn, danh sách kiểm tra và tập lệnh), **MCP Plugin** cung cấp *có thể tiếp cận các hệ thống bên ngoài* nào và **CapabilityPackage** ghim cả hai vào các phiên bản bất biến và cấp quyền truy cập trong phạm vi kịch bản cho nhân viên AI.

## 1. Mười lăm Skill chính thức được tích hợp sẵn

Mỗi Skill là một thư mục tiêu chuẩn được neo bởi tệp `SKILL.md` cấp cao nhất, được đóng gói tùy chọn với `scripts/` (Python, Bash, v.v.), `templates/` và `references/`:

| sên | Tên chính thức | Danh mục | Các sản phẩm bàn giao và trường hợp sử dụng điển hình |
| :--- | :--- | :--- | :--- |
| `status-report` | Báo cáo tình trạng và rủi ro hàng tuần | Cộng tác | Báo cáo hàng tuần có cấu trúc bao gồm tiến độ, rủi ro, yếu tố cản trở và kế hoạch tuần tới |
| `minimax-xlsx` | Hợp nhất Excel & Kiểm tra công thức | Thị trường & Dữ liệu | Hợp nhất nhiều trang, căn chỉnh cột, xác minh công thức và báo cáo hoạt động |
| `reconciliation` | Đối chiếu sổ cái | Thị trường & Dữ liệu | Kiểm tra chéo hai báo cáo hoặc sổ cái, xuất ra các mục và tóm tắt phương sai |
| `market-close` | Tóm tắt thị trường A-Share Đóng | Thị trường & Dữ liệu | Đánh giá đóng cửa thị trường được đánh dấu thời gian được xây dựng từ chỉ số trực tiếp và báo giá cổ phiếu |
| `synthesize-research` | Tổng hợp phản hồi của người dùng | Nghiên cứu | Trích xuất các điểm yếu định kỳ và nhu cầu của cụm từ các cuộc phỏng vấn, yêu cầu hoặc đánh giá |
| `competitive-brief` | Tóm tắt về cạnh tranh và ngành | Nghiên cứu | So sánh định vị sản phẩm, thay đổi tính năng và sự thay đổi thị trường công cộng |
| `tavily-search` | Tìm kiếm và xác minh web Tavily | Nghiên cứu | Tra cứu web công cộng đa nguồn và xác minh thực tế nhiều nguồn |
| `kb-article` | Hỗ trợ Câu hỏi thường gặp | Bán hàng & Dịch vụ | Chuyển đổi nhật ký hỏi đáp và khắc phục sự cố đặc biệt thành các bài viết cơ sở kiến thức được tiêu chuẩn hóa |
| `draft-content` | Bản nháp nội dung đa kênh | Hoạt động nội dung | Soạn bài đăng và tin nhắn cho Tài khoản chính thức của WeChat, cộng đồng, WeCom hoặc email |
| `pptx-generator` | Trình tạo PPT trình bày | Hoạt động nội dung | Tạo các bản trình bày có cấu trúc và có thể chỉnh sửa |
| `video-editing` | Chỉnh sửa & lắp ráp video | Hoạt động nội dung | Cắt và kết hợp video, hình ảnh và âm thanh đã tải lên (giới hạn 32 MiB cho mỗi tệp) thành MP4 có thể tải xuống |
| `ffmpeg-media` | Kiểm tra và chuyển đổi phương tiện | Nội dung | Kiểm tra luồng bằng ffprobe và chuyển mã bằng FFmpeg |
| `github-files` | Tệp kho lưu trữ GitHub | Kỹ thuật | Đọc một tập tin với gh và lưu nó vào dự án |
| `feishu-bot` | Hoạt động ứng dụng Feishu | văn phòng | Xem trước và gửi yêu cầu dưới dạng ứng dụng tùy chỉnh |
| `code-review` | Đánh giá PR GitHub | Kỹ thuật | Kiểm tra sự khác biệt đối với các trường hợp khó khăn, lỗi và tuân thủ quy ước |

### Kích hoạt CLI trong gói năng lực

Thêm plugin CLI chính thức vào gói của nhân viên để bao gồm Skill phù hợp. Việc chỉ định riêng Skill chỉ cung cấp hướng dẫn. Lệnh chạy trong thư mục dự án của môi trường thử nghiệm và hỗ trợ cả đường ống (pipe) lẫn đường dẫn tương đối.

- **FFmpeg** không yêu cầu tài khoản. Yêu cầu nhân viên kiểm tra thời lượng và luồng âm thanh của video.
- **GitHub CLI** sử dụng mã thông báo truy cập cá nhân GitHub.com dành riêng cho nhân viên. Git và gh dùng chung mã PAT đó. Chỉ cấp những quyền cần thiết trong các mục Contents, Issues và Pull requests trên kho đích. GitHub MCP vẫn là một plugin riêng biệt.
- **Feishu CLI** dùng App ID và App Secret của ứng dụng tùy chỉnh. Nền tảng lấy mã truy cập cấp tổ chức (tenant token) cho ứng dụng. Cấp cho ứng dụng các quyền cần thiết và quyền truy cập tài liệu. Nếu nhân viên cũng có liên kết kênh Feishu, `lark-cli` sẽ sử dụng ứng dụng được gói hoạt động chỉ định. Việc cấp proxy kênh bị bỏ qua cho lượt đó.

Nhiều gói có thể tham chiếu cùng một phiên bản Skill. Nếu hai Skill khác nhau có cùng tên kỹ thuật hoặc hai gói ghim các phiên bản khác nhau của cùng một Skill, hãy xóa tham chiếu xung đột hoặc căn chỉnh các phiên bản trong các gói được kích hoạt của nhân viên.

**Chỉ sử dụng trong môi trường đáng tin cậy.** Theo mặc định, tiến trình Bash mới, các tập lệnh và tiến trình con của nó đều có thể đọc tất cả mã truy cập CLI được cấp. Nếu thiếu thông tin xác thực bắt buộc, lệnh sẽ không chạy. Với tác vụ cục bộ, hãy yêu cầu nhân viên đặt `without_cli_credentials=true` trong `bash_start` để bỏ qua việc cấp mã cho tiến trình đó. Các tệp đăng nhập hiện có vẫn được giữ nguyên. Việc ngắt kết nối sẽ chặn cấp mã mới. Nếu mã truy cập bị lộ, hãy thu hồi hoặc thay thế mã tại nhà cung cấp.

### Bốn cách để nhập Skill tùy chỉnh

Trong **Tài nguyên → Skill**, quản trị viên không gian làm việc có thể thêm Skill thông qua:

1. **Tải lên kho lưu trữ ZIP**: Giữ nguyên bố cục thư mục hoàn chỉnh (`SKILL.md`, `scripts/`, `templates/`, `references/`);
2. **Nhập kho lưu trữ GitHub công khai**: Chỉ định URL kho lưu trữ, nhánh/thẻ (`ref`) và thư mục con để xác thực và lấy ảnh chụp nhanh bất biến;
3. **Nhập tệp đánh dấu**: Lý tưởng cho các SOP `SKILL.md` một tệp nhẹ;
4. **Trình chỉnh sửa nội tuyến**: Tác giả và lặp lại trực tiếp bên trong trình duyệt.

## 2. Mười hai plugin MCP chính thức và tiện ích mở rộng tùy chỉnh

Trong **Tài nguyên → Plugin**, các plugin chính thức được tích hợp sẵn rơi vào nhóm không xác thực và được kết nối với tài khoản:

| Nhóm | Plugin chính thức | Tích hợp điển hình |
| :--- | :--- | :--- |
| **Không xác thực (2)** | `A-Share Quick Quote`, `Exa Public Web Search` | Sẵn sàng sử dụng mà không cần khóa API - đính kèm với CapabilityPackage và truy cập phạm vi |
| **Văn phòng & Hợp tác (3)** | `Feishu Docs`, `DingTalk To-Do`, `Tencent Meeting Transcripts` | Đọc/ghi tài liệu & wiki, lấy bản ghi cuộc họp, đồng bộ hóa các việc cần làm đa nền tảng |
| **Kinh doanh & Kỹ thuật (4)** | `Fxiaoke CRM` (纷享销客 CRM), `GitHub`, `WeChat Official Account`, `Amap` (Bản đồ Gaode) | Theo dõi giao dịch/tài khoản, quy trình PR/Phát hành, quản lý hộp thư nháp WeChat, lập kế hoạch lộ trình tham quan |
| **Dữ liệu & Tìm kiếm (3)** | `10jqka A-Share Market Data`, `Zhipu Web Search`, `Tavily Web Search` | Truy vấn dữ liệu thị trường sâu và xác minh web trực tiếp đa công cụ |

> [!TIP]
> **Khả năng đa phương thức mặc định của nền tảng (tùy chọn trên KIKO Cloud)**: Bên cạnh các plugin Skill và MCP ở trên, KIKO Cloud còn bao gồm các khả năng **chuyển văn bản thành hình ảnh chính thức** và **chuyển văn bản thành video chính thức** được tích hợp sẵn. Đối với các công việc đa phương thức kéo dài hoặc có nhiều tín dụng, hãy định cấu hình hướng dẫn vai trò để trình bày bảng phân cảnh và chi phí tín dụng ước tính để con người phê duyệt trước khi tạo hàng loạt.

### Chế độ xác thực cho máy chủ HTTPS MCP từ xa

| Chế độ xác thực | Khi nào nên sử dụng |
| :--- | :--- |
| `none` | Điểm cuối chỉ đọc công khai hoặc điểm cuối nội bộ được kiểm soát mà không cần xác thực |
| `api_key` / `bearer` | Hỗ trợ kết nối chia sẻ không gian làm việc hoặc tài khoản dành riêng cho nhân viên; thông tin xác thực được mã hóa ở trạng thái lưu trữ và được `backend` đưa vào khi chạy |
| `oauth` (OAuth 2.0) | Ủy quyền OAuth dựa trên trình duyệt trực tiếp trên trang chi tiết nhân viên với tính năng làm mới mã thông báo tự động (ví dụ: GitHub) |

## 3. Gán tài nguyên cho Nhân viên AI

1. Mở tab **Gói năng lực & Ủy quyền** của nhân viên mục tiêu và tạo hoặc chỉnh sửa Gói năng lực (không thể gắn trực tiếp các công cụ rời bên ngoài gói).
2. Chọn các plugin Skill được yêu cầu (tự động được ghim vào phiên bản mới nhất của chúng) và các plugin MCP, sau đó chỉ đánh dấu **tập hợp con công cụ tối thiểu** cần thiết.
3. Định cấu hình các danh sách cho phép và danh sách từ chối riêng biệt trong các bối cảnh **DM**, **trò chuyện nhóm** và **kích hoạt** (**từ chối được ưu tiên**).
4. Lưu để áp dụng ngay cho các cuộc hội thoại và nhiệm vụ mới. Việc thu hồi tài khoản plugin sẽ ảnh hưởng đến mọi CapabilityPackage tham chiếu đến nó, trong khi vẫn cho phép quản trị viên tự chỉnh sửa hoặc vô hiệu hóa các gói đó.
