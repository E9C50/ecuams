package utils

import (
	"crypto/rand"
	"time"
)

var lastTimestamp int64
var sequence int64

// InitSnowflake 初始化雪花算法（简化版本）
func InitSnowflake() error {
	// 简化版本，不需要复杂的初始化
	return nil
}

// GenerateID 生成唯一ID（简化版本）
func GenerateID() uint64 {
	now := time.Now().UnixNano() / 1000000 // 毫秒时间戳

	if now == lastTimestamp {
		sequence++
	} else {
		sequence = 0
		lastTimestamp = now
	}

	// 组合时间戳和序列号
	id := (now << 22) | (sequence & 0x3FFFFF)

	// 如果序列号溢出，等待下一毫秒
	if sequence >= 0x400000 {
		time.Sleep(time.Millisecond)
		return GenerateID()
	}

	return uint64(id)
}

// GenerateUserID 生成用户ID
func GenerateUserID() uint64 {
	return GenerateID()
}

// GenerateRandomID 生成随机ID（备用方法）
func GenerateRandomID() uint64 {
	b := make([]byte, 8)
	rand.Read(b)

	var id uint64
	for i := 0; i < 8; i++ {
		id = id<<8 + uint64(b[i])
	}

	return id
}
