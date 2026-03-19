package main

import (
	"fmt"
	"github.com/UnitySanChez/logprint/logprint"
)

func main() {
	fmt.Println("程序正在启动")
	logprint.Debug("这是一条调试日志")
	logprint.Info("这是一条信息日志")

}
