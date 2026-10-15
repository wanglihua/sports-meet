package core

func NumToChinese(num int32) string {
	if num == 1 {
		return "一"
	}

	if num == 2 {
		return "二"
	}
	if num == 3 {
		return "三"
	}

	if num == 4 {
		return "四"
	}

	if num == 5 {
		return "五"
	}

	if num == 6 {
		return "六"
	}

	if num == 7 {
		return "七"
	}

	if num == 8 {
		return "八"
	}

	if num == 9 {
		return "九"
	}

	if num == 10 {
		return "十"
	}

	return "未知数字"
}
