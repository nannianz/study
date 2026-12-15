package main

import (
	"log"
	"os"
)

type Device struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {

	// testA := 1
	// testB := 2
	// tmpAdd := mathx.Add(testA, testB)
	// fmt.Println("tmpAdd:", tmpAdd)

	// tmpDouble := mathx.Double(testA)
	// fmt.Println("tmpDouble:", tmpDouble)

	// tmpHelper := mathx.helper(testA) //undefined: mathx.helper
	// fmt.Println("tmpHelper:", tmpHelper)

	// id := uuid.NewString()
	// fmt.Println("id:", id) //id: 2852928d-911d-43ae-81b1-6b0608379660

	//写 devices.json（[]Device），ReadFile + json.Unmarshal 解析打印（文件不存在时错误处理）
	// devices := []Device{{1, "pc"}, {2, "mobile"}}
	// data, err := json.Marshal(devices)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// log.Println("devices", string(data)) //2026/11/04 14:58:09 devices [{"id":1,"name":"pc"},{"id":2,"name":"mobile"}]

	data, err := os.ReadFile("device.json")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("devices", string(data))
	// 	2026/11/04 15:00:25 devices {
	//     "id": "123456",
	//     "name": "device1",
	//     "type": "sensor"
	// }

	// 	2026/11/04 15:01:08 devices {
	//     "id": "123456",
	//     "name": "device1",
	//     "type": "sensor"
	// }1

	// 	2026/11/04 15:01:37 open device.json: The system cannot find the file specified.
	// exit status 1

	// err = os.WriteFile("devices.json", data, 0644)
	// if err != nil {
	// 	log.Fatal(err)
	// }
}
