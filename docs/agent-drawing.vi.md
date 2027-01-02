# Tài liệu tham khảo Drawing API

HTTP API cục bộ và máy chủ MCP công khai toàn bộ các công cụ vẽ đã đăng ký trong giao diện OpenBar. Khi thêm một công cụ vẽ vào giao diện, công cụ đó cũng tự động xuất hiện trong danh mục API và endpoint tạo hình vẽ.

Bật API cục bộ tại **Cài đặt > API cục bộ** (**Settings > Local API**). Địa chỉ mặc định là `http://127.0.0.1:19836`. Trang cài đặt cung cấp sẵn lệnh kết nối MCP.

## Các thao tác

| Công cụ MCP | Endpoint HTTP | Kết quả |
| --- | --- | --- |
| `drawing_tools` | `GET /api/drawing/tools` | Các công cụ hiện có, số điểm neo, tọa độ neo, trường kiểu áp dụng và schema kiểu |
| `drawing_create` | `POST /api/drawing` | Hình vẽ vừa tạo và ID của nó |
| `drawing_list` | `GET /api/drawing` | Danh sách hình vẽ đã lọc, tổng số lượng, trạng thái biểu đồ và số đo tính toán |
| `drawing_update` | `PATCH` hoặc `PUT /api/drawing` | Cập nhật hình vẽ hiện có theo ID |
| `drawing_delete` | `DELETE /api/drawing` | Xóa hình vẽ hiện có theo ID |
| `drawing_clear` | `POST /api/drawing/clear` | Xóa toàn bộ hình vẽ của thị trường đích |
| `drawing_copy` | `POST /api/drawing/copy` | Nhân bản hình vẽ với ID mới, dùng độ lệch của giao diện |
| `drawing_select` | `POST /api/drawing/select` | Chọn một hình vẽ, tùy chọn mở hộp thoại cài đặt |
| `drawing_reorder` | `POST /api/drawing/reorder` | Thay đổi thứ tự hiển thị (lớp) |
| `drawing_undo`, `drawing_redo` | `POST /api/drawing/undo`, `POST /api/drawing/redo` | Hoàn tác / làm lại trên lịch sử vẽ của biểu đồ đích |
| `drawing_state` | `POST /api/drawing/state` | Đọc hoặc đặt trạng thái ẩn và khóa toàn cục |
| `drawing_defaults` | `GET` hoặc `POST /api/drawing/defaults` | Đọc, đặt hoặc đặt lại kiểu mặc định đã lưu của một công cụ |
| `drawing_measure` | `POST /api/drawing/measure` | Đo giữa hai điểm neo mà không lưu hình vẽ |

Mọi công cụ cũng khả dụng qua `POST /api/tools/{name}` với cùng tham số như MCP. Xem [Tài liệu tham khảo Agent API](agent-api.vi.md).

Mặc định các yêu cầu áp dụng lên biểu đồ đang hoạt động. Hình vẽ tạo ra dùng cơ chế hiển thị, lưu trữ, chỉnh sửa và hoàn tác thông thường của biểu đồ. Chuyển khung thời gian vẫn giữ nguyên các điểm neo theo dấu thời gian.

Thước đo tạm thời không để lại hình vẽ đã lưu và không phải một loại hình vẽ.

## Yêu cầu tạo hình vẽ

Gửi yêu cầu HTTP với `Content-Type: application/json`. `drawing_create` của MCP nhận cùng các trường chuẩn sau:

```json
{
	"kind": "trend",
	"points": [
		{"time": 1798243200000, "price": 80000},
		{"time": 1798329600000, "price": 82500}
	],
	"style": {
		"color": "#FF9800",
		"width": 2,
		"style": 1,
		"text": "Resistance",
		"extR": true
	}
}
```

