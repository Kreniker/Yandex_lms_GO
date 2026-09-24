package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"sort"
	"strings"
)

func getMark(name string) (int, error) {
	url := fmt.Sprintf("http://localhost:8082/mark?name=%s", name)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("errrororororororror")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(string(body))
}

func Compare(name1, name2 string) (string, error) {
	wg := &sync.WaitGroup{}
	var err1, err2 error
	var mark1, mark2 int
	wg.Add(2)
	go func() {
		defer wg.Done()
		mark1, err1 = getMark(name1)
	}()
	go func() {
		defer wg.Done()
		mark2, err2 = getMark(name2)
	}()
	wg.Wait()
	if err1 != nil || err2 != nil {
		return "", fmt.Errorf("Error")
	}
	if mark1 > mark2 {
		return ">", nil
	}
	if mark1 < mark2 {
		return "<", nil
	}
	return "=", nil
}

func Average(names []string) (int, error) {
	wg := &sync.WaitGroup{}
	marks := make([]int, len(names))
	errs := make([]error, len(names))
	wg.Add(len(names))
	for i, name := range names {
		go func(i int, name string) {
			defer wg.Done()
			marks[i], errs[i] = getMark(name)
		}(i, name)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return 0, fmt.Errorf("Error")
		}
	}
	sum := 0
	for _, mark := range marks {
		sum += mark
	}
	if len(names) == 0 {
		return 0, nil
	}
	return sum / len(names), nil
}

func BestStudents(names []string) (string, error) {
	if len(names) == 0 {
		return "", nil
	}
	wg := &sync.WaitGroup{}
	marks := make([]int, len(names))
	errs := make([]error, len(names))
	wg.Add(len(names))
	for i, name := range names {
		go func(i int, name string) {
			defer wg.Done()
			marks[i], errs[i] = getMark(name)
		}(i, name)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return "", fmt.Errorf("Error")
		}
	}
	sum := 0
	for _, mark := range marks {
		sum += mark
	}

	var bests []string

	for i, mark := range marks {
		if mark > sum / len(names) {
			bests = append(bests, names[i])
		}
	}
	sort.Strings(bests)
	return strings.Join(bests, ","), nil
}

func CompareList(names []string) (map[string]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	wg := &sync.WaitGroup{}
	marks := make([]int, len(names))
	errs := make([]error, len(names))
	wg.Add(len(names))
	for i, name := range names {
		go func(i int, name string) {
			defer wg.Done()
			marks[i], errs[i] = getMark(name)
		}(i, name)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("Error")
		}
	}
	sum := 0
	for _, mark := range marks {
		sum += mark
	}
	avg := sum / len(names)

	compare := make(map[string]string)

	for i, mark := range marks {
		if mark > avg {
			compare[names[i]] = ">"
		} else if mark < avg {
			compare[names[i]] = "<"
		} else {
			compare[names[i]] = "="
		}
	}
	return compare, nil
}
