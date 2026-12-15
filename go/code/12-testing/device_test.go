package main

import (
	"testing"
)

func TestDeviceDiscount(t *testing.T) {
	d := Device{Name: "device1", Price: 100}
	got := d.Discount(0.8)
	if got != 80 {
		t.Errorf("Discount(0.8) = %v, want 80", got)
	}

	// 	=== RUN   TestDeviceDiscount
	// --- PASS: TestDeviceDiscount (0.00s)
	// PASS
	// ok      12-testing      1.010s

	//多个测试用例写进一张表 ，用一个循环跑完，而不是复制粘贴 4 个`func TestXxx` 。
	tests := []struct {
		name  string
		price float64
		rate  float64
		want  float64
	}{
		{"原价100打8折", 100, 0.8, 80},
		{"不打折", 100, 1, 100},
		{"免费", 0, 0, 0},
		{"涨价", 100, 1.2, 120},
		// {"异常", 100, 1.2, 0}, // 实际返回 120
	}
	// 写一个接收函数参数的测试辅助函数 verify(t, got, want)——体会 *testing.T 当参数传递（它是普通指针，阶段 2 知识）
	verify := func(t *testing.T, got, want float64) {
		t.Helper() // 让报告行号指向调用处，不指向辅助函数内部（工程惯例）
		if got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// got := Device{Price: tt.price}.Discount(tt.rate)
			// if got != tt.want {
			// 	// t.Errorf("Errorf got %v , want %v", got, tt.want)
			// 	t.Fatalf("Fatalf got %v , want %v", got, tt.want)
			// }
			verify(t, Device{Price: tt.price}.Discount(tt.rate), tt.want)
		})
	}
	// === RUN   TestDeviceDiscount
	// === RUN   TestDeviceDiscount/原价100打8折
	// === RUN   TestDeviceDiscount/不打折
	// === RUN   TestDeviceDiscount/免费
	// === RUN   TestDeviceDiscount/涨价
	// === RUN   TestDeviceDiscount/异常
	//     device_test.go:36: Errorf got 120 , want 0
	//     device_test.go:37: Fatalf got 120 , want 0
	// --- FAIL: TestDeviceDiscount (0.00s)
	//     --- PASS: TestDeviceDiscount/原价100打8折 (0.00s)
	//     --- PASS: TestDeviceDiscount/不打折 (0.00s)
	//     --- PASS: TestDeviceDiscount/免费 (0.00s)
	//     --- PASS: TestDeviceDiscount/涨价 (0.00s)
	//     --- FAIL: TestDeviceDiscount/异常 (0.00s)
	// FAIL
	// exit status 1
	// FAIL    12-testing      0.603s

	// 	=== RUN   TestDeviceDiscount
	// === RUN   TestDeviceDiscount/原价100打8折
	// === RUN   TestDeviceDiscount/不打折
	// === RUN   TestDeviceDiscount/免费
	// === RUN   TestDeviceDiscount/涨价
	// === RUN   TestDeviceDiscount/异常
	//     device_test.go:37: Fatalf got 120 , want 0
	// --- FAIL: TestDeviceDiscount (0.00s)
	//     --- PASS: TestDeviceDiscount/原价100打8折 (0.00s)
	//     --- PASS: TestDeviceDiscount/不打折 (0.00s)
	//     --- PASS: TestDeviceDiscount/免费 (0.00s)
	//     --- PASS: TestDeviceDiscount/涨价 (0.00s)
	//     --- FAIL: TestDeviceDiscount/异常 (0.00s)
	// FAIL
	// exit status 1
	// FAIL    12-testing      0.570s

	//go test -cover
	// --- FAIL: TestDeviceDiscount (0.00s)
	//     --- FAIL: TestDeviceDiscount/异常 (0.00s)
	//         device_test.go:36: Errorf got 120 , want 0
	//         device_test.go:37: Fatalf got 120 , want 0
	// FAIL
	// coverage: 100.0% of statements
	// exit status 1
	// FAIL    12-testing      1.066s

	// PS F:\MY\study\go\code\12-testing> go test -run 'TestDeviceDiscount/免费'
	// PASS
	// ok      12-testing      0.571s

	// 	PS F:\MY\study\go\code\12-testing> go test -v
	// === RUN   TestDeviceDiscount
	// === RUN   TestDeviceDiscount/原价100打8折
	// === RUN   TestDeviceDiscount/不打折
	// === RUN   TestDeviceDiscount/免费
	// === RUN   TestDeviceDiscount/涨价
	// --- PASS: TestDeviceDiscount (0.00s)
	//     --- PASS: TestDeviceDiscount/原价100打8折 (0.00s)
	//     --- PASS: TestDeviceDiscount/不打折 (0.00s)
	//     --- PASS: TestDeviceDiscount/免费 (0.00s)
	//     --- PASS: TestDeviceDiscount/涨价 (0.00s)
	// PASS
	// ok      12-testing      0.686s

}

/* ===== 验收评价（2026-11-04）=====
【覆盖度】4/4 全做（含选做 verify）
1. 表驱动 5 用例：正常8折 / 不打折 / 免费 / 涨价，覆盖 rate=1、rate=0、price=0 三类边界 ✅
2. 故意写错 want 看 FAIL 输出 + Errorf/Fatalf 行为对比：两版输出均注释留存 ✅
3. go test -cover 覆盖率 100.0%；go test -run 'TestDeviceDiscount/免费' 单跑子测试成功 ✅
4. 选做 verify(t, got, want)：把 *testing.T 当普通指针参数传，并加了 t.Helper() ✅

【亮点】
- 失败输出逐条留档：先 Errorf+Fatalf 双行重复，改成单 Fatalf 后只剩一行——亲眼验证了两者区别
- 子测试单跑成功（PASS / ok 12-testing 0.571s），说明 t.Run 的 name 起对了
- coverage 100%：表驱动把方法的每条语句都走到了

【问题与建议】
1. 顶部 7~12 行的单用例测试与表驱动第一条完全重复（都是 100/0.8/80），建议删掉，文件只留表驱动一份
2. {"免费", 0, 0, 0} 是 price 与 rate 双零，两个边界混在一条；建议拆成 {"零价",0,0.5,0} 与 {"零折",100,0,0}
3. 历史 FAIL 输出已全部注释保留（好习惯），但缺最后一次「全绿」的 go test -v 输出，建议补一条 as 闭环证据
4. 循环里被注释掉的 if/Fatalf 与 verify 断言重复——保留有对比价值，但建议在注释里写明「改用 verify 后删除」，避免回看困惑

【思考题评判】本练习无思考题。
===== 验收评价结束 ===== */
