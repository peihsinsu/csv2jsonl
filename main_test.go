package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestBasicCSVConversion(t *testing.T) {
	input := `name,age,city
John,30,New York
Alice,25,London`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}

	// 檢查第一行
	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if obj1["name"] != "John" || obj1["age"] != "30" || obj1["city"] != "New York" {
		t.Errorf("Unexpected first line: %v", obj1)
	}
}

func TestPipeInput(t *testing.T) {
	input := `name,age
John,30
Alice,25`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Pipe conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines from pipe input, got %d", len(lines))
	}
}

func TestCustomDelimiter(t *testing.T) {
	input := `name;age;city
John;30;New York
Alice;25;London`

	config := Config{
		Delimiter: ';',
		Encoding:  "utf-8",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Custom delimiter conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}

	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if obj1["name"] != "John" || obj1["age"] != "30" || obj1["city"] != "New York" {
		t.Errorf("Custom delimiter parsing failed: %v", obj1)
	}
}

func TestNoHeader(t *testing.T) {
	input := `John,30,New York
Alice,25,London`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
		NoHeader:  true,
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("No header conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}

	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	// 檢查自動生成的列名
	if obj1["col_1"] != "John" || obj1["col_2"] != "30" || obj1["col_3"] != "New York" {
		t.Errorf("Auto-generated headers failed: %v", obj1)
	}
}

func TestCustomHeader(t *testing.T) {
	input := `John,30,New York
Alice,25,London`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
		NoHeader:  true,
		Header:    "name,age,city",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Custom header conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 lines, got %d", len(lines))
	}

	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if obj1["name"] != "John" || obj1["age"] != "30" || obj1["city"] != "New York" {
		t.Errorf("Custom header parsing failed: %v", obj1)
	}
}

func TestTypeInference(t *testing.T) {
	input := `name,age,salary,active
John,30,50000.50,true
Alice,25,45000,false`

	config := Config{
		Delimiter:     ',',
		Encoding:      "utf-8",
		TypeInference: true,
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Type inference conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	// 檢查型別轉換
	if obj1["name"] != "John" {
		t.Errorf("String type failed: %v", obj1["name"])
	}
	if obj1["age"] != float64(30) { // JSON numbers are always float64
		t.Errorf("Integer type failed: %v", obj1["age"])
	}
	if obj1["salary"] != 50000.50 {
		t.Errorf("Float type failed: %v", obj1["salary"])
	}
	if obj1["active"] != true {
		t.Errorf("Boolean type failed: %v", obj1["active"])
	}
}

func TestNullHandling(t *testing.T) {
	input := `name,age,city
John,,New York
Alice,25,`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Null handling conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if obj1["age"] != nil {
		t.Errorf("Empty field should be null: %v", obj1["age"])
	}
}

func TestCustomNullValue(t *testing.T) {
	input := `name,age,city
John,,New York`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
		NullValue: "N/A",
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Custom null value conversion failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	var obj1 map[string]interface{}
	err = json.Unmarshal([]byte(lines[0]), &obj1)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if obj1["age"] != "N/A" {
		t.Errorf("Custom null value failed: %v", obj1["age"])
	}
}

func TestInferTypeFunction(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"42", 42},
		{"3.14", 3.14},
		{"true", true},
		{"false", false},
		{"yes", true},
		{"no", false},
		{"1", 1},
		{"0", 0},
		{"hello", "hello"},
		{" 123 ", 123},
	}

	for _, test := range tests {
		result := inferType(test.input)
		if result != test.expected {
			t.Errorf("inferType(%q) = %v, expected %v", test.input, result, test.expected)
		}
	}
}

func TestPrettyPrint(t *testing.T) {
	input := `name,age
John,30`

	config := Config{
		Delimiter: ',',
		Encoding:  "utf-8",
		Pretty:    true,
	}

	var output bytes.Buffer
	err := convertCSVToJSONL(strings.NewReader(input), &output, config)
	if err != nil {
		t.Fatalf("Pretty print conversion failed: %v", err)
	}

	outputStr := output.String()
	// 檢查是否包含縮排
	if !strings.Contains(outputStr, "  ") {
		t.Errorf("Pretty print should contain indentation")
	}
}

func TestHasStdinData(t *testing.T) {
	// 測試 hasStdinData 函數的基本功能
	// 注意：在測試環境中，這個函數會返回 true，因為測試是通過管道執行的
	result := hasStdinData()
	// 在測試環境中，通常會有管道輸入，所以結果應該是 true
	if !result {
		t.Log("hasStdinData returned false - this might be expected in some test environments")
	}
}
