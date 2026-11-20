package system_serial

import (
	"bytes"
	"fmt"
	"net"
	"slices"
	"strings"

	"cube/core/hash"

	"github.com/klauspost/cpuid/v2"
)

// GetSerial 生成系统序列号信息，用于软件授权加密等
func GetSerial() (string, error) {
	var salt = "54382503ab0c4795aa4d408b1f17c8ca"

	var buffer bytes.Buffer
	buffer.WriteString(salt)
	buffer.WriteString(getCpuData())
	buffer.WriteString(getMacAddress())
	buffer.WriteString(salt)

	var serial = hash.SHA256(buffer.String())
	return serial, nil
}

func getCpuData() string {
	var cpu = cpuid.CPU

	var cpuDataList = make([]string, 0)

	cpuDataList = append(cpuDataList, cpu.BrandName)
	cpuDataList = append(cpuDataList, fmt.Sprint(cpu.VendorID))
	cpuDataList = append(cpuDataList, cpu.VendorString)
	cpuDataList = append(cpuDataList, fmt.Sprint(cpu.HypervisorVendorID))
	cpuDataList = append(cpuDataList, cpu.HypervisorVendorString)
	cpuDataList = append(cpuDataList, fmt.Sprint(cpu.Family))
	cpuDataList = append(cpuDataList, fmt.Sprint(cpu.Model))
	cpuDataList = append(cpuDataList, fmt.Sprint(cpu.PhysicalCores))

	return strings.Join(cpuDataList, " ")
}

func getMacAddress() string {
	var macAddressList = make([]string, 0)

	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}

	for _, i := range interfaces {
		if len(i.HardwareAddr) == 0 {
			continue
		}

		// Skip locally administered addresses
		if i.HardwareAddr[0]&2 == 2 {
			continue
		}

		var mac uint64
		for j, b := range i.HardwareAddr {
			if j >= 8 {
				break
			}
			mac <<= 8
			mac += uint64(b)
		}

		// 可将此结果跟ipconfig结果中mac地址比较
		// fmt.Println(fmt.Sprintf("%16.16X", mac))
		macAddressList = append(macAddressList, fmt.Sprintf("%16.16X", mac))
	}

	var macAddressListLen = len(macAddressList)

	if macAddressListLen == 0 {
		return ""
	}

	slices.Sort(macAddressList)

	// 取值最大的那个，往往就是最可能的真实的物理网卡
	return macAddressList[macAddressListLen-1]
}
