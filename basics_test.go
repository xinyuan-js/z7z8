package main

import "testing"

type user struct {
	Name string
	Age  int
}

func TestVariablesAndControlFlow(t *testing.T) {
	name := "go"
	count := 3

	if name != "go" || count != 3 {
		t.Fatalf("unexpected values: name=%q count=%d", name, count)
	}
}

func TestSlicesAndMaps(t *testing.T) {
	numbers := []int{1, 2, 3}
	numbers = append(numbers, 4)

	labels := map[string]string{
		"lang": "go",
	}

	if len(numbers) != 4 || labels["lang"] != "go" {
		t.Fatalf("unexpected collection values: numbers=%v labels=%v", numbers, labels)
	}
}

func TestStructMethodAndInterface(t *testing.T) {
	u := user{Name: "Ada", Age: 36}

	if greeting(u) != "Ada is 36" {
		t.Fatalf("unexpected greeting for %#v", u)
	}
}

func greeting(u user) string {
	return u.Name + " is " + itoa(u.Age)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	return string(digits)
}
