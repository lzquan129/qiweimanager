package main

import (
	"fmt"
	"os"
	"syscall"
)

// loadDLL 加载DLL文件
func loadDLL(dllPath string) (syscall.Handle, error) {
	// 检查文件是否存在
	if _, err := os.Stat(dllPath); os.IsNotExist(err) {
		return 0, fmt.Errorf("DLL文件不存在: %s", dllPath)
	}

	// 加载DLL
	dll, err := syscall.LoadLibrary(dllPath)
	if err != nil {
		return 0, fmt.Errorf("加载DLL失败: %v", err)
	}

	globalLogger.Info("[辅助程序] 成功加载DLL: %s", dllPath)
	return dll, nil
}

// getLoaderFunctions 从Loader DLL获取所有函数指针
func getLoaderFunctions(dll syscall.Handle) (*LoaderFunctions, error) {
	// 定义Loader DLL中所有函数的偏移量
	const (
		GetUserWxWorkVersion  = 0x4B70
		UseUtf8               = 0x4A60
		UseRecvJsUnicode      = 0x4AC0
		InitWxWorkSocket      = 0x4B10
		SetDataLocationPath   = 0x5460
		InjectWxWork          = 0x4BF0
		InjectWxWorkMultiOpen = 0x4E80
		InjectWxWorkPid       = 0x50D0
		DestroyWxWork         = 0x5310
		SendWxWorkData        = 0x5800
	)

	funcs := &LoaderFunctions{}
	var err error

	// 获取各个函数的地址
	funcs.GetUserWxWorkVersion, err = syscall.GetProcAddress(dll, "GetUserWxWorkVersion")
	if err != nil {
		funcs.GetUserWxWorkVersion = uintptr(dll) + GetUserWxWorkVersion
	}

	funcs.UseUtf8, err = syscall.GetProcAddress(dll, "UseUtf8")
	if err != nil {
		funcs.UseUtf8 = uintptr(dll) + UseUtf8
	}

	funcs.UseRecvJsUnicode, err = syscall.GetProcAddress(dll, "UseRecvJsUnicode")
	if err != nil {
		funcs.UseRecvJsUnicode = uintptr(dll) + UseRecvJsUnicode
	}

	// 获取InitWxWorkSocket函数地址
	funcs.InitWxWorkSocket, err = syscall.GetProcAddress(dll, "InitWxWorkSocket")
	if err != nil {
		funcs.InitWxWorkSocket = uintptr(dll) + InitWxWorkSocket
	}

	funcs.SetDataLocationPath, err = syscall.GetProcAddress(dll, "SetDataLocationPath")
	if err != nil {
		funcs.SetDataLocationPath = uintptr(dll) + SetDataLocationPath
	}

	funcs.InjectWxWorkPid, err = syscall.GetProcAddress(dll, "InjectWxWorkPid")
	if err != nil {
		funcs.InjectWxWorkPid = uintptr(dll) + InjectWxWorkPid
	}

	funcs.DestroyWxWork, err = syscall.GetProcAddress(dll, "DestroyWxWork")
	if err != nil {
		funcs.DestroyWxWork = uintptr(dll) + DestroyWxWork
	}

	// 获取InjectWxWork函数地址
	funcs.InjectWxWork, err = syscall.GetProcAddress(dll, "InjectWxWork")
	if err != nil {
		funcs.InjectWxWork = uintptr(dll) + InjectWxWork
	}

	// 获取InjectWxWorkMultiOpen函数地址
	funcs.InjectWxWorkMultiOpen, err = syscall.GetProcAddress(dll, "InjectWxWorkMultiOpen")
	if err != nil {
		funcs.InjectWxWorkMultiOpen = uintptr(dll) + InjectWxWorkMultiOpen
	}

	// 添加SendWxWorkData函数
	funcs.SendWxWorkData, err = syscall.GetProcAddress(dll, "SendWxWorkData")
	if err != nil {
		funcs.SendWxWorkData = uintptr(dll) + SendWxWorkData
	}

	globalLogger.Info("[辅助程序] 成功获取Loader DLL中的所有函数指针")
	return funcs, nil
}
