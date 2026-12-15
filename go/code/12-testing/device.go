package main

// Device 被测对象：设备实体
// 注意：字段首字母大写，测试文件（同包）才能访问
type Device struct {
	Name  string
	Price float64 // 用 float64 而不是 int——Discount 的折扣率是小数，int * float64 会编译报错
}

// Discount 按折扣率算折后价
// 值接收者 d Device：这里只读字段不改原值，用值接收者即可（要改字段才用 *Device）
func (d Device) Discount(rate float64) float64 {
	return d.Price * rate
}

/* ===== 验收评价（2026-11-04）=====
【定位】被测代码，与 device_test.go 同目录同包（package main），配合第二课验收。
【正确性】
- Price 定为 float64：与折扣率 rate 类型匹配，避免 int * float64 编译错误
- 值接收者 (d Device)：只读字段、不改原值，用法正确
【设计提示】
- 当前是纯乘法，rate=1.2 得 120（「涨价」用例因此通过）。若业务要求 rate ∈ [0,1]，
  应改为 func (d Device) Discount(rate float64) (float64, error) 并校验范围——
  这正是「异常」用例当初想表达、但当前签名无法满足的点。
===== 验收评价结束 ===== */