| Trường | Ý nghĩa |
| --- | --- |
| `kind` | Loại công cụ trả về từ `drawing_tools` |
| `points` | Các điểm neo theo thứ tự trong danh mục công cụ |
| `points[].time` | Thời gian mở nến theo Unix mili-giây |
| `points[].price` | Một mức giá hữu hạn |
| `style` | Cài đặt kiểu tùy chọn mô tả trong `styleSchema` |
| `symbol` | Mã chính xác của một biểu đồ đang mở |
| `chartId` | Chỉ mục biểu đồ (đánh số từ 1) từ `chart_list` trong tab hiện tại của cửa sổ chính; `0` chọn biểu đồ đang hoạt động của cửa sổ đó |
| `pane` | Loại chỉ báo để vẽ trong khung phụ chỉ báo, ví dụ `rsi` |
| `paneId` | ID thực thể chỉ báo chính xác từ `chart_list` |

Các công cụ cố định số điểm yêu cầu đúng số điểm đã đăng ký. Cọ vẽ (`brush`) và đường dẫn (`path`) nhận nhiều điểm. Danh mục công cụ cung cấp số điểm tối thiểu và tọa độ bắt buộc của từng điểm neo.

Một yêu cầu nhận tối đa 10.000 điểm neo và 1 MiB JSON. Các tọa độ tùy chọn bị bỏ qua sẽ dùng thời gian và giá đóng cửa của cây nến hiển thị cuối cùng.

Đường ngang cần giá. Đường dọc và Anchored VWAP cần thời gian. Hầu hết các điểm neo khác cần cả hai. Vị thế Long và Short dùng các điểm neo theo thứ tự: điểm vào, chốt lời, cắt lỗ và cạnh phải.

`symbol` chọn biểu đồ khớp đang hoạt động hoặc biểu đồ khớp duy nhất đang mở. Nếu có nhiều biểu đồ khớp, cần truyền `chartId`. Nếu truyền cả `symbol` và `chartId`, chúng phải khớp nhau; yêu cầu vẽ không bao giờ tự chuyển mã thị trường.

Bỏ qua `pane` và `paneId` để vẽ trên nến chính. Nếu một loại chỉ báo có nhiều khung phụ, hãy dùng `paneId`. Công cụ vị thế, Anchored VWAP và Volume Profile phạm vi cố định dùng dữ liệu nến nên không thể đặt trong khung chỉ báo.

## Chỉnh sửa và chọn hình vẽ

Thao tác cập nhật dùng `id` hiện có cùng một hoặc nhiều trường `points`, `style`, `text`, `color`, `pane` hoặc `paneId`. Giá trị bỏ qua được giữ nguyên. Hình vẽ giữ nguyên ID và `kind`.

`drawing_reorder` nhận `move` là `front`, `forward`, `backward` hoặc `back`. `drawing_select` nhận `id` và tùy chọn `openSettings`. Truyền `id` bằng `0` để bỏ chọn.

`drawing_state` nhận các giá trị boolean tùy chọn `hidden` và `locked`. Chúng điều khiển công tắc toàn cục và giữ nguyên cờ riêng của từng hình vẽ.

## Liệt kê và số đo

`drawing_list` nhận `symbol`, `chartId`, `id`, `kind`, `paneId`, `offset`, `limit` và `detail`. `paneId: 0` chọn hình vẽ trên nến. `limit: 0` trả về mọi kết quả khớp. Kết quả gồm `total` trước khi phân trang và `state` với `canUndo`, `canRedo`, `selectedId`, `hidden` và `locked`.

Mỗi hình vẽ gồm `pane` và `paneId` đã lưu, `effectiveVisible`, `effectiveLocked`, `selected` và toàn bộ `style` đã lưu. `effectiveVisible` tính đến cả công tắc toàn cục, thiết lập hiển thị theo khung thời gian và trạng thái khả dụng của khung chỉ báo.

Các hình vẽ được hỗ trợ có thêm `metrics`: khối lượng vị thế và giá trị rủi ro/lợi nhuận; giá trị Anchored VWAP và các dải độ lệch; POC, VAH, VAL của Volume Profile; số đo khoảng giá/ngày; và giá trị, độ dốc của đường. Các số đo này dùng các nến đang hiển thị và tôn trọng chế độ phát lại.

