package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	InputFile     string
	OutputFile    string
	Delimiter     rune
	Encoding      string
	NoHeader      bool
	Header        string
	TypeInference bool
	NullValue     string
	Pretty        bool
	Progress      bool
	Help          bool
	Version       bool
}

const VERSION = "0.1.0"

func main() {
	config := parseArgs()

	if config.Help {
		printHelp()
		return
	}

	if config.Version {
		fmt.Printf("csv2jsonl version %s\n", VERSION)
		return
	}

	var reader io.Reader
	var writer io.Writer

	// 檢查是否有輸入檔案或管道輸入
	if config.InputFile == "" || config.InputFile == "-" {
		// 檢查是否有管道輸入
		if !hasStdinData() {
			// 沒有輸入檔案也沒有管道輸入，顯示幫助頁面
			printHelp()
			return
		}
		reader = os.Stdin
	} else {
		file, err := os.Open(config.InputFile)
		if err != nil {
			log.Fatalf("Error opening input file: %v", err)
		}
		defer file.Close()
		reader = file
	}

	// 設置輸出
	if config.OutputFile == "" || config.OutputFile == "-" {
		writer = os.Stdout
	} else {
		file, err := os.Create(config.OutputFile)
		if err != nil {
			log.Fatalf("Error creating output file: %v", err)
		}
		defer file.Close()
		writer = file
	}

	if err := convertCSVToJSONL(reader, writer, config); err != nil {
		log.Fatalf("Conversion error: %v", err)
	}
}

func parseArgs() Config {
	var config Config

	flag.StringVar(&config.OutputFile, "o", "", "Output file path")
	flag.StringVar(&config.OutputFile, "output", "", "Output file path")

	delimiterStr := flag.String("d", ",", "CSV delimiter")
	flag.StringVar(delimiterStr, "delimiter", ",", "CSV delimiter")

	flag.StringVar(&config.Encoding, "e", "utf-8", "Input file encoding")
	flag.StringVar(&config.Encoding, "encoding", "utf-8", "Input file encoding")

	flag.BoolVar(&config.NoHeader, "no-header", false, "Skip header row")
	flag.StringVar(&config.Header, "header", "", "Manual header specification (comma-separated)")
	flag.BoolVar(&config.TypeInference, "type-inference", false, "Enable automatic type inference")
	flag.StringVar(&config.NullValue, "null-value", "", "Custom null value replacement")
	flag.BoolVar(&config.Pretty, "pretty", false, "Pretty-print JSON output")
	flag.BoolVar(&config.Progress, "progress", false, "Show processing progress")
	flag.BoolVar(&config.Help, "h", false, "Show help")
	flag.BoolVar(&config.Help, "help", false, "Show help")
	flag.BoolVar(&config.Version, "V", false, "Show version")
	flag.BoolVar(&config.Version, "version", false, "Show version")

	flag.Parse()

	// 解析分隔符
	if len(*delimiterStr) == 1 {
		config.Delimiter = rune((*delimiterStr)[0])
	} else if *delimiterStr == "\\t" {
		config.Delimiter = '\t'
	} else {
		config.Delimiter = ','
	}

	// 獲取輸入檔案
	args := flag.Args()
	if len(args) > 0 {
		config.InputFile = args[0]
	}
	if len(args) > 1 && config.OutputFile == "" {
		config.OutputFile = args[1]
	}

	return config
}

func convertCSVToJSONL(reader io.Reader, writer io.Writer, config Config) error {
	csvReader := csv.NewReader(reader)
	csvReader.Comma = config.Delimiter

	var headers []string
	var lineCount int

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading CSV: %v", err)
		}

		lineCount++

		// 處理標題行
		if lineCount == 1 {
			if config.NoHeader {
				if config.Header != "" {
					headers = strings.Split(config.Header, ",")
				} else {
					// 自動生成標題
					for i := range record {
						headers = append(headers, fmt.Sprintf("col_%d", i+1))
					}
				}
				// 處理第一行資料
			} else {
				headers = record
				continue
			}
		}

		// 確保標題數量和記錄數量匹配
		if len(headers) != len(record) {
			return fmt.Errorf("header count (%d) doesn't match record count (%d) at line %d",
				len(headers), len(record), lineCount)
		}

		// 轉換為JSON對象
		jsonObj := make(map[string]interface{})
		for i, value := range record {
			key := headers[i]

			// 處理空值
			if value == "" {
				if config.NullValue != "" {
					jsonObj[key] = config.NullValue
				} else {
					jsonObj[key] = nil
				}
				continue
			}

			// 型別推斷
			if config.TypeInference {
				jsonObj[key] = inferType(value)
			} else {
				jsonObj[key] = value
			}
		}

		// 序列化JSON
		var jsonBytes []byte

		if config.Pretty {
			jsonBytes, err = json.MarshalIndent(jsonObj, "", "  ")
		} else {
			jsonBytes, err = json.Marshal(jsonObj)
		}

		if err != nil {
			return fmt.Errorf("error marshaling JSON: %v", err)
		}

		// 寫入輸出
		if _, err := writer.Write(jsonBytes); err != nil {
			return fmt.Errorf("error writing output: %v", err)
		}
		if _, err := writer.Write([]byte("\n")); err != nil {
			return fmt.Errorf("error writing newline: %v", err)
		}
	}

	return nil
}

func inferType(value string) interface{} {
	value = strings.TrimSpace(value)

	// 嘗試解析為整數
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}

	// 嘗試解析為浮點數
	if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
		return floatVal
	}

	// 嘗試解析為布林值
	lowerValue := strings.ToLower(value)
	switch lowerValue {
	case "true", "yes", "1", "on":
		return true
	case "false", "no", "0", "off":
		return false
	}

	// 預設返回字串
	return value
}

// hasStdinData 檢查是否有管道輸入或標準輸入資料
func hasStdinData() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}

	// 檢查是否為管道輸入或重定向
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func printHelp() {
	fmt.Printf(`csv2jsonl version %s - CSV to JSON Lines converter

USAGE:
    csv2jsonl [OPTIONS] [input_file] [output_file]

OPTIONS:
    -d, --delimiter <char>     CSV delimiter (default: ',')
    -e, --encoding <encoding>  Input file encoding (default: 'utf-8')
    -o, --output <file>        Output file path
        --no-header            Skip header row
        --header <names>       Manual header specification (comma-separated)
        --type-inference       Enable automatic type inference
        --null-value <value>   Custom null value replacement
        --pretty               Pretty-print JSON output
        --progress             Show processing progress
    -h, --help                 Show this help message
    -V, --version              Show version information

EXAMPLES:
    # Basic conversion
    csv2jsonl data.csv

    # Pipe input
    cat data.csv | csv2jsonl

    # Custom delimiter and output file
    csv2jsonl -d ';' -o output.jsonl data.csv

    # Pretty print with type inference
    cat data.csv | csv2jsonl --pretty --type-inference

    # No header with custom headers
    csv2jsonl --no-header --header "name,age,city" data.csv
`, VERSION)
}
