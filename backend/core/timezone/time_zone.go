package timezone

import (
	_ "embed"
)

//go:embed Shanghai
var ShanghaiZoneInfoBytes []byte // 这个文件是从 $GOROOT\lib\time\zoneinfo.zip 里面提取出来的
