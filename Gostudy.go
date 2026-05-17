package main

import "fmt"

func main() {
    var num1, num2 float64
    var op string

    fmt.Println("=== 简易计算器 ===")
    fmt.Println("支持：+ - * /，输入格式：数字 运算符 数字")
    fmt.Println("示例：10 + 5 或 3.14 * 2")

    fmt.Print("\n请输入计算式：")
    fmt.Scan(&num1, &op, &num2)

    var result float64

    switch op {
    case "+":
        result = num1 + num2
    case "-":
        result = num1 - num2
    case "*":
        result = num1 * num2
    case "/":
        if num2 == 0 {
            fmt.Println("错误：除数不能为0")
            return
        }
        result = num1 / num2
    default:
        fmt.Println("错误：不支持的运算符，请使用 + - * /")
        return
    }

    fmt.Printf("\n计算结果：%.2f %s %.2f = %.2f\n", num1, op, num2, result)
}