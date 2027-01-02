# Tài liệu tham khảo Agent API

HTTP API cục bộ và máy chủ MCP của OpenBar dùng chung một danh mục công cụ. Mọi công cụ trong `tools/list` của MCP đều khả dụng qua HTTP.

Bật API cục bộ tại **Cài đặt > API cục bộ** (**Settings > Local API**). Cổng mặc định là `19836`.

## Giao diện công cụ dùng chung

| Endpoint HTTP | Kết quả |
| --- | --- |
| `GET /api/tools` | Cùng tên công cụ, mô tả và schema đầu vào như `tools/list` của MCP |
| `POST /api/tools/{name}` | Kết quả của công cụ được gọi |

Gửi tham số của công cụ dưới dạng đối tượng JSON với `Content-Type: application/json`. MCP dùng cùng đối tượng này trong `tools/call.arguments`. HTTP trả về kết quả trực tiếp; MCP bọc kết quả trong `content` và `structuredContent`.

Danh mục công cụ là tài liệu chuẩn cho các tham số được chấp nhận và các công cụ hiện có. Công cụ mới đăng ký sẽ xuất hiện trên cả hai giao thức.

```http
POST /api/tools/pine_read
Content-Type: application/json
Authorization: Bearer YOUR_LOCAL_API_KEY

{"name":"my-indicator"}
```

## Khả năng hỗ trợ

| Nhóm chức năng | Công cụ |
| --- | --- |
| Trạng thái biểu đồ và nến | `chart_state`, `chart_bars`, `history_bars` |
| Chọn biểu đồ và cài đặt | `chart_list`, `chart_update` |
| Biểu đồ đang hoạt động và cuộn tới thời điểm | `chart_select`, `chart_goto` |
| Phát lại nến (Bar replay) | `replay_start`, `replay_step`, `replay_state`, `replay_stop` |
| Ảnh biểu đồ và CSV | `chart_snapshot`, `chart_export` |
| Phân tích thị trường | `footprint`, `gex_report`, `derivatives`, `liquidations`, `liquidation_levels` |
| Script Pine | `pine_read`, `pine_write` |
| Công cụ vẽ | Xem [Tài liệu tham khảo Drawing API](agent-drawing.vi.md) |
| Cảnh báo giá | `alert_create` |
| Ghi chú | `notes_list`, `notes_create` |

Các công cụ biểu đồ thao tác trên tab hiện tại của cửa sổ chính. `chart_list` liệt kê các biểu đồ đang mở và các thực thể chỉ báo, bao gồm cả các ô tạm ẩn theo bố cục. ID biểu đồ là chỉ mục trong cửa sổ đó; hãy truy vấn lại sau khi đổi bố cục hoặc tab. Các yêu cầu vẽ có thể chỉ định rõ biểu đồ.

## Mức độ phơi nhiễm Gamma (GEX)

`gex_report` báo cáo mức độ phơi nhiễm mô phỏng của quyền chọn BTC hoặc ETH trên Deribit, không phải vị thế thực tế của nhà tạo lập thị trường.
Quyền chọn mua (call) tính dương và quyền chọn bán (put) tính âm. OI được chuẩn hóa theo đơn vị tài sản cơ sở (gồm cả hệ số nhân hợp đồng). Mô hình gamma lãi suất bằng 0 loại bỏ các quyền chọn đã đáo hạn, đặt sàn thời gian đáo hạn còn lại tối thiểu 1 giờ và báo cáo mức phơi nhiễm USD trên mỗi 1% biến động giá giả định.

Các trường hiện có `gexAtPriceUsdPer1Pct`, `indexPrice`, `levels` và trường tùy chọn `zeroGammaPrice` được giữ nguyên. `zeroGammaPrice` là điểm đảo dấu từ âm sang dương gần nhất được lấy mẫu. Giá tham chiếu lấy theo chỉ số đại diện của nhà cung cấp (hoặc giá cơ sở của kỳ hạn gần nhất nếu không có); các mức giá thực hiện dùng giá cơ sở riêng của từng kỳ hạn.

Mảng `scenarios` mới bao gồm toàn bộ chuỗi quyền chọn và từng nhóm kỳ hạn không rỗng. Mỗi mục chứa mức phơi nhiễm có dấu và tổng tuyệt đối tại giá tham chiếu chung, độ nhạy IV ±10% tương đối tại mức giá đó, các điểm cắt được lấy mẫu theo cả hai chiều và số lượng quyền chọn còn hiệu lực / bị giới hạn sàn 1 giờ. Phạm vi lấy mẫu là ±30% quanh giá tham chiếu, bước 0.25%; các điểm cắt hẹp hơn có thể bị bỏ sót. OI và IV đánh dấu được giữ cố định qua các kịch bản giá. Đây là các ước tính độ nhạy, không phải dự báo. `settledOptionsExcluded` đếm số dòng bị loại khỏi định giá.

## Chọn biểu đồ và phát lại nến

`chart_select` đưa một biểu đồ đang hiển thị trong bố cục thành biểu đồ đang hoạt động, giống như khi nhấn chuột vào nó. `chart_goto` cuộn một biểu đồ mà không đổi biểu đồ đang hoạt động. Tham số `time` chấp nhận Unix mili-giây, RFC 3339 hoặc ngày giờ cục bộ như `2026-12-02 09:30`, đọc theo `timezone` (tên IANA) hoặc múi giờ của biểu đồ.

