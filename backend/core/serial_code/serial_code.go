package serial_code

import (
	"encoding/binary"
	"math"
	"strings"
	"uuid"

	"cube/core/entity_id"

	"github.com/lithammer/shortuuid/v5"
)

var encoderChars = "23456789ABCDEFGHJKLMNPQRSTUVWXYabcdefghijkmnpqrstuvwxy"
var encoder = shortuuid.NewEncoder(encoderChars)

// CreateSerialCode 创建一个递增的序列号，可用于各种编码，包括 订单编号，邀请码，上传图片文件名，
func CreateSerialCode() string {
	var newId = entity_id.NewId()
	var newIdBytes = make([]byte, 8)
	binary.LittleEndian.PutUint64(newIdBytes, uint64(newId))

	var l = len(newIdBytes)
	var newIdByteArray [16]byte

	for i := range 16 {
		newIdByteArray[i] = 0
	}

	var minLen = int(math.Min(float64(l), 16))
	for i := range minLen {
		newIdByteArray[16-i-1] = newIdBytes[i]
	}

	var code = encoder.Encode(uuid.UUID(newIdByteArray))
	return strings.TrimLeft(code, string(encoderChars[0]))

	// return serialCodeEncoder.Encode(uuid.NewV7()) 这个实现也可以，也更简洁，就是编码要长点 22位
}

/*

bytes 和 int64 互转

i := int64(-123456789)

fmt.Println(i)

b := make([]byte, 8)
binary.LittleEndian.PutUint64(b, uint64(i))

fmt.Println(b)

i = int64(binary.LittleEndian.Uint64(b))
fmt.Println(i)

*/
