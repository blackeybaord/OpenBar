<div align="center">

<img src="work/assets/icon.png" width="128" height="128" alt="Biểu tượng ứng dụng OpenBar">

# OpenBar

**Ứng dụng biểu đồ máy tính mã nguồn mở tốt nhất thay thế TradingView (Windows, macOS &amp; Linux)**

[English](README.md) · [简体中文](README.zh-CN.md) · **Tiếng Việt** · [Website](https://margbug01.github.io/OpenBar/) · [Trang tiếng Trung](https://margbug01.github.io/OpenBar/zh.html) · [Tải bản mới nhất](https://github.com/margbug01/OpenBar/releases/latest) · [Nhật ký thay đổi](CHANGELOG.md)

[![Windows 10 / 11](https://img.shields.io/badge/Windows-10%20%2F%2011-23272e?style=flat-square&logo=windows&logoColor=white)](https://github.com/margbug01/OpenBar/releases/latest)
[![macOS 13+ Apple Silicon and Intel](https://img.shields.io/badge/macOS-13%2B%20Apple%20Silicon%20%7C%20Intel-23272e?style=flat-square&logo=apple&logoColor=white)](https://github.com/margbug01/OpenBar/releases/latest)
[![Linux x64](https://img.shields.io/badge/Linux-x64-23272e?style=flat-square&logo=linux&logoColor=white)](https://github.com/margbug01/OpenBar/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-23272e?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![UI MyGo](https://img.shields.io/badge/UI-MyGo-15624a?style=flat-square)](https://github.com/egoist/mygo)
[![License MIT](https://img.shields.io/badge/license-MIT-15624a?style=flat-square)](LICENSE)
[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/candle)

<img src="docs/screenshots/en/hero.webp" width="900" alt="Giao diện OpenBar v0.10.0 sáng và tối hiển thị nến BTC/USDT, MA, Volume, MACD, cảnh báo, phát lại nến và danh sách theo dõi">

</div>

> **OpenBar** (tên cũ là Candle tới bản v0.6.1) là phần mềm máy tính nguyên bản miễn phí, mã nguồn mở thay thế TradingView cho Windows 10/11, macOS 13+ (Apple Silicon và Intel) và Linux (x64). Được biên dịch trực tiếp bằng Go + MyGo không cần Electron hay WebView, không bắt đăng nhập, không gói thuê bao và không cần API key sàn cho dữ liệu công khai, OpenBar tích hợp 8 loại biểu đồ (gồm Heikin Ashi, Renko và Baseline), 39 chỉ báo và chiến lược dựng sẵn (gồm VPVR, SMC, Mô hình nến, Phân kỳ RSI và Kênh hồi quy tuyến tính), chỉ báo Pine Script v5/v6 và backtest `strategy()`, 30 công cụ vẽ (gồm Anchored VWAP và tính khối lượng rủi ro/lợi nhuận), so sánh phần trăm đa mã, toàn bộ 41 bố cục nhiều biểu đồ, cảnh báo giá chạy nền trên máy tính, Phát lại nến (Bar Replay) kèm giao dịch thử, bộ lọc kỹ thuật danh sách theo dõi, sổ lệnh L2 tiền mã hóa trực tiếp, ghi chú biểu đồ, xuất CSV và HTTP API loopback tùy chọn cho AI Agent cục bộ trong một tệp thực thi gọn nhẹ (5.5 MB macOS DMG / 7.2 MB Windows ZIP).

## Mục lục

- [Vì sao OpenBar là lựa chọn thay thế TradingView Desktop tốt nhất](#vì-sao-openbar-là-lựa-chọn-thay-thế-tradingview-desktop-tốt-nhất)
- [Thị trường & nguồn dữ liệu hỗ trợ](#thị-trường--nguồn-dữ-liệu-hỗ-trợ)
- [Tính năng cốt lõi](#tính-năng-cốt-lõi)
- [OpenBar với TradingView Desktop](#openbar-với-tradingview-desktop)
- [Ảnh chụp màn hình](#ảnh-chụp-màn-hình)
- [Tải xuống & bắt đầu nhanh](#tải-xuống--bắt-đầu-nhanh)
- [Phím tắt & điều khiển](#phím-tắt--điều-khiển)
- [Chỉ báo dựng sẵn & Pine Script](#chỉ-báo-dựng-sẵn--pine-script)
- [Giới hạn đã biết](#giới-hạn-đã-biết)
- [Câu hỏi thường gặp (FAQ)](#câu-hỏi-thường-gặp-faq)
- [Phát triển, kiểm thử & phát hành](#phát-triển-kiểm-thử--phát-hành)
- [Lời cảm ơn & giấy phép](#lời-cảm-ơn--giấy-phép)

---

## Vì sao OpenBar là lựa chọn thay thế TradingView Desktop tốt nhất

Phần lớn các ứng dụng "thay thế TradingView" hoặc chỉ bọc một tab trình duyệt nặng nề trong Electron, hoặc khóa các tính năng cơ bản (bố cục nhiều biểu đồ, >2 chỉ báo, phát lại nến trong ngày, nhiều cảnh báo) sau gói trả phí hàng tháng, hoặc bỏ qua hoàn toàn Pine Script. **OpenBar** giải quyết cả ba vấn đề ngay ở tầng ứng dụng máy tính nguyên bản:

- **Không khóa tính năng biểu đồ cốt lõi**: Toàn bộ 41 bố cục nhiều biểu đồ (2 đến 8 khung), 8 loại biểu đồ (Nến, Nến rỗng, Heikin Ashi, Renko, Biểu đồ thanh (Bars), Đường, Vùng, Baseline), không giới hạn số chỉ báo đồng thời (39 chỉ báo dựng sẵn gồm VPVR và chiến lược), đủ 12 khung thời gian (`1m` đến `1M`) cùng khung tùy chỉnh (`6m`, `90m`, `2D`…), so sánh phần trăm đa mã, Phát lại nến toàn bộ lịch sử kèm giao dịch thử, backtest Pine `strategy()`, bộ lọc kỹ thuật, sổ lệnh L2 trực tiếp và cảnh báo giá máy tính chạy nền đều miễn phí theo giấy phép MIT.
- **Tốc độ ứng dụng gốc**: Biên dịch bằng Go + MyGo không có Chromium hay WebView. Trong bài đo chuẩn không giao diện với 3.000 cây nến và 28 chỉ báo dựng sẵn bật cùng lúc, tính toán lại toàn bộ chỉ mất ~9 ms và mỗi tick trực tiếp cập nhật tăng dần trong ~5 µs.
- **Pine Script v5/v6 + thao tác chuẩn TradingView**: Kéo thả, cuộn thu phóng, đồng bộ đường gióng, Anchored VWAP, tính khối lượng vị thế theo rủi ro/lợi nhuận, cờ 5 màu danh sách theo dõi, danh sách tùy chỉnh, tìm kiếm toàn cục <kbd>⌘K</kbd>, giữ Shift kéo thước đo và Cây đối tượng đều khớp thao tác TradingView. Bạn có thể dán chỉ báo và chiến lược Pine Script từ bảng tạm hoặc chạy script cục bộ qua thư mục `indicators/`.
- **Nhỏ gọn, riêng tư, ưu tiên cục bộ**: 5.5 MB bản DMG cho macOS Apple Silicon và 7.2 MB bản ZIP cho Windows x64, không tài khoản, không cần API key sàn, không thu thập dữ liệu, cập nhật delta ký Ed25519 (~1.3 đến 1.6 MB mỗi bản phát hành) và HTTP API loopback `127.0.0.1` tùy chọn cho script cục bộ và AI Agent.

---

## Thị trường & nguồn dữ liệu hỗ trợ

OpenBar gộp **11 nhóm tài sản toàn cầu** vào một khung tìm kiếm tức thì (<kbd>⌘K</kbd> hoặc gõ thẳng trên biểu đồ) và một danh sách theo dõi tùy biến:

| Thị trường | Ví dụ mã | Nguồn dữ liệu công khai | Độ trễ & hành vi |
|---|---|---|---|
| **Tiền mã hóa Spot** | `BTCUSDT`, `BYBIT:ETHUSDT`, `MEXC:SOLUSDT`, `GATE:BTC_USDT` | Binance (`data-api.binance.vision`), Bybit v5, MEXC, Gate v4 | WebSocket thời gian thực, hơn 1.300 cặp Spot Binance, tùy chỉnh mốc mở cửa ngày |
| **Hợp đồng vĩnh cửu USDT** | `BTCUSDT.P`, `BYBIT:BTCUSDT.P`, `MEXC:ETHUSDT.P`, `GATE:BTC_USDT.P` | Binance (`fapi.binance.com`), Bybit, MEXC, Gate | Luồng thời gian thực kèm giá đánh dấu, Funding rate và đếm ngược thanh toán |
| **Hợp đồng tương lai CME** | `CME:NQ`, `CME:MNQ`, `CME:ES`, `CME:MES`, `CME:MGC`, `CME:MCL`, `CME:SI` | Nguồn công khai Yahoo Finance | Khớp lệnh sàn thật (trễ 10 phút) với chuyển đổi phiên **ETH / RTH** |
| **Hợp đồng tương lai Trung Quốc** | `SHFE:au`, `DCE:i`, `CZCE:SA`, `CFFEX:IF`, `INE:sc`, `GFEX:si`; kỳ hạn như `SHFE:au2606` | Dữ liệu Shinnytech (DIFF của TqSdk) | Thời gian thực, 77 sản phẩm của cả 6 sàn kèm phiên đêm; cần tài khoản Shinnytech (快期) miễn phí nhập tại Cài đặt › Nguồn dữ liệu; hỗ trợ cả nến giây 5s / 15s / 30s |
| **Ngoại hối (24 cặp)** | `FX:EURUSD`, `FX:USDJPY`, `FX:USDCNH`, `FX:USDRON` | Yahoo Finance (cặp chính, chéo, CNH/CNY/HKD và USD/EUR/GBP/CHF/CAD/JPY với RON) | Mốc ngày nửa đêm London, nến ngày dựng từ nguồn giờ (730 ngày), không có cột khối lượng |
| **Cổ phiếu Mỹ & ETF** | `US:NVDA`, `US:AAPL`, `US:QQQ` | Danh sách mã Nasdaq cục bộ + Yahoo Finance | Báo giá trong ngày, tìm kiếm cục bộ tức thì, biểu tượng công ty công khai |
| **Cổ phiếu A & Chỉ số Trung Quốc** | `SSE:600795`, `SSE:000001`, `SZSE:399006` | **Tự động / Eastmoney / Tencent / TDX** | Chọn nguồn trong Cài đặt › Nguồn dữ liệu; điều chỉnh giá trên thanh công cụ biểu đồ. Nến ngày trở lên mặc định điều chỉnh xuôi; TDX không điều chỉnh |
| **Cổ phiếu Đài Loan & TAIEX** | `TWSE:2330`, `TPEX:6488`, `TWSE:0050`, `TWSE:TAIEX` | Trang báo giá TWSE và TPEx + Yahoo Finance | Khoảng 2.400 cổ phiếu niêm yết/OTC và ETF, tìm theo mã hoặc tên tiếng Trung phồn/giản thể. Giá và nến mới nhất cập nhật mỗi 5 giây khi giao dịch. Lịch sử từ Yahoo; khối lượng tính theo cổ phiếu (không tính lô lẻ); không có chứng quyền |
| **Cổ phiếu Hồng Kông** | `HKEX:00700`, `HKEX:HSI`, `HKEX:HSTECH` | **Eastmoney chính + tự động dự phòng Tencent** | Giá điều chỉnh tiến khớp theo phiên giao dịch HKEX |
| **Hàn Quốc KOSPI & VIX** | `KRX:000660`, `CBOE:VIX` | Yahoo Finance | KOSPI trễ 20 phút, Cboe VIX trễ 15 phút |
| **Cổ phiếu Nhật Bản & Nikkei 225** | `TSE:7203`, `TSE:130A`, `TVC:NI225` | Yahoo Finance + tìm kiếm Eastmoney | Sở GDCK Tokyo trễ 20 phút, Nikkei 225 trễ 30 phút; tìm theo mã (`7203`) hoặc tên |
| **Cổ phiếu châu Âu & UCITS ETF** | `EURONEXT:MC`, `XAMS:ASML`, `XETR:SAP`, `XETR:VWCE`, `LSE:CSPX`, `SIX:NESN`, `MIL:RACE`, `BME:SAN` | Yahoo Finance | Euronext (Paris `EURONEXT:` ↔ `.PA`, Amsterdam `XAMS:` ↔ `.AS`, Brussels `XBRU:` ↔ `.BR`, Lisbon `XLIS:` ↔ `.LS`), Xetra `XETR:` ↔ `.DE`, LSE `LSE:` ↔ `.L`, SIX `SIX:` ↔ `.SW`, Borsa Italiana `MIL:` ↔ `.MI`, BME `BME:` ↔ `.MC`; trễ 15 phút, theo giờ địa phương từng sàn kèm tiền tệ trong chú giải; tìm theo tên (`nestle`, `vwce`) hoặc mã Yahoo (`SAP.DE`, `CSPX.L`) |
| **Dublin, Oslo & Athens** | `XDUB:RYA`, `XDUB:ISEQ`, `XOSL:EQNR`, `XOSL:OSEBX`, `ATHEX:ETE`, `ATHEX:GD` | Yahoo Finance | Euronext Dublin `XDUB:` ↔ `.IR` (8:00–16:30 EUR), Oslo Børs `XOSL:` ↔ `.OL` (9:00–16:20 NOK) và Athens `ATHEX:` ↔ `.AT` (10:30–17:20 EUR), trễ 15 phút; 70 cổ phiếu phổ biến cùng chỉ số ISEQ All Share, OSEBX và ATHEX Composite dựng sẵn. OPAP nay là Allwyn (`ATHEX:ALWN`) |
| **Sở GDCK Bucharest (BVB)** | `BVB:TLV`, `BVB:SNP`, `BVB:H2O`, `BVB:BET` | Yahoo Finance | Toàn bộ 276 cổ phiếu Romania trên Yahoo Finance, BET ETF và chỉ số BET, `BVB:` ↔ `.RO`; trễ 15 phút, 10:00–18:00 giờ Bucharest bằng RON |
| **Sở GDCK Warsaw (GPW)** | `GPW:PKO`, `GPW:XTB`, `GPW:CDR`, `GPW:WIG20` | Yahoo Finance | Mọi cổ phiếu Ba Lan trên Yahoo Finance, `GPW:` ↔ `.WA`, cùng các chỉ số WIG20, WIG, mWIG40 và sWIG80 (lịch sử 2 năm); trễ 15 phút, 9:00–17:05 giờ Warsaw bằng PLN |
| **Vốn hóa & thị phần Crypto** | `CRYPTOCAP:BTC.D`, `CRYPTOCAP:ETH.D`, `CRYPTOCAP:TOTAL`, `CRYPTOCAP:TOTAL2`, `CRYPTOCAP:TOTAL3` | Biểu đồ CoinMarketCap, không cần key | Khung 5 phút trở lên từ 2013 (ETH.D và TOTAL3 từ 10/2020); đơn vị tỷ USD. Không phải API chính thức nên có thể ngừng hoạt động; chưa có USDT.D và OTHERS |
| **Sở GDCK Dhaka (Bangladesh)** | `DSEBD:GP`, `DSEBD:BEXIMCO`, `DSEBD:DSEX`, `DSEBD:DS30` | API công khai [DSE Intelligence](https://stockchartbd.com/developers.php), từ dsebd.org | 408 cổ phiếu/quỹ và chỉ số DSEX, DS30, DSES, CDSET bằng BDT; chỉ có nến ngày, tuần, tháng từ 8/2024 |
| **CFD Exness** | `EXNESS:XAUUSD`, `EXNESS:EURUSD`, `EXNESS:BTCUSD` | Tài khoản Exness qua Exness Trader API 1.0.2 | Nến từ 1 giây (`S1`/`S5`/`S15`) trở lên; tick giá mua trực tiếp qua WebSocket có chữ ký; cấu hình tài khoản trong hộp thoại API sàn |
| **MetaTrader 5** | `MT5:EURUSD`, `MT5:US30.cash`, `MT5:#AAPL` | Nhà môi giới của bạn qua MT5 trên cùng máy Windows | Mọi mã của broker với nến và giá bid trực tiếp từ MT5; [cần chạy kèm một chương trình cầu nối nhỏ](#metatrader-5) |
| **Lịch sử cục bộ** | `HIST:NQ`, `HIST:EURUSD` | [Tệp dữ liệu phút của riêng bạn](#lịch-sử-cục-bộ) trên máy này | Xem biểu đồ và phát lại xa tới hết dữ liệu trong tệp; các khung lớn hơn tự tổng hợp từ nến phút. Không phải dữ liệu trực tiếp |

<details>
<summary>Mở rộng ghi chú nguồn dữ liệu, xử lý proxy và đường dẫn lưu trữ cục bộ</summary>

- **Hỗ trợ proxy hệ thống**: OpenBar tự động nhận cài đặt proxy hệ thống (Windows Network Proxy / macOS System Settings › Proxy) và biến môi trường `HTTPS_PROXY` / `HTTP_PROXY` mà không cần khởi động lại.
- **Proxy trong ứng dụng**: Cài đặt › Mạng cho phép đặt proxy riêng cho OpenBar (HTTP, HTTPS hoặc SOCKS5, tùy chọn đăng nhập). Áp dụng ngay khi xác nhận cho cả REST và WebSocket; mặc định theo hệ thống. Mật khẩu lưu trong kho thông tin xác thực hệ thống (tệp cài đặt trên Linux), không bao giờ xuất ra ngoài; chỉ đồng bộ có mã hóa khi đã đặt mật khẩu đồng bộ. Địa chỉ nội bộ máy tính và báo giá Tongdaxin không đi qua proxy.
- **Cổ phiếu Mỹ & biểu tượng**: Danh sách mã Nasdaq làm mới hàng tuần từ `www.nasdaqtrader.com` vào bộ nhớ đệm cục bộ; biểu tượng công ty tải từ Financial Modeling Prep; biểu tượng crypto lưu đệm từ tài nguyên công khai Binance.
- **Dự phòng tự động cổ phiếu A và Hồng Kông**: Báo giá `push2` và nến `push2his` của Eastmoney có thời gian hồi riêng. Khi Eastmoney lỗi hoặc vào thời gian hồi, Tencent (`web.ifzq.gtimg.cn`, `ifzq.gtimg.cn`, `qt.gtimg.cn`) sẽ cung cấp nến, cập nhật trực tiếp, báo giá và thông tin mã.
- **Nguồn cổ phiếu A**: Chọn Tự động, Eastmoney, Tencent Finance hoặc TDX trong menu **Cài đặt › Nguồn dữ liệu**. **OK** áp dụng và lưu nguồn cho mọi biểu đồ, nến trực tiếp và báo giá cổ phiếu A. **Hủy** giữ nguyên nguồn trước đó.
- **Nguồn cổ phiếu Mỹ**: Trong **Cài đặt › Nguồn dữ liệu**, chọn Tự động (ưu tiên Yahoo, chuyển tạm sang Sina khi lỗi) hoặc Sina Finance (luôn gọi Sina, không cần proxy ở Trung Quốc đại lục). Chỉ áp dụng cho mã `US:`.
- **Điều chỉnh giá cổ phiếu A**: Thanh công cụ biểu đồ có menu điều chỉnh giá (tiến, lùi, chưa điều chỉnh cho nến ngày trở lên của Eastmoney/Tencent; mặc định là điều chỉnh tiến). Đổi chế độ điều chỉnh không tự quy đổi các hình vẽ đã có.
- **TDX**: Dùng TCP trực tiếp, không hỗ trợ proxy HTTP và không giữ kết nối giữa các lần gọi. TDX thủ công hỏi mỗi 15 giây; HTTP và Tự động hỏi mỗi 5 giây (giãn 12 lần khi đóng cửa).
- **Hợp đồng tương lai Trung Quốc**: Đăng nhập dữ liệu Shinnytech bằng [tài khoản Shinnytech miễn phí](https://www.shinnytech.com/register-intro/) (Cài đặt › Nguồn dữ liệu). `SHFE:au` theo hợp đồng chính liên tục (`KQ.m@SHFE.au`); `SHFE:au2606` là kỳ hạn tháng đó. Mật khẩu lưu trong kho thông tin xác thực hệ thống (macOS Keychain, Windows DPAPI, Linux Secret Service) hoặc `settings.json` nếu không có.
- **Huy hiệu Trực tiếp / Trễ**: Chấm xanh **Trực tiếp** cho thị trường cập nhật ngay khi giao dịch và chấm hổ phách **Trễ X phút** cho các nguồn miễn phí đến muộn (CME 10 phút; Cboe VIX, LSE, B3, Euronext, Xetra, SIX, Borsa Italiana, BME, BVB, GPW, Athens 15 phút; KRX, TSE 20 phút; Nikkei 225, DXY 30 phút). Di chuột lên để xem nguồn và lý do.
- **Dùng API key Twelve Data riêng**: Trong **Cài đặt › Nguồn dữ liệu**, nhập API key [Twelve Data](https://twelvedata.com), nhấn **Kiểm tra kết nối** để xem gói và hạn mức hôm nay, rồi chọn **Ưu tiên cho ngoại hối và thị trường trễ**. Ngoại hối và cổ phiếu châu Âu, Nhật, Hàn, Brazil sẽ tải từ REST API của Twelve Data với lịch sử sâu hơn và huy hiệu chuyển sang **Trực tiếp**. Gói miễn phí hỗ trợ ngoại hối thời gian thực (800 lượt/ngày); các sàn khác cần gói trả phí.
- **Đường dẫn lưu trữ cục bộ**:
  - Cài đặt, danh sách theo dõi, hình vẽ, cảnh báo, bố cục: Windows `%APPDATA%\OpenBar\settings.json`, macOS `~/Library/Application Support/OpenBar/settings.json`, Linux `~/.config/OpenBar/settings.json`.
  - Bộ nhớ đệm biểu tượng & mã: Windows `%LOCALAPPDATA%\OpenBar`, macOS `~/Library/Caches/OpenBar`, Linux `~/.cache/OpenBar`.
  - Nến lịch sử được lưu đệm dưới `klines/` trong thư mục bộ nhớ đệm. Chỉ các mã trong danh sách theo dõi mới lưu nến; khi xóa khỏi mọi danh sách, bộ nhớ đệm được giữ 24 giờ. **Cài đặt › Quản lý bộ nhớ đệm** hiển thị dung lượng, cho phép xóa từng mã và đặt giới hạn mỗi tệp từ 1–1024 MiB (mặc định 10 MiB).

</details>

---

## Tính năng cốt lõi

### 1. 8 loại biểu đồ, 12 khung thời gian, so sánh đa mã & xem chi tiết trong ngày
- **8 loại biểu đồ**: Chuyển đổi giữa Nến, Nến rỗng, Heikin Ashi, Renko (tự động ATR(14) hoặc kích thước hộp tùy chỉnh), Biểu đồ thanh (Bars), Đường, Vùng và Baseline từ thanh trên cùng hoặc Cài đặt.
- **Đủ 12 khung thời gian cùng khung tùy chỉnh**: `1m`, `3m`, `5m`, `15m`, `30m`, `1h`, `2h`, `4h`, `12h`, `1d`, `1w`, và `1M` trong một menu với các khung yêu thích gắn sao ở trên cùng. Gõ trực tiếp số hoặc `3h`, `2D`, `2W`, `3M` trên biểu đồ để chuyển sang bất kỳ khung nào (phút 1–1440, giờ 1–24, ngày 1–365, tuần 1–52, tháng 1–12).
- **So sánh phần trăm đa mã**: Chồng thêm một hoặc nhiều mã từ bất kỳ nhóm tài sản nào lên biểu đồ chính, chuẩn hóa theo phần trăm lợi suất từ cây nến hiển thị đầu tiên.
- **Thu gọn gọn gàng khi cửa sổ hẹp**: Khi cửa sổ thu nhỏ, thanh trên tự ẩn dần các nhãn chữ theo độ rộng đo được nhưng vẫn luôn chừa khoảng trống để kéo cửa sổ.
- **Thu phóng giao diện toàn cục, xuất CSV & điều hướng nhanh**: Thu phóng toàn bộ giao diện bằng <kbd>⌘=</kbd>, <kbd>⌘-</kbd>, <kbd>⌘0</kbd>, menu Hiển thị hoặc xem trước trong Cài đặt. Thanh dưới hỗ trợ chọn nhanh khoảng thời gian (`1D 5D 1M 3M 6M YTD 1Y All`), Đi tới ngày (<kbd>Alt+G</kbd>) và đổi múi giờ. Thanh trên hỗ trợ hoàn tác/làm lại hình vẽ, chụp ảnh **PNG 2×** và xuất **CSV OHLCV** một chạm.
- **Biểu đồ trong ngày đa ngày**: Nhấn chuột phải vào cột nến ngày và chọn Mở biểu đồ trong ngày của ngày này (hoặc nhấn một lần nếu bật trong Cài đặt) để mở lớp phủ trong ngày kèm VWAP, giá đóng hôm trước, trục giá/phần trăm, chuyển ngày bằng <kbd>PageUp</kbd>/<kbd>PageDown</kbd> và cuộn chuột nối tối đa 10 ngày.

### 2. Danh sách theo dõi, Bộ lọc kỹ thuật, Sổ lệnh L2 trực tiếp & Tìm kiếm toàn cục
- **Danh sách theo dõi & chi tiết mã co giãn được**: Mặc định 380px, kéo đổi kích thước (280–640px), neo bên phải, nhiều cột bên dưới biểu đồ hoặc ẩn. Hỗ trợ sắp xếp 4 cột, xóa bằng <kbd>Delete</kbd> hoặc menu chuột phải, huy hiệu sàn CME/CN/HK, chỉ báo trễ `D` và thẻ chi tiết mã thu gọn được ở dưới cùng.
- **Cờ 5 màu, danh sách tùy chỉnh & tìm kiếm toàn cục**: Gắn cờ đỏ, xanh dương, xanh lá, cam hoặc tím và lọc từ tiêu đề. Tạo nhiều danh sách tùy chỉnh với các mục đặt tên riêng và kéo thả sắp xếp, chuyển nhanh mã bằng <kbd>Space</kbd>/<kbd>↓</kbd> và <kbd>Shift+Space</kbd>/<kbd>↑</kbd>, hoặc nhấn <kbd>⌘K</kbd> để tìm kiếm toàn cục.
- **Bộ lọc kỹ thuật danh sách theo dõi** (<kbd>Alt+S</kbd> hoặc menu Công cụ): Quét song song mọi mã trong danh sách đang chọn theo khung thời gian chỉ định, tính Wilder RSI(14), MACD(12,26,9), xu hướng EMA(20/50), khối lượng tương đối (RVOL), Bollinger(20,2) %B và xếp hạng tổng hợp Mua/Bán.
- **Sổ lệnh L2 tiền mã hóa trực tiếp** (<kbd>Alt+D</kbd> hoặc menu Công cụ): Mở thanh bên độ sâu L2 và đường độ sâu tích lũy thời gian thực cho Binance Spot/USD-M, Bybit Spot/Linear và Gate Spot/USDT. Hiển thị chênh lệch, tỷ lệ mất cân bằng mua/bán, tạo cảnh báo giá khi nhấn vào mức giá bất kỳ, và hỗ trợ **Ước tính giá khớp…** (tính VWAP khớp, chi phí so với giá giữa/giá tốt nhất trên ảnh chụp sổ lệnh).

### 3. 39 Chỉ báo & Chiến lược dựng sẵn, Pine Script v5/v6 & Backtest chiến lược
- **39 công cụ dựng sẵn chuẩn công thức TradingView**: 8 chỉ báo Go nguyên bản (MA, EMA, BOLL, MACD, RSI, KDJ, VOL và Volume Profile vùng hiển thị **VPVR** với POC, VAH/VAL 70%, tách khối lượng tăng/giảm) cùng 31 script Pine nhúng sẵn (gồm **Smart Money Concepts SMC**, **Mô hình nến**, **Phân kỳ RSI**, **Kênh hồi quy tuyến tính** kèm R², Vegas Tunnel, Chan Theory) và 3 chiến lược dựng sẵn.
- **Pine Script v5/v6 tự tải lại & backtest `strategy()`**: Dán chỉ báo hoặc chiến lược qua "Nhập từ bảng tạm", viết trong trình soạn thảo tô màu cú pháp hoặc thả tệp `.pine` vào thư mục `indicators/` để tự tải lại mỗi 1.5 giây. Mở **Backtest chiến lược** (<kbd>Alt+B</kbd>) để backtest từng nến không nhìn trước tương lai, đường vốn và Drawdown hai khung, danh sách lệnh nhấn vào nhảy thẳng tới nến trên biểu đồ.

### 4. 30 Công cụ vẽ, Anchored VWAP, Thước đo & Cây đối tượng
- **Công cụ vẽ lưu bền vững**: Đường xu hướng, tia, đường ngang/dọc/chữ thập, tia ngang, kênh song song, Pitchfork, hình chữ nhật 8 điểm nắm, Fibonacci thoái lui và mở rộng theo xu hướng 3 điểm, múi giờ Fibonacci, **Anchored VWAP (AVWAP)** (điểm neo kéo được, dải ±Nσ), khoảng giá, khoảng ngày, khoảng ngày & giá, chữ, Mũi tên lên/xuống, Chú thích, Cọ vẽ tự do và công cụ **Vị thế Long/Short** (tính khối lượng và PnL từ vốn tài khoản và % rủi ro). Có thể vẽ trực tiếp lên nến hoặc vào bất kỳ khung phụ chỉ báo nào (RSI, MACD…). Giữ Command trên macOS hoặc Ctrl trên Windows để đảo trạng thái nam châm tạm thời.
- **Thước đo & Cây đối tượng**: Nhấn thước đo ở thanh trái hoặc giữ <kbd>Shift</kbd>+kéo để đo nhanh mức thay đổi giá, số nến, thời lượng và khối lượng. Thanh trái hỗ trợ Giữ chế độ vẽ, Khóa tất cả hình vẽ và **Cây đối tượng** (<kbd>Alt+O</kbd>) để quản lý chỉ báo, hình vẽ, cảnh báo và thứ tự hiển thị (lớp) trong một hộp thoại.

### 5. Cảnh báo giá chạy nền & 41 bố cục nhiều biểu đồ
- **Cảnh báo giá máy tính**: Tạo cảnh báo qua nút `⊕` trên trục giá, chuột phải biểu đồ, nhấn mức giá sổ lệnh L2 hoặc <kbd>Alt+A</kbd>. Kéo đường cảnh báo ngay trên biểu đồ để đổi giá, hỗ trợ tối đa 4 điều kiện đồng thời (giá, chỉ báo hoặc điều kiện cảnh báo script), gửi thông báo hệ thống kèm âm thanh, email SMTP hoặc webhook. Cũng có thể gắn cảnh báo trực tiếp lên đường xu hướng hoặc tia.
- **41 bố cục nhiều biểu đồ**: Đủ 41 mẫu lưới TradingView (2 đến 8 khung) với thanh chia kéo được, phóng đại 1 khung, đồng bộ đường gióng/thời gian/mã/khung thời gian và lưu bố cục đặt tên.
- **Nhiều cửa sổ và nhiều màn hình**: Mở bất kỳ biểu đồ, tab, danh sách theo dõi hoặc bộ lọc nào sang cửa sổ riêng để kéo qua màn hình khác, hỗ trợ liên kết mã với cửa sổ chính và tự khôi phục vị trí khi mở lại.

### 6. Phát lại nến kèm giao dịch thử, Ghi chú biểu đồ & HTTP API cục bộ cho AI/Agent
- **Phát lại nến tương tác & giao dịch thử**: Nhấn **Phát lại** trên thanh trên để chọn cây nến cắt lịch sử, chạy tua tốc độ `0.5x`–`10x`, tiến/lùi từng bước (<kbd>Shift+→</kbd> / <kbd>Shift+←</kbd>) và đặt lệnh Mua, Bán, Đóng thử nghiệm với đường vị thế trên biểu đồ, đường vốn và báo cáo hiệu suất.
- **Ghi chú biểu đồ theo từng mã** (<kbd>Alt+N</kbd> hoặc menu Công cụ): Lưu ghi chú giao dịch kèm mốc thời gian, giá hiện tại và khung thời gian.
- **HTTP JSON API cục bộ tùy chọn cho AI/Agent**: Tắt theo mặc định. Bật trong **Cài đặt › API cục bộ** để lắng nghe chỉ trên loopback `127.0.0.1` (cổng mặc định `19836`). Hỗ trợ `GET /api/state`, `GET /api/bars`, `GET /api/history`, `GET /api/export.csv`, `GET /api/snapshot.png`, `POST /api/chart`, `POST /api/alert`, `POST /api/drawing`, `GET`/`POST /api/notes` và bộ công cụ MCP.
- **Công cụ vẽ cho AI**: Client MCP dùng `drawing_tools`, `drawing_create`, `drawing_list`; HTTP dùng `GET /api/drawing/tools`, `POST /api/drawing`, `GET /api/drawing`. Xem [Tài liệu tham khảo Drawing API](docs/agent-drawing.vi.md) và [Tài liệu tham khảo Agent API](docs/agent-api.vi.md).

`GET /api/bars` và `chart_bars` của MCP đọc các nến đã tải của biểu đồ đang hoạt động (tôn trọng phát lại). Để lấy dữ liệu cũ hơn, hãy dùng `GET /api/history` hoặc `history_bars` (tối đa 5000 nến/lần, mặc định 200; truyền `end=<nextEnd>` để phân trang lùi; thời hạn 20 giây mỗi yêu cầu).

---

### 7. Giao dịch tài khoản Binance, OKX và Bitget

Mở **Công cụ > API sàn** để cấu hình API key và secret (OKX và Bitget cần thêm Passphrase), chọn Spot hoặc Vĩnh cửu USDT và môi trường Live hoặc Demo. Có thể lưu nhiều tài khoản và chọn một tài khoản làm mặc định.

**Công cụ > Giao dịch thật** mở thanh giao dịch trực tiếp trên biểu đồ với lệnh thị trường/giới hạn, khối lượng cố định hoặc theo %, cắt lỗ/chốt lời, xem vị thế, lãi/lỗ chưa chốt, lệnh đang mở và lịch sử lệnh. Thông tin xác thực lưu tách biệt trong `trading/accounts.json` và khóa được bảo vệ trong kho thông tin xác thực hệ thống (macOS Keychain, Windows DPAPI, Linux Secret Service); chỉ đồng bộ khi bạn đặt mật khẩu đồng bộ trong **Cài đặt › Đồng bộ** (mã hóa Argon2id + AES-256-GCM trên máy trước khi gửi).

## OpenBar với TradingView Desktop

| Tiêu chí | OpenBar (v0.20.18) | TradingView Desktop (Gói miễn phí) |
|---|---|---|
| **Nền tảng & dung lượng** | Tệp nhị phân gốc Go + MyGo (5.5 MB macOS DMG / 7.2 MB Windows ZIP) | Vỏ Electron / Chromium nặng hơn |
| **Tài khoản & chi phí** | Mã nguồn mở MIT, miễn phí, không cần đăng nhập hay API key để xem biểu đồ, không quảng cáo | Yêu cầu tài khoản; tính năng nâng cao cần trả phí |
| **Đa biểu đồ & chỉ báo** | Đủ 41 bố cục (tới 8 khung), 39 chỉ báo dựng sẵn và không giới hạn số chỉ báo cục bộ | Gói miễn phí giới hạn số biểu đồ/tab và số chỉ báo/biểu đồ |
| **Loại biểu đồ, VPVR & so sánh** | 8 loại biểu đồ (gồm Heikin Ashi, Renko, Baseline), VPVR (POC/VAH/VAL), Anchored VWAP, so sánh % đa mã | Renko, Volume Profile (VPVR) và so sánh mở rộng yêu cầu gói trả phí |
| **Pine Script & backtest** | Chỉ báo Pine v5/v6 và backtest `strategy()` (`Alt+B`) với tự động tải lại thư mục cục bộ | Bộ máy Pine chính thức và thư viện cộng đồng đầy đủ |
| **Phát lại nến, Giao dịch thử & Cảnh báo** | Phát lại mọi khung thời gian kèm giao dịch thử và thông báo máy tính chạy nền | Phát lại trong ngày và nhiều cảnh báo máy chủ cần gói trả phí |
| **Bộ lọc & Sổ lệnh L2** | Bộ lọc kỹ thuật song song (`Alt+S`) và độ sâu L2 trực tiếp Binance/Bybit/Gate (`Alt+D`) | Có bộ lọc web; dữ liệu Level 2 DOM cần mua thêm |
| **API cục bộ, xuất CSV & ghi chú** | HTTP JSON API `127.0.0.1` tùy chọn cho AI/Agent, xuất CSV một chạm, ghi chú từng mã (`Alt+N`) | Xuất CSV cần gói trả phí; không có HTTP API cục bộ cho Agent |
| **Độ phủ thị trường** | 11 nhóm dữ liệu công khai gồm tương lai Trung Quốc, cổ phiếu Nhật, châu Âu, BVB, GPW, dự phòng Eastmoney + Tencent | Sàn toàn cầu rộng hơn và gói dữ liệu thời gian thực trả phí |
| **Giao dịch sàn & đồng bộ đám mây** | Giao dịch Spot/Vĩnh cửu Binance, OKX, Bitget, Exness CFD với khóa lưu cục bộ; đồng bộ qua Google Drive riêng hoặc thư mục đồng bộ (tùy chọn mã hóa tài khoản) | Tích hợp nhiều sàn môi giới và đồng bộ đám mây |

---

## Ảnh chụp màn hình

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/en/indicators-dark.webp" alt="OpenBar chế độ tối: dải Bollinger, RSI và KDJ nhiều khung phụ"></td>
    <td width="50%"><img src="docs/screenshots/en/drawings-light.webp" alt="OpenBar chế độ sáng: tia xu hướng, đường hỗ trợ và công cụ tính rủi ro/lợi nhuận Long"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/en/settings-light.webp" alt="Hộp thoại cài đặt thang đo và biểu đồ OpenBar"></td>
    <td width="50%"><img src="docs/screenshots/en/indicators-list-dark.webp" alt="Tìm kiếm chỉ báo, nhập Pine Script và mẫu chỉ báo trong OpenBar"></td>
  </tr>
</table>

---

## Tải xuống & bắt đầu nhanh

Tải `v0.20.18` từ [GitHub Releases](https://github.com/margbug01/OpenBar/releases/latest):

- **macOS 13+**: Tải `OpenBar-v0.20.18-macos-arm64.dmg` (Apple Silicon) hoặc `OpenBar-v0.20.18-macos-amd64.dmg` (Intel) và kéo `OpenBar.app` vào **Applications** trước khi mở.
- **Android 8+ (64-bit, beta)**: Tải `OpenBar-v0.20.18-android-arm64.apk` và cài đặt. Các bản sau 0.20.18 tự cập nhật trong **Cài đặt › Giới thiệu**: OpenBar tải APK mới, kiểm tra SHA-256 và mở trình cài đặt hệ thống. Dữ liệu và cài đặt luôn được giữ nguyên.
- **iPhone / iPad (iOS 17+, beta)**: `OpenBar-v0.20.18-ios-unsigned.ipa` chưa ký nên không tự cài được: hãy ký và cài bằng tài khoản Apple của bạn qua AltStore hoặc Sideloadly (chữ ký tài khoản miễn phí có hạn 7 ngày).
- **Windows 10 / 11 (x64)**: Tải `OpenBar-v0.20.18-windows-x64.zip`, giải nén vào thư mục có quyền ghi (tránh `Program Files` để cập nhật trong ứng dụng có thể thay tệp nhị phân), rồi chạy `OpenBar.exe`.
- **Linux (x64, GTK 4.14+)**: Cài `OpenBar-v0.20.18-linux-amd64.deb` (Debian 13+, Ubuntu 24.04+) hoặc `OpenBar-v0.20.18-linux-amd64.rpm` (Fedora, openSUSE); trên Arch Linux dùng `PKGBUILD` và `makepkg -si`; hoặc cài cho người dùng hiện tại vào `~/.local` (hỗ trợ tự cập nhật trong ứng dụng) bằng `curl -fsSL https://github.com/margbug01/OpenBar/releases/latest/download/install.sh | sh`.
- **Ngôn ngữ & tự động cập nhật**: Tự động theo ngôn ngữ hệ điều hành (Tiếng Anh, Tiếng Trung giản thể/phồn thể, Tiếng Việt; có thể chuyển trong **Cài đặt › Giao diện › Ngôn ngữ**, nơi cũng có Tiếng Tây Ban Nha và Tiếng Ả Rập phải-sang-trái ở mức beta). Kiểm tra GitHub khi khởi động và mỗi 12 giờ, áp dụng bản vá delta xác thực Ed25519 qua **Cài đặt › Giới thiệu**.

### MetaTrader 5

OpenBar đọc dữ liệu thị trường từ phần mềm MT5 trên cùng máy Windows thông qua một chương trình Python chỉ đọc nhỏ gọn, [`mt5_bridge.py`](tools/mt5_bridge). Chương trình chỉ lắng nghe trên `127.0.0.1`, từ chối trang web và không bao giờ đặt lệnh.

1. Mở MT5, đăng nhập (tài khoản demo hoạt động bình thường) và giữ cửa sổ MT5 mở.
2. Cài [Python 3.12](https://www.python.org/downloads/) (64-bit), sau đó chạy `pip install MetaTrader5 aiohttp tzdata`.
3. Tải [`mt5_bridge.py`](https://raw.githubusercontent.com/margbug01/OpenBar/main/tools/mt5_bridge/mt5_bridge.py) và chạy `python mt5_bridge.py`. Giữ cửa sổ này mở.
4. Trong OpenBar, nhấn `Ctrl+K`, chọn **Sàn** là **MT5** và chọn mã.

Nếu nến lệch giờ so với MT5, hãy đặt múi giờ máy chủ sàn bằng `--server-tz`; xem [hướng dẫn cầu nối](tools/mt5_bridge/README.md).

### Lịch sử cục bộ

**Công cụ › Tải nến lịch sử…** trên thanh trên cùng giúp tải nến giữa hai mốc ngày: nến 1 phút được lưu thẳng vào thư mục `history` bên dưới (`Biquote:XAUUSD` thành `Biquote-XAUUSD`; tìm `HIST` để mở), và mọi khung thời gian đều có thể xuất CSV.

Để phát lại xa hơn giới hạn của nguồn miễn phí, đặt dữ liệu 1 phút của bạn vào thư mục `history` cạnh `settings.json`, mỗi thị trường một thư mục và mỗi tháng (UTC) một tệp:

```
history/NQ/2026-10.csv
history/NQ/2026-11.csv.gz
history/NQ/2026-12.part.csv
```

Mỗi dòng là một phút: thời gian mở (Unix ms), mở, cao, thấp, đóng, khối lượng, cũ nhất trước, không có dòng tiêu đề:

```
1793629800000,25811.25,25816.5,25809,25814.75,412
```

Tìm `NQ` hoặc `HIST` và chọn `HIST:NQ`. Với thị trường có phiên ban ngày liên tục, có thể thêm `history/<market>/instrument.json`:

```json
{
  "version": 1,
  "timezone": "Asia/Kolkata",
  "session_open": "09:15",
  "session_close": "15:30",
  "currency": "INR",
  "tick": 0.05
}
```

### Biên dịch từ mã nguồn

Yêu cầu [Go](https://go.dev/dl/) (Go tự tải toolchain 1.27.3 nếu cần):

```sh
git clone https://github.com/margbug01/OpenBar
cd OpenBar/work
go test ./...

# Windows (x64)
go build -trimpath -ldflags="-H windowsgui -s -w" -o ../outputs/OpenBar.exe .

# macOS (Apple Silicon; với Intel thêm -platform darwin/amd64)
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 build -skip-dmg

# Linux (x64): cần GTK 4.14+ khi chạy, không cần cgo hay GTK header khi biên dịch
go build -trimpath -ldflags="-s -w" -o ../outputs/openbar .
```

---

## Phím tắt & điều khiển

| Khu vực | Thao tác / Phím tắt | Kết quả |
|---|---|---|
| **Điều hướng biểu đồ** | Kéo / Cuộn chuột | Di chuyển thời gian / Thu phóng tại vị trí con trỏ trên mọi khung |
| **Thang giá** | Cuộn hoặc kéo trục giá / Nhấn đúp trục | Co giãn giá thủ công / Đặt lại tự động co giãn |
| **Phóng đại khung** | Nhấn đúp biểu đồ chính hoặc khung phụ | Phóng đại khung hiện tại; nhấn đúp lần nữa để khôi phục bố cục |
| **Đặt lại biểu đồ** | <kbd>Ctrl+R</kbd> (macOS <kbd>⌘R</kbd>) / Menu chuột phải Đặt lại biểu đồ | Nhảy tới nến mới nhất, khôi phục thu phóng mặc định và tự động co giãn giá |
| **Nến mới nhất** | <kbd>Alt+Shift+→</kbd> (macOS <kbd>⌥⇧→</kbd>) / Nút `»` ở góc dưới phải | Cuộn tới nến mới nhất, giữ nguyên mức thu phóng và thang giá |
| **Trong ngày từ nến ngày** | Chuột phải cột nến ngày › Mở biểu đồ trong ngày của ngày này | Mở biểu đồ trong ngày đó (<kbd>PageUp</kbd>/<kbd>PageDown</kbd> đổi ngày, cuộn chuột nối tới 10 ngày) |
| **Khung thời gian & ngày** | Phím <kbd>1</kbd>–<kbd>9</kbd> / <kbd>Alt+G</kbd> | Đổi khung nhanh (`6`, `90`, `2D`) / Đi tới ngày |
| **Thu phóng giao diện** | <kbd>⌘=</kbd> / <kbd>⌘-</kbd> / <kbd>⌘0</kbd> | Phóng to, thu nhỏ hoặc đặt lại 100% |
| **Tìm kiếm & danh sách** | <kbd>⌘K</kbd> / Nhấn tên mã / Gõ chữ | Mở tìm kiếm mã toàn cục; <kbd>Space</kbd>/<kbd>↓</kbd>/<kbd>↑</kbd> duyệt danh sách theo dõi |
| **Vẽ & công cụ đường** | <kbd>Alt+T</kbd> / <kbd>Alt+H</kbd> / <kbd>Alt+V</kbd> / <kbd>Alt+C</kbd> / <kbd>Alt+M</kbd> | Chọn đường xu hướng, ngang, dọc, chữ thập / Mở bản đồ nhiệt thị trường |
| **Chọn nhiều hình vẽ** | <kbd>Alt</kbd> hoặc <kbd>⌘</kbd> (<kbd>Ctrl</kbd>)+nhấn / kéo từ vùng trống | Chọn nhiều hoặc khoanh vùng; di chuyển, đổi kiểu, khóa, ẩn và xóa cùng lúc |
| **Đo & cây đối tượng** | <kbd>Shift</kbd>+nhấn hoặc kéo / <kbd>Alt+O</kbd> | Thước đo tạm thời / Mở Cây đối tượng (chỉ báo, hình vẽ, cảnh báo) |
| **Cảnh báo & phát lại** | <kbd>Alt+A</kbd> / Nút `⊕` trên trục giá / Phát lại trên thanh trên | Tạo & quản lý cảnh báo / Chọn nến bắt đầu Phát lại (<kbd>Shift+→</kbd> / <kbd>Shift+←</kbd>) |
| **Chiến lược & bộ lọc** | <kbd>Alt+B</kbd> / <kbd>Alt+S</kbd> | Mở Backtest chiến lược / Mở Bộ lọc kỹ thuật |
| **Sổ lệnh & ghi chú** | <kbd>Alt+D</kbd> / <kbd>Alt+N</kbd> | Bật/tắt Sổ lệnh L2 trực tiếp / Mở Ghi chú biểu đồ theo mã |
| **Bố cục & cài đặt** | Thanh trên Bố cục / `ETH` `RTH` / <kbd>⌘,</kbd> | Đổi bố cục 1–8 khung / Chuyển phiên CME / Mở Cài đặt |

---

## Chỉ báo dựng sẵn & Pine Script

<details>
<summary>Xem toàn bộ 39 chỉ báo và chiến lược dựng sẵn (công thức và tham số mặc định)</summary>

8 chỉ báo viết trực tiếp bằng Go:

| Chỉ báo | Mặc định | Công thức |
|---|---|---|
| MA | 5 | Trung bình động đơn giản (SMA) của nguồn (mặc định close) |
| EMA | 12 | α = 2/(n+1), giá trị đầu khởi tạo bằng SMA(n) |
| BOLL | 20, 2 | Đường giữa = SMA(20); dải trên/dưới = đường giữa ± 2 × độ lệch chuẩn tổng thể |
| MACD | 12, 26, 9 | DIF = EMA(12) − EMA(26); DEA = EMA(DIF, 9); Cột = DIF − DEA |
| RSI | 14 | Làm mượt Wilder (RMA, α = 1/n, khởi tạo SMA) trên mức tăng và giảm |
| KDJ | 9, 3, 3 | RSV trên đỉnh/đáy 9 nến; K và D làm mượt từ 0 (quy ước cộng đồng TradingView); J = 3K − 2D |
| VOL | 20 | Cột khối lượng kèm đường trung bình 20 nến |
| AMO | 20 | Giá trị giao dịch ước tính = khối lượng × giá tiêu biểu (H+L+C)/3 kèm MA 20 |
| VPVR | 24 hàng, 70% VA, rộng 30% | Volume Profile vùng hiển thị theo các mức giá kèm tách mua/bán, POC và vùng giá trị VAH/VAL |

31 công cụ dựng sẵn còn lại (28 chỉ báo và 3 chiến lược) viết bằng Pine Script (`work/indicators`) theo tham số mặc định của TradingView:
- **Đường trung bình**: WMA (9), HMA (9), VWMA (20)
- **Kênh**: Keltner Channels KC (20, 2, ATR 10), Donchian Channels DC (20), Linear Regression Channel LinReg (100, 2σ, kèm R²), Vegas Tunnel (EMA 12 lọc, EMA 144/169 và 576/676)
- **Xu hướng**: Ichimoku Cloud (9, 26, 52, 26), Parabolic SAR (0.02, 0.02, 0.2), SuperTrend (10, 3), Volatility Stop (20, 2), DMI (14, 14), Aroon (14), Pivots HL (10, 10), Đường xu hướng tự động (10)
- **Dao động**: StochRSI (3, 3, 14, 14), CCI (20), Williams %R (14), ROC (9), TRIX (18), BIAS (6, 12, 24), Phân kỳ RSI (14, 5/5 pivot, thường và ẩn)
- **Biến động**: ATR (14, RMA)
- **Khối lượng**: Session VWAP (tùy chọn dải độ lệch chuẩn), OBV, MFI (14), CMF (20)
- **Mô hình**: Smart Money Concepts SMC, Mô hình nến (Engulfing, Hammer/Shooting Star, Morning/Evening Star, Doji), Chan Theory 缠论
- **Chiến lược**: Dual EMA Crossover Strategy (9/21), SuperTrend Strategy (10, 3), Trend Follow Strategy

</details>

### Thư mục Pine Script tùy chỉnh & phạm vi hỗ trợ

Đặt tệp `.pine` vào `%APPDATA%\OpenBar\indicators` (Windows), `~/Library/Application Support/OpenBar/indicators` (macOS) hoặc `~/.config/OpenBar/indicators` (Linux). OpenBar quét thư mục mỗi 1.5 giây, ghi chẩn đoán vào `_status.json` và kèm `README.md` trong thư mục.

- **Hỗ trợ**: `indicator`/`study`, `strategy()`, `input.*`, `var`, `:=`, `if`/`for`/`while`/`switch`, hàm người dùng, `type`, `method`, `enum`, `input.enum`, `x[n]`, `ta.*`, `math.*`, `color.*`, `plot`, `hline`, `fill`, `bgcolor`, `plotshape`, `plotchar`, `plotarrow`, `array.*`, `str.*`, `map.*`, `matrix.*`, `label`, `line`, `box`, `linefill`, `chart.point`, `request.security` và `request.security_lower_tf`.
- **Chưa hỗ trợ**: `import`/thư viện. Danh sách đầy đủ do trình biên dịch tạo tự động nằm tại [docs/pine-compatibility.vi.md](docs/pine-compatibility.vi.md).

---

## Giới hạn đã biết

- **Phạm vi giao dịch**: Hỗ trợ tài khoản Spot và Vĩnh cửu USDT trên Binance, OKX, Bitget và tài khoản Exness CFD qua Exness Trader API 1.0.2. Các nguồn thị trường khác chỉ phục vụ xem biểu đồ.
- **Độ trễ & giới hạn nguồn dữ liệu**: Tương lai CME trễ 10 phút, Hàn Quốc KOSPI và cổ phiếu Tokyo trễ 20 phút, Cboe VIX và sàn châu Âu trễ 15 phút, Nikkei 225 trễ 30 phút. Ngoại hối Yahoo không có khối lượng và tối đa 730 nến ngày.
- **Nền tảng**: macOS dựng sẵn cho Apple Silicon (arm64) và Intel (amd64), yêu cầu macOS 13+. Linux chỉ hỗ trợ x64 và yêu cầu GTK 4.14+.

---

## Câu hỏi thường gặp (FAQ)

<details>
<summary><b>Vì sao macOS Gatekeeper hoặc Windows SmartScreen cảnh báo ở lần chạy đầu?</b></summary>

OpenBar là dự án cá nhân mã nguồn mở MIT chưa mua chứng chỉ ký mã thương mại. Trên macOS, kéo `OpenBar.app` vào **Applications**, mở **Cài đặt hệ thống › Quyền riêng tư & Bảo mật** rồi nhấn **Vẫn mở** (hoặc chạy `xattr -dr com.apple.quarantine /Applications/OpenBar.app`). Trên Windows, nhấn **More info** rồi **Run anyway**. Nếu Windows Defender báo nhầm, hãy đối chiếu SHA-256 bằng `Get-FileHash OpenBar.exe` trong PowerShell với mã SHA-256 trên trang [Releases](https://github.com/margbug01/OpenBar/releases).

</details>

<details>
<summary><b>Vì sao nến không tải được khi ở sau mạng bị hạn chế?</b></summary>

Kiểm tra trình duyệt có truy cập được `https://data-api.binance.vision/api/v3/ping` hay không. Nếu bị chặn, hãy bật **Proxy hệ thống** hoặc cấu hình HTTP/HTTPS/SOCKS5 trong **Cài đặt › Mạng** và nhấn kiểm tra kết nối ngay tại đó.

</details>

<details>
<summary><b>Lỗi "Quá nhiều yêu cầu": sàn có khóa IP của tôi không?</b></summary>

Mỗi lần chuyển mã chỉ gửi 2–3 yêu cầu REST và 1 WebSocket, thấp hơn rất nhiều so với giới hạn của sàn. Khi sàn trả về mã giới hạn tần suất (HTTP 429/418, Bybit 10006/10018/403), OpenBar tự động tạm dừng hỏi sàn đó theo đúng thời gian chờ để tránh bị chặn IP.

</details>

---

## Phát triển, kiểm thử & phát hành

- **Kiểm thử giao diện không màn hình**: `cd work && go test ./...` mô phỏng thao tác nhấn và kéo thực tế qua MyGo `ui.Tester` hoàn toàn ngoại tuyến.
- **Kiểm thử nguồn dữ liệu trực tiếp**: `CANDLE_LIVE=1 go test -run TestLive .`, `TestExchangesLive`, `TestYahooForexLive`, `TestTencentLive` trong `./market`.
- **Quy trình phát hành đa nền tảng có chữ ký**: Xem hướng dẫn chi tiết trong [README.zh-CN.md](README.zh-CN.md#构建开发与发版).

---

## Lời cảm ơn & giấy phép

Xây dựng với [MyGo](https://github.com/egoist/mygo) và [coder/websocket](https://github.com/coder/websocket), sử dụng các điểm cuối công khai từ Binance, Bybit, MEXC, Yahoo Finance, Eastmoney và Tencent. Phát hành theo [Giấy phép MIT](LICENSE); thông báo bản quyền bên thứ ba được đóng gói trong [`licenses/`](licenses/).

OpenBar là dự án độc lập, không liên kết với TradingView, Binance, OKX, Bitget, Bybit hay MEXC.

**Các ứng dụng MyGo khác cùng tác giả**: [Mami](https://github.com/margbug01/mami) · [MySpotify](https://github.com/margbug01/MySpotify) · [MyShoes](https://github.com/margbug01/ShoesGUI) · [OpenBar](https://github.com/margbug01/OpenBar)