```json
{"time": "2026-12-02 09:30", "timezone": "America/New_York"}
```

`replay_start` với thời điểm này chỉ hiển thị các nến đã đóng trước mốc đó. Khi bật đồng bộ **Phát lại** (**Replay**) của bố cục, biểu đồ các thị trường khác sẽ chạy theo tới cùng thời điểm. `replay_step` nhận `bars` (số âm để lùi) hoặc `time`, tối đa 300 nến mỗi lần gọi, và `stepped` trong kết quả cho biết đã dịch chuyển bao nhiêu nến.

| Kết quả | Ý nghĩa |
| --- | --- |
| `until`, `untilTime` | Thời điểm đóng của cây nến mới nhất đang hiển thị, theo Unix ms và RFC 3339 |
| `loading` | Nến cũ hơn vẫn đang tải; gọi lại `replay_state` |
| `charts[].role` | `lead`, `following` hoặc `live` |

Các lệnh có thể xung đột với thao tác của người dùng sẽ bị từ chối kèm lý do:

- `chart_select`, `replay_start` và `chart_update` sang thị trường khác khi đang có hộp thoại mở.
- `chart_select` hoặc `chart_update` sang thị trường khác và mọi `replay_start` khi thanh giao dịch thật đang mở.
- `replay_start` và `replay_stop` khi thao tác đó làm mất các giao dịch thử hoặc lệnh đang mở trong phát lại. Chỉ truyền `discardTrades: true` sau khi người dùng đồng ý.

`POST /api/chart` chính là `chart_update` và có cùng quy tắc từ chối. Chỉ thay đổi khung thời gian luôn được phép.

Thời điểm trước cây nến đầu tiên của thị trường sẽ trả về lỗi kèm thời gian đã đọc. Trong chế độ phát lại, `chart_bars`, `chart_export`, `chart_snapshot` và `footprint` dừng ở thời điểm phát lại; còn `lastPrice` trong `chart_state`, `history_bars` và các công cụ phái sinh thì không.

## Script Pine

| Công cụ MCP | Alias HTTP | Hành vi |
| --- | --- | --- |
| `pine_read` | `GET /api/pine?name=NAME` | Đọc một script và mã nguồn của nó; bỏ trống `name` để liệt kê danh sách |
| `pine_write` | `POST /api/pine` | Biên dịch và lưu script, hoặc chỉ biên dịch kiểm tra |

Cả hai alias cũng khả dụng qua `/api/tools/{name}`.

`name` của script là tên tệp không có đuôi `.pine`. `title` trả về là tiêu đề khai báo trong `indicator()` hoặc `strategy()`.

Các công cụ Pine yêu cầu `Authorization: Bearer YOUR_LOCAL_API_KEY` trên cả HTTP và MCP. Quy định này áp dụng cho `/api/pine`, `/api/tools/pine_read` và `/api/tools/pine_write`. Khóa nằm trong lệnh kết nối MCP sao chép từ trang cài đặt. Yêu cầu HTTP không có khóa hợp lệ sẽ trả về `401`. Không có công cụ nào khác yêu cầu khóa này.

Việc lưu script cũng yêu cầu bật và xác nhận **Cho phép AI sửa script** (**Allow AI to modify scripts**) trong cài đặt của OpenBar. Thao tác đọc và `check_only` không cần quyền này.

```json
{
	"name": "my-indicator",
	"source": "//@version=6\nindicator(\"My indicator\", overlay=true)\nplot(close)\n",
	"check_only": true
}
```

`check_only: true` chỉ biên dịch mà không lưu. Lỗi biên dịch sẽ báo vị trí dòng/cột và giữ nguyên tệp đã lưu. Lưu thành công sẽ giữ bản cũ trong thư mục `backup` của thư mục script và cập nhật các biểu đồ đang dùng script đó.

Các script đang dùng cho giao dịch thật, gửi tín hiệu hoặc đang mở trong trình soạn thảo vẫn giữ nguyên các hạn chế bảo vệ trên cả hai giao thức.

## Ảnh và CSV

`chart_snapshot` trả về PNG dạng `{ "mimeType": "image/png", "data": "BASE64" }`. MCP đồng thời kèm theo một khối nội dung ảnh.

`GET /api/snapshot.png` trả về PNG thô. `GET /api/export.csv` trả về CSV thô. Các công cụ dùng chung trả về kết quả có cấu trúc cho client trên cả hai giao thức.

## Các đường dẫn HTTP hiện có

Các endpoint `state`, `bars`, `history`, `chart`, `drawing`, `alert`, `notes`, PNG và CSV vẫn tiếp tục hoạt động, dùng chung phần xử lý với giao diện công cụ.

## Lỗi

Tham số không hợp lệ sẽ thất bại trước khi lưu thay đổi. HTTP trả về mã trạng thái lỗi và nội dung JSON lỗi. MCP báo lỗi qua kết quả công cụ. Tên công cụ HTTP không tồn tại trả về `404`.

Khi truy vấn lịch sử thành công một phần, HTTP trả về `400` nhưng vẫn giữ lại `bars` đã tải, thông tin phân trang và đối tượng `error` có cấu trúc. MCP trả về cùng dữ liệu với `isError: true`.

Kích thước yêu cầu giới hạn ở 1 MiB. Mã nguồn Pine giới hạn ở 256 KiB. API chỉ lắng nghe trên loopback (`127.0.0.1`).
