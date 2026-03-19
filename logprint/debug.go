// 名称做好小写 ，不带下划线
package logprint

import (
	"fmt"
	"time"
)

func Debug(msg interface{}) { //开头字母要大写
	t := time.Now()
	fmt.Printf("当前时间为%s,debug日志为%s\n", t.Format("2006-01-02 15:04:05"), msg)
}
