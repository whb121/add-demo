package main

import (
	"bufio"   // 用于读取控制台输入
	"fmt"     // 用于输入输出
	"os"      // 用于获取标准输入
	"strconv" // 用于字符串转数字
	"strings" // 用于处理字符串
)

func main() {
	// 1. 提示用户输入两个数
	fmt.Println("请输入两个数字（用空格分隔，例如：10 20）：")

	// 2. 读取控制台输入
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan() // 读取一行输入
	input := scanner.Text()

	// 3. 分割输入的字符串为两个部分
	parts := strings.Fields(input) // 按空格分割，自动忽略多余空格
	if len(parts) != 2 {
		fmt.Println("错误：请输入且仅输入两个数字，用空格分隔！")
		return
	}

	// 4. 将字符串转换为浮点数（支持整数/小数）
	num1, err1 := strconv.ParseFloat(parts[0], 64)
	num2, err2 := strconv.ParseFloat(parts[1], 64)
	if err1 != nil || err2 != nil {
		fmt.Println("错误：输入的不是有效数字！")
		return
	}

	// 5. 计算两数之和并输出
	sum := num1 + num2
	fmt.Printf("%.2f + %.2f = %.2f\n", num1, num2, sum)
}
