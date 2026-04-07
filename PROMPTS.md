# PROMPTS.md - Log Các Prompt Được Sử Dụng

Tài liệu này ghi lại các prompt được gửi đến GitHub Copilot trong quá trình phát triển giải pháp FV-SEC001 Ad Performance Aggregator.

---

## Prompt 1: Phân tích yêu cầu và gợi ý phương án

```
tôi được giao recruitment challenge. đọc yêu cầu và phân tích bài toán, sau đó gợi ý các phương án sử dụng golang, rồi cho tôi chọn phương án
```

---

## Prompt 2: Triển khai giải pháp đã chọn

```
tôi chọn phương án sử dụng go với concurrency. bây giờ hãy giúp tôi triển khai
```

---

## Prompt 3: Tối ưu hiệu năng

```
thời gian thực thi hiện tại lớn hơn 10s cho dataset 1GB. thêm pprof để xác định bottleneck. thêm benchmark tests để đo lường cải thiện. 
và tối ưu dựa trên profile data
```

---

## Prompt 4: Điều chỉnh số lượng worker theo CPU

```
sửa code để sử dụng số lượng worker bằng x4 số cpu core nhưng k vượt quá 16
```

---

## Prompt 5: Fix Build Issues

```
Build error: undefined startCPUProfile, stopCPUProfile, writeMemProfile.
tôi bị lỗi này khi thêm pprof. giúp tôi sửa lỗi này
```

---

## Prompt 6: Test

```
thêm unit tests cho ctr, cpa formula và csv output format
```

---

## Prompt 7: Document

```
hoàn thiện README.md với yêu cầu trong REQUIREMENTS.md
```

---