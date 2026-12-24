package main

import (
	"errors"
	"fmt"
)

type Rectangle struct { // 長方形
	Width  float64 // 幅
	Height float64 // 高さ
}

type Circle struct { // 円
	Radius float64 // 半径
}

type Shape interface {
	Area() float64
	Long() float64
}

// エラー情報
type ValidationError struct {
	Message string
	Field   string
	Value   float64
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("Error : %s", e.Message)
}

// 直方体の計算
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Long() float64 {
	return 2 * (r.Width + r.Height)
}

// 円の計算
func (c Circle) Area() float64 {
	return c.Radius * c.Radius * 3.14
}

func (c Circle) Long() float64 {
	return 2 * c.Radius * 3.14
}

func validateShape(s Shape) error {

	switch v := s.(type) {
	case Rectangle:
		if v.Height <= 0 {
			// NG
			return &ValidationError{
				Value:   v.Height,
				Message: "高さが0以下で不正",
				Field:   "ErorrOfHeight",
			}
		}
		if v.Width <= 0 {
			// NG
			return &ValidationError{
				Value:   v.Width,
				Message: "幅が0以下で不正",
				Field:   "ErorrOfWidth",
			}
		}

	case Circle:
		if v.Radius <= 0 {
			// NG
			return &ValidationError{
				Value:   v.Radius,
				Message: "半径が0以下で不正",
				Field:   "ErorrOfRadius",
			}
		}

	default:
		//return &ValidationError{
		//	Value:   0,
		//	Message: "非対応",
		//}
		return fmt.Errorf("非対応の形式の図形が入力された。")
	}
	return nil
}

func main() {

	// 処理対象の図形スライスを作成
	shapes := []Shape{
		Rectangle{Width: 10.0, Height: 5.0},
		Circle{Radius: 3.0},
		Rectangle{Width: -2.0, Height: 5.0}, // 不正（幅が不正）
		Circle{Radius: -1.0},                // 不正（半径が不正）
		Rectangle{Width: 1.0, Height: 0.0},  // 不正（高さが不正）
	}

	fmt.Println("\n-----図形の検証-----")
	var calcShapes []Shape
	for loop, ss := range shapes {
		fmt.Printf("#%d\n", loop)
		err := validateShape(ss)
		var vlderr *ValidationError
		if err != nil {
			fmt.Printf("型：%T => バリデーションNG\n", ss)

			if errors.As(err, &vlderr) {
				fmt.Println(vlderr.Message)
			}

			//fmt.Println(err)
		} else {
			calcShapes = append(calcShapes, ss)
			fmt.Printf("型：%T => バリデーションOK\n", ss)
		}
	}

	fmt.Println("\n-----検証済み図形の一括計算-----")

	for _, cs := range calcShapes {
		fmt.Printf("型：%T | 面積：%.2f | 周長：%.2f\n", cs, cs.Area(), cs.Long())
	}

}
