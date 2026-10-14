package core

import (
	"bytes"
	"fmt"
	"net"
	"slices"
	"strings"

	"sport/core/hash"

	"github.com/klauspost/cpuid/v2"
)

// SystemSerialService 生成系统序列号信息，用于软件授权加密等
type SystemSerialService interface {
	GetSerial() (string, error)
}

var defaultSystemSerialNumberService SystemSerialService = &systemSerialServiceImpl{}

func GetSystemSerialService() SystemSerialService {
	return defaultSystemSerialNumberService
}

type systemSerialServiceImpl struct {
}

func (s systemSerialServiceImpl) GetSerial() (string, error) {
	var salt = "54382503ab0c4795aa4d408b1f17c8ca"

	var buffer bytes.Buffer

	buffer.WriteString(salt)

	buffer.WriteString(s.getCpuInfo())
	buffer.WriteString(s.getMacAddress())

	buffer.WriteString(salt)

	var serial = hash.SHA256(buffer.String())

	return serial, nil
}

func (s systemSerialServiceImpl) getCpuInfo() string {
	var cpu = cpuid.CPU

	var cpuInfoList = make([]string, 0)

	cpuInfoList = append(cpuInfoList, cpu.BrandName)
	cpuInfoList = append(cpuInfoList, fmt.Sprint(cpu.VendorID))
	cpuInfoList = append(cpuInfoList, cpu.VendorString)
	cpuInfoList = append(cpuInfoList, fmt.Sprint(cpu.HypervisorVendorID))
	cpuInfoList = append(cpuInfoList, cpu.HypervisorVendorString)
	cpuInfoList = append(cpuInfoList, fmt.Sprint(cpu.Family))
	cpuInfoList = append(cpuInfoList, fmt.Sprint(cpu.Model))
	cpuInfoList = append(cpuInfoList, fmt.Sprint(cpu.PhysicalCores))

	return strings.Join(cpuInfoList, " ")
}

func (s systemSerialServiceImpl) getMacAddress() string {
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
