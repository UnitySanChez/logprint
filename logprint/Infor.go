package logprint

import (
	"fmt"
	"time"
)

func Info(msg interface{}) {
	t := time.Now()
	fmt.Printf("当前时间为%s,Info日志为%s\n", t.Format("2006-01-02 15:04:05"), msg)
}
