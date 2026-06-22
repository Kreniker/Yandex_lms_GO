package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func ToCamelCase(s string) string {
	if len(s) == 0 {
		return ""
	}
	normS := strings.Replace(s, "-", "_", -1)
	list := strings.Split(normS, "_")
	res := list[0]
	for i := 1; i < len(list); i++ {
		tmp := strings.ToUpper(string(list[i][0]))
		for _, let := range list[i][1:] {
			tmp = tmp + string(let)
		}
		res = res + tmp
	}
	fmt.Println(res)
	return res
}

func duplicate_count(s1 string) (c int) {
	m := make(map[rune]int)
	for _, v := range strings.ToLower(s1) {
		m[v]++
		if m[v] == 2 {
			c++
		}
	}
	return
}

func IpsBetween(start, end string) uint32 {

	st := strings.Split(start, ".")
	ed := strings.Split(end, ".")
	var totalCount uint32

	for i := 4; i > 0; i-- {
		endNum, _ := strconv.Atoi(ed[i-1])
		startNum, _ := strconv.Atoi(st[i-1])

		if diff := uint32(endNum) - uint32(startNum); diff != 0 {
			totalCount += diff * uint32(math.Pow(256, 4-float64(i)))
		}

	}

	return totalCount
}

func stringsEqual(str1, str2 string) bool {
	if len(str1) != len(str2) {
		return false
	}
	for i := 0; i < len(str1); i++ {
		if !(str2[i] == '?' || str1[i] == str2[i]) {
			return false
		}
	}
	return true
}

func findWithJoker(str, find string) []int {
	res := make([]int, 0)
	l := len(find)
	for i := 0; i < len(str)-l+1; i++ {
		if stringsEqual(str[i:i+l], find) {
			res = append(res, i)
		}
	}
	return res
}

