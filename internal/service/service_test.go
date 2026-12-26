package service

import "testing"

func TestConvert(t *testing.T) {
	got, err := Convert("Привет")
	if err != nil {
		t.Fatal(err)
	}
	if got != ".--. .-. .. .-- . -" {
		t.Fatalf("получили %q", got)
	}
}

func TestConvertToText(t *testing.T) {
	got, err := Convert(".--. .-. .. .-- . -")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ПРИВЕТ" {
		t.Fatalf("получили %q, ожидали %q", got, "ПРИВЕТ")
	}
}

func TestConvertMultiline(t *testing.T) {
	got, err := Convert(".--. .-. ..\r\n.-- . -")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ПРИВЕТ" {
		t.Fatalf("получили %q, ожидали %q", got, "ПРИВЕТ")
	}
}

func TestConvertSpaces(t *testing.T) {
	_, err := Convert("   ")
	if err == nil {
		t.Fatal("ожидали ошибку для строки из одних пробелов")
	}
}
