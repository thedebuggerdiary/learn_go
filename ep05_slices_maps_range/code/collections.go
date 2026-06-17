package main

import (
	"fmt"
	"sort"
)

type Employee struct {
	Name   string
	Dept   string
	Salary int
}

func main() {
	// Slice basics
	s := []int{1, 2, 3}
	s = append(s, 4, 5)
	fmt.Println("slice:", s, "len:", len(s), "cap:", cap(s))

	// Sub-slice shares backing array
	sub := s[1:4]
	sub[0] = 99
	fmt.Println("after sub[0]=99, original:", s)

	// copy for independence
	clone := make([]int, 3)
	copy(clone, s[1:4])
	clone[0] = 0
	fmt.Println("clone after change:", clone, "original unchanged:", s)

	// Map with comma-ok
	scores := map[string]int{"alice": 95, "bob": 87}
	if v, ok := scores["carol"]; ok {
		fmt.Println("carol:", v)
	} else {
		fmt.Println("carol not found")
	}
	delete(scores, "bob")
	fmt.Println("scores after delete:", scores)

	// Employee grouping demo
	employees := []Employee{
		{"Alice", "Engineering", 95000},
		{"Bob", "Marketing", 72000},
		{"Carol", "Engineering", 88000},
		{"Dave", "Marketing", 68000},
		{"Eve", "Engineering", 102000},
		{"Frank", "HR", 65000},
	}

	byDept := make(map[string][]Employee)
	for _, e := range employees {
		byDept[e.Dept] = append(byDept[e.Dept], e)
	}

	depts := make([]string, 0, len(byDept))
	for d := range byDept {
		depts = append(depts, d)
	}
	sort.Strings(depts)

	for _, dept := range depts {
		members := byDept[dept]
		total := 0
		for _, e := range members {
			total += e.Salary
		}
		avg := total / len(members)
		fmt.Printf("%-15s %d employees  avg salary $%d\n", dept, len(members), avg)
	}
}
