package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Rule struct {
	id        int
	cidr      string
	netIP     uint32
	prefixLen int
	mask      uint32
	capacity  int
	occupied  int
}

type User struct {
	id            int
	ipStr         string
	ipVal         uint32
	start         int
	end           int
	matchingRules []int
	success       bool
}

func parseIP(s string) uint32 {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ".")
	a, _ := strconv.Atoi(parts[0])
	b, _ := strconv.Atoi(parts[1])
	c, _ := strconv.Atoi(parts[2])
	d, _ := strconv.Atoi(parts[3])
	return (uint32(a) << 24) | (uint32(b) << 16) | (uint32(c) << 8) | uint32(d)
}

func parseCIDR(s string) (uint32, int, uint32) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "/")
	ipStr := parts[0]
	prefixLen, _ := strconv.Atoi(parts[1])

	netIP := parseIP(ipStr)
	var mask uint32
	if prefixLen == 0 {
		mask = 0
	} else {
		mask = ^uint32(0) << (32 - prefixLen)
	}
	netIP = netIP & mask
	return netIP, prefixLen, mask
}

func nextNonEmptyLine(scanner *bufio.Scanner) string {
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			return line
		}
	}
	return ""
}

func main_b() {
	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	line1 := nextNonEmptyLine(scanner)
	if line1 == "" {
		return
	}
	fields := strings.Fields(line1)
	var p, u int
	if len(fields) >= 2 {
		p, _ = strconv.Atoi(fields[0])
		u, _ = strconv.Atoi(fields[1])
	} else {
		p, _ = strconv.Atoi(fields[0])
		line2 := nextNonEmptyLine(scanner)
		u, _ = strconv.Atoi(strings.TrimSpace(line2))
	}

	rules := make([]Rule, p)
	for i := 0; i < p; i++ {
		line := nextNonEmptyLine(scanner)
		parts := strings.Split(line, ",")
		cidr := strings.TrimSpace(parts[0])
		capVal, _ := strconv.Atoi(strings.TrimSpace(parts[1]))

		netIP, prefixLen, mask := parseCIDR(cidr)
		rules[i] = Rule{
			id:        i,
			cidr:      cidr,
			netIP:     netIP,
			prefixLen: prefixLen,
			mask:      mask,
			capacity:  capVal,
			occupied:  0,
		}
	}

	users := make([]*User, u)
	maxTime := 0
	for i := 0; i < u; i++ {
		line := nextNonEmptyLine(scanner)
		parts := strings.Split(line, ",")
		ipStr := strings.TrimSpace(parts[0])
		start, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		end, _ := strconv.Atoi(strings.TrimSpace(parts[2]))

		if end > maxTime {
			maxTime = end
		}

		ipVal := parseIP(ipStr)
		users[i] = &User{
			id:      i,
			ipStr:   ipStr,
			ipVal:   ipVal,
			start:   start,
			end:     end,
			success: false,
		}
	}

	for _, usr := range users {
		for rIdx, r := range rules {
			if (usr.ipVal & r.mask) == r.netIP {
				usr.matchingRules = append(usr.matchingRules, rIdx)
			}
		}
		sort.Slice(usr.matchingRules, func(i, j int) bool {
			r1 := rules[usr.matchingRules[i]]
			r2 := rules[usr.matchingRules[j]]
			if r1.prefixLen != r2.prefixLen {
				return r1.prefixLen < r2.prefixLen
			}
			return r1.id < r2.id
		})
	}

	sort.Slice(users, func(i, j int) bool {
		u1 := users[i]
		u2 := users[j]
		if u1.start != u2.start {
			return u1.start < u2.start
		}
		if u1.end != u2.end {
			return u1.end < u2.end
		}
		if u1.ipVal != u2.ipVal {
			return u1.ipVal < u2.ipVal
		}
		return u1.id < u2.id
	})

	releasesAt := make([][]int, maxTime+2)
	var activeUsers []*User
	nextUserIdx := 0

	for t := 1; t <= maxTime; t++ {
		releasedCount := len(releasesAt[t])
		for _, rIdx := range releasesAt[t] {
			rules[rIdx].occupied--
		}

		nActive := 0
		for _, usr := range activeUsers {
			if usr.end >= t {
				activeUsers[nActive] = usr
				nActive++
			}
		}
		activeUsers = activeUsers[:nActive]

		newUsersCount := 0
		for nextUserIdx < len(users) && users[nextUserIdx].start == t {
			activeUsers = append(activeUsers, users[nextUserIdx])
			nextUserIdx++
			newUsersCount++
		}

		if releasedCount > 0 || newUsersCount > 0 {
			sort.Slice(activeUsers, func(i, j int) bool {
				u1 := activeUsers[i]
				u2 := activeUsers[j]
				if u1.ipVal != u2.ipVal {
					return u1.ipVal < u2.ipVal
				}
				if u1.start != u2.start {
					return u1.start < u2.start
				}
				if u1.end != u2.end {
					return u1.end < u2.end
				}
				return u1.id < u2.id
			})

			nRemaining := 0
			for _, usr := range activeUsers {
				connected := false
				for _, rIdx := range usr.matchingRules {
					if rules[rIdx].occupied < rules[rIdx].capacity {
						rules[rIdx].occupied++
						usr.success = true
						if usr.end+1 <= maxTime+1 {
							releasesAt[usr.end+1] = append(releasesAt[usr.end+1], rIdx)
						}
						connected = true
						break
					}
				}
				if !connected {
					activeUsers[nRemaining] = usr
					nRemaining++
				}
			}
			activeUsers = activeUsers[:nRemaining]
		}
	}

	ans := make([]string, u)
	for _, usr := range users {
		status := "REJECT"
		if usr.success {
			status = "SUCCESS"
		}
		ans[usr.id] = usr.ipStr + " " + status
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for i := 0; i < u; i++ {
		fmt.Fprintln(out, ans[i])
	}
}