Anchored VWAP trả về giá trị mới nhất. `detail: true` bổ sung giá trị tại mọi cây nến (`series`) và các `bins` của từng Volume Profile. Dữ liệu trả về sẽ lớn nên hãy dùng kèm `id`.

Số đo vị thế gồm giá hiện tại và lãi/lỗ hiện tại. `value` của đường dùng trục hiện tại ở cây nến hiển thị cuối cùng, nội suy logarit trên trục log. `slopePerBar` và `slopePerMs` là tốc độ thay đổi giá thô giữa các điểm neo; `angleDegrees` là góc hiển thị trên màn hình biểu đồ hiện tại.

`drawing_measure` nhận hai điểm neo đầy đủ thời gian/giá. Nó trả về thay đổi giá và phần trăm, số nến có dấu, thời lượng tính bằng mili-giây và tổng khối lượng. Thao tác này không làm thay đổi hình vẽ đã lưu hay thước đo trên giao diện.

## Kiểu dáng (Styles)

`styleSchema` xuất phát từ cấu trúc lưu trữ của hình vẽ, gồm màu sắc giao diện, độ dày nét, kiểu nét, chữ, nền tô, kéo dài, các mức Fibonacci, tính khối lượng vị thế, hiển thị và khóa. Định danh và điểm neo nằm ngoài `style`.

Các cài đặt bị bỏ qua giữ mặc định đã lưu của công cụ. Giá trị `false` và `0` truyền tường minh sẽ được áp dụng.

| Cài đặt | Giá trị |
| --- | --- |
| `color`, `fill`, `textColor` | Chuỗi màu hex |
| `style` | `0` nét liền, `1` nét đứt, `2` nét chấm |
| Cài đặt ba trạng thái như `back`, `mid`, `labels` | `0` mặc định công cụ, `1` bật, `2` tắt |
| `levels` | Mảng `{ "v": số, "c": màu hex, "off": boolean }` |

Truy vấn danh mục công cụ để xem schema đầy đủ hiện tại. Các trường kiểu lưu trữ mới sẽ tự động lộ diện qua schema đó.

Mỗi công cụ cũng có `styleFields` liệt kê các trường kiểu nó sử dụng. `styleSchema` mô tả chi tiết trường; `drawing_defaults` trả về mặc định đã lưu.

`drawing_defaults` dùng `action: "get"`, `"set"` hoặc `"reset"`. Bỏ `kind` khi `get` để đọc mặc định của mọi công cụ. `set` yêu cầu `kind` và `style`; `reset` khôi phục mặc định dựng sẵn của công cụ đó. Thay đổi mặc định áp dụng cho các hình vẽ mới. Định danh, điểm neo, nội dung chữ, khóa, ẩn và thứ tự lớp không lưu vào mặc định công cụ.

## Yêu cầu HTTP kiểu cũ

Các yêu cầu `hline`, `text` và `trend` trước đây vẫn được hỗ trợ:

```json
{"kind":"hline","price":82500,"color":"#FF9800","text":"Resistance"}
```

```json
{"kind":"trend","price":79000,"price2":83000}
```

Yêu cầu kiểu cũ chấp nhận `time` và `time2`. Bỏ qua dấu thời gian sẽ giữ hành vi mặc định trước đây. Hãy dùng `points` cho các công cụ vẽ khác.

Không kết hợp `points` với các trường kiểu cũ `price`, `price2`, `time` hoặc `time2`.

## Lỗi

Loại công cụ không tồn tại, số điểm không hợp lệ, thiếu tọa độ bắt buộc và giá trị kiểu sai sẽ thất bại trước khi lưu bất kỳ hình vẽ nào. HTTP trả về phản hồi lỗi. MCP trả về `isError: true` kèm nội dung lỗi.

Thao tác sửa đổi hình vẽ và đổi mặc định tạm thời không khả dụng khi hộp thoại cài đặt của một hình vẽ đang được chỉnh sửa. Lỗi sẽ yêu cầu đóng hộp thoại đó trước. Hộp thoại cài đặt chung của ứng dụng không chặn việc tạo hình vẽ.
