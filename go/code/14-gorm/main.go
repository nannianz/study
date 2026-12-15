package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Device struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"type:varchar(64);uniqueIndex"`
	Price     int    `gorm:"default:0"`
	CreatedAt int64  `gorm:"autoCreateTime:milli"`
}

func main() {
	db, err := gorm.Open(sqlite.Open("dev.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败", err)
	}
	db = db.Debug()
	if err := db.AutoMigrate(&Device{}); err != nil {
		log.Fatal("建表失败", err)
	}
	seed := []Device{
		{Name: "AP1", Price: 9},
		{Name: "AP2", Price: 1000},
		{Name: "AP3", Price: 20000},
	}
	for i := range seed {
		if err := db.Create(&seed[i]).Error; err != nil {
			fmt.Println("插入失败", err)
			continue
		} else {
			fmt.Printf("插入成功-> ID=%d Name=%s CreatedAt=%d\n", seed[i].ID, seed[i].Name, seed[i].CreatedAt)
		}
	}

	//select 单条
	var found Device
	if err := db.First(&found, "name=?", "AP1").Error; err != nil {
		fmt.Println("查询失败", err)
	} else {
		fmt.Printf("查询成功-> %+v\n", found)
	}

	//select 列表 + 条件
	var list []Device
	if err := db.Where("price > ?", 50).Find(&list).Error; err != nil {
		fmt.Println("查询失败", err)
	} else {
		fmt.Printf("price>50 共 %d 条记录\n", len(list))
		for _, x := range list {
			fmt.Printf("查询成功-> %+v\n", x)
		}
	}

	//UPDATE
	if err := db.Model(&found).Update("price", 79).Error; err != nil {
		fmt.Println("更新失败", err)
	} else {
		var after Device
		db.First(&after, found.ID)
		fmt.Printf("更新成功-> ID=%d Name=%s Price=%d CreatedAt=%d\n", after.ID, after.Name, after.Price, after.CreatedAt)
	}

	//DELETE
	if err := db.Delete(&found).Error; err != nil {
		fmt.Println("删除失败", err)
	} else {
		fmt.Printf("删除成功-> ID=%d Name=%s CreatedAt=%d\n", found.ID, found.Name, found.CreatedAt)
	}

	var rest []Device
	db.Find(&rest)
	fmt.Printf("删除后剩余 %d 条记录\n", len(rest))

	dup := Device{Name: "AP2", Price: 1}
	if err := db.Create(&dup).Error; err != nil {
		fmt.Println("重复插入失败", err)
	}

	var none Device
	err = db.First(&none, "name = ?", "NOT_EXIST").Error
	fmt.Println("查不存在的记录:", err)
	fmt.Println("errors.Is 判定:", errors.Is(err, gorm.ErrRecordNotFound))

	// 	PS F:\MY\study\go\code\14-gorm> go run .

	// 2026/12/14 14:04:19 C:/Users/admin/go/pkg/mod/github.com/glebarez/sqlite@v1.11.0/migrator.go:32
	// [0.000ms] [rows:-] SELECT count(*) FROM sqlite_master WHERE type='table' AND name="devices"
	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:25
	// [7.087ms] [rows:0] CREATE TABLE `devices` (`id` integer PRIMARY KEY AUTOINCREMENT,`name` varchar(64),`price` integer DEFAULT 0,`created_at` integer)

	// 2026/12/14 14:04:19 C:/Users/admin/go/pkg/mod/github.com/glebarez/sqlite@v1.11.0/migrator.go:274
	// [4.162ms] [rows:0] CREATE UNIQUE INDEX `idx_devices_name` ON `devices`(`name`)

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:34
	// [4.924ms] [rows:1] INSERT INTO `devices` (`name`,`price`,`created_at`) VALUES ("AP1",9,1797228259827) RETURNING `id`
	// 插入成功-> ID=1 Name=AP1 CreatedAt=1797228259827

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:34
	// [4.337ms] [rows:1] INSERT INTO `devices` (`name`,`price`,`created_at`) VALUES ("AP2",1000,1797228259833) RETURNING `id`
	// 插入成功-> ID=2 Name=AP2 CreatedAt=1797228259833

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:34
	// [5.556ms] [rows:1] INSERT INTO `devices` (`name`,`price`,`created_at`) VALUES ("AP3",20000,1797228259837) RETURNING `id`
	// 插入成功-> ID=3 Name=AP3 CreatedAt=1797228259837

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:44
	// [0.999ms] [rows:1] SELECT * FROM `devices` WHERE name="AP1" ORDER BY `devices`.`id` LIMIT 1
	// 查询成功-> {ID:1 Name:AP1 Price:9 CreatedAt:1797228259827}

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:52
	// [0.000ms] [rows:2] SELECT * FROM `devices` WHERE price > 50
	// price>50 共 2 条记录
	// 查询成功-> {ID:2 Name:AP2 Price:1000 CreatedAt:1797228259833}
	// 查询成功-> {ID:3 Name:AP3 Price:20000 CreatedAt:1797228259837}

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:62
	// [4.499ms] [rows:1] UPDATE `devices` SET `price`=79 WHERE `id` = 1

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:66
	// [0.000ms] [rows:1] SELECT * FROM `devices` WHERE `devices`.`id` = 1 ORDER BY `devices`.`id` LIMIT 1
	// 更新成功-> ID=1 Name=AP1 Price=79 CreatedAt=1797228259827

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:71
	// [4.580ms] [rows:1] DELETE FROM `devices` WHERE `devices`.`id` = 1
	// 删除成功-> ID=1 Name=AP1 CreatedAt=1797228259827

	// 2026/12/14 14:04:19 F:/MY/study/go/code/14-gorm/main.go:78
	// [0.000ms] [rows:2] SELECT * FROM `devices`
	// 删除后剩余 2 条记录

	// 2026/12/14 14:29:52 F:/MY/study/go/code/14-gorm/main.go:82 constraint failed: UNIQUE constraint failed: devices.name (2067)
	// [0.684ms] [rows:0] INSERT INTO `devices` (`name`,`price`,`created_at`) VALUES ("AP2",1,1797229792170) RETURNING `id`
	// 重复插入失败 constraint failed: UNIQUE constraint failed: devices.name (2067)

	// 2026/12/14 14:29:52 F:/MY/study/go/code/14-gorm/main.go:87 record not found
	// [0.509ms] [rows:0] SELECT * FROM `devices` WHERE name = "NOT_EXIST" ORDER BY `devices`.`id`
	// LIMIT 1
	// 查不存在的记录: record not found
	// errors.Is 判定: true
}

/* ===== 验收评价（2026-12-14，第三课 · gorm）=====
【结论】课件 6 项全部通过，第三课结业。go vet ./... 通过。
        gofmt -l 报 main.go 为 CRLF 行尾差异（Windows 编辑器默认行为），不影响编译运行，无需处理。

【覆盖度对账 · 6/6】
  ✅ 第 1 项  go mod init 14-gorm + 用 github.com/glebarez/sqlite 替代 CGO 驱动（本机 CGO_ENABLED=0、无 gcc）
  ✅ 第 2 项  模型四件套：ID primaryKey / Name varchar(64)+uniqueIndex / Price default:0 / CreatedAt autoCreateTime:milli
  ✅ 第 3 项  AutoMigrate 建表 + 插 3 条 + 自增 ID 回填（ID=1/2/3，CreatedAt 同步回填）
  ✅ 第 4 项  唯一索引冲突：rows:0 + UNIQUE constraint failed: devices.name (2067)
  ✅ 第 5 项  First 查单条（rows:1）+ Where("price > ?", 50).Find 列表（rows:2，AP1=9 被正确排除）
  ✅ 第 6 项  Update/Delete + 查不存在 → record not found，errors.Is(err, gorm.ErrRecordNotFound) = true

【亮点 · 具体到行为】
  1. db = db.Debug() 加在 AutoMigrate 之前 —— 连建表 SQL 都打印了，位置选对了
  2. 全部 SQL 输出留档，含 rows:N 和耗时，能直接看出「查列表 rows:2」和「AP1 被排除」
  3. UPDATE 后主动再查一次确认新值，而不是只打印内存里的旧对象 —— 这个习惯很关键
  4. DELETE 后查剩余条数验证影响范围，CRUD 闭环完整
  5. 第二段用 err = 而非 err :=（err 已在函数开头声明过），没有重复声明

【从 SQL 日志里学到的三件事】
  - INSERT 带 RETURNING `id`：ID 回填的实现方式，SQLite 3.35+ 支持
  - First 自动补 ORDER BY id LIMIT 1：所以它是「取第一条」，不是「取任意一条」
  - Update 自动带 WHERE id = 1：因为 found.ID 已有值；found.ID=0 时会报 missing WHERE clause

【最重要的一条教训（本轮返工换来的）】
  验证「预期失败」时，如果它没失败，说明测试本身有问题 —— 不是「通过了」。
  第一版用 Name="AP1" 验唯一索引，但 AP1 在前面的 DELETE 里已被删掉，
  插入自然成功（rows:1、无错误输出），第 4 项实际是假通过。
  改成 Name="AP2"（仍在表中）后才真正触发约束：rows:0 + UNIQUE constraint failed。
  以后写测试/验证脚本都要盯这一条：预期的错误必须真的出现。

===== 验收评价结束 ===== */
