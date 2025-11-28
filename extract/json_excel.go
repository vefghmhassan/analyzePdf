// package extract
//
// import (
//
//	"encoding/json"
//	"fmt"
//	"github.com/xuri/excelize/v2"
//	"os"
//	"path/filepath"
//	"strings"
//
// )
//
// // ساختار Person که تمام بخش‌های داده‌ها را شامل می‌شود
//
//	type Person struct {
//		Name                  string
//		Demographics          map[string]interface{}
//		ReportInfo            map[string]interface{}
//		PsychiatricHistory    map[string]interface{}
//		CriminalHistory       map[string]interface{}
//		IndexOffence          map[string]interface{}
//		Treatment             map[string]interface{}
//		AggressionRisk        map[string]interface{}
//		RiskAssessments       map[string]interface{}
//		CurrentRiskEvaluation map[string]interface{}
//	}
//
//	func FindJsonFilesInDirectory(dirPath string) ([]string, []string, error) {
//		var paths []string
//		var names []string
//		err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
//			if err != nil {
//				return err
//			}
//			// Check if the file is a JSON file
//			if !info.IsDir() && filepath.Ext(path) == ".json" {
//				paths = append(paths, path)
//				names = append(names, info.Name()) // Get just the file name
//			}
//			return nil
//		})
//		if err != nil {
//			return nil, nil, err
//		}
//		return paths, names, nil
//	}
//
// // تبدیل داده‌های JSON به Excel
//
//	func ConvertJsonListToExcel(filePaths []string, outputPath string) error {
//		var allRows []Person
//		headers := []string{"Name", "Date_of_Birth", "Age", "Sex", "Current_Legal_Status", "Diagnosis", "Index_Offence", "Criminal_History", "Hospital_Recommendation"}
//
//		// پردازش هر فایل JSON
//		for _, path := range filePaths {
//			flatData, err := parseAndFlatten(path)
//			if err != nil {
//				return fmt.Errorf("failed to process file %s: %w", path, err)
//			}
//
//			// ساخت داده‌ها برای هر فرد
//			person := Person{
//				Name:                  "testsbe",
//				Demographics:          extractSection(flatData, "Demographics"),
//				ReportInfo:            extractSection(flatData, "Report_Info"),
//				PsychiatricHistory:    extractSection(flatData, "Psychiatric_Medical_History"),
//				CriminalHistory:       extractSection(flatData, "Criminal_History"),
//				IndexOffence:          extractSection(flatData, "Index_Offence"),
//				Treatment:             extractSection(flatData, "Treatment"),
//				AggressionRisk:        extractSection(flatData, "Aggression_Risk"),
//				RiskAssessments:       extractSection(flatData, "Risk_Assessments"),
//				CurrentRiskEvaluation: extractSection(flatData, "Current_Risk_Evaluation"),
//			}
//			allRows = append(allRows, person)
//		}
//
//		// ایجاد فایل Excel
//		f := excelize.NewFile()
//		sheet := "Data"
//		f.SetSheetName("Sheet1", sheet)
//
//		// نوشتن هدرها
//		for i, h := range headers {
//			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
//			f.SetCellValue(sheet, cell, h)
//		}
//
//		// نوشتن داده‌ها برای هر فرد
//		for r, person := range allRows {
//			rowNum := r + 2
//			f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), person.Name)
//			f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), person.Demographics["Date_of_Birth"])
//			f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), person.Demographics["Age"])
//			f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), person.Demographics["Sex"])
//			f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), person.ReportInfo["Current_Legal_Status"])
//			f.SetCellValue(sheet, fmt.Sprintf("F%d", rowNum), person.PsychiatricHistory["Diagnoses.Primary.Specific_Diagnosis"])
//			f.SetCellValue(sheet, fmt.Sprintf("G%d", rowNum), person.IndexOffence["Most_Serious_Index_Offence"])
//			f.SetCellValue(sheet, fmt.Sprintf("H%d", rowNum), person.CriminalHistory["Previous_General_Charges"])
//			f.SetCellValue(sheet, fmt.Sprintf("I%d", rowNum), person.ReportInfo["Hospital_Recommendation"])
//		}
//
//		// ذخیره فایل Excel
//		if err := f.SaveAs(outputPath); err != nil {
//			return fmt.Errorf("failed to save excel: %w", err)
//		}
//
//		return nil
//	}
//
// // استخراج بخشی از داده‌ها
//
//	func extractSection(flatData map[string]interface{}, section string) map[string]interface{} {
//		sectionData := make(map[string]interface{})
//		for key, value := range flatData {
//			if strings.HasPrefix(key, section) {
//				sectionData[key] = value
//			}
//		}
//		return sectionData
//	}
//
// // پردازش داده‌های فلت
//
//	func parseAndFlatten(path string) (map[string]interface{}, error) {
//		bytes, err := os.ReadFile(path)
//		if err != nil {
//			return nil, err
//		}
//
//		var raw map[string]interface{}
//		if err := json.Unmarshal(bytes, &raw); err != nil {
//			return nil, err
//		}
//
//		flat := make(map[string]interface{})
//		flatten("", raw, flat)
//		return flat, nil
//	}
//
// // فلت کردن داده‌های JSON به شکل فلت (دور زدن بخش‌های تو در تو)
//
//	func flatten(prefix string, src interface{}, dest map[string]interface{}) {
//		switch val := src.(type) {
//		case map[string]interface{}:
//			for k, v := range val {
//				newKey := k
//				if prefix != "" {
//					newKey = prefix + "." + k
//				}
//				flatten(newKey, v, dest)
//			}
//		case []interface{}:
//			// برای آرایه‌ها
//			if len(val) == 0 {
//				dest[prefix] = ""
//				return
//			}
//			if _, isObj := val[0].(map[string]interface{}); isObj {
//				b, _ := json.Marshal(val)
//				dest[prefix] = string(b)
//			} else {
//				strs := make([]string, len(val))
//				for i, v := range val {
//					strs[i] = fmt.Sprintf("%v", v)
//				}
//				dest[prefix] = strings.Join(strs, ", ")
//			}
//		default:
//			dest[prefix] = val
//		}
//	}
package extract

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"strings"
)

var sections = []string{
	"Report_Info",
	"Hearing",
	"Demographics",
	"Home_Configuration_First16Years",
	"Childhood_Abuse",
	"Perpetrators",
	"Adverse_Childhood_Experiences",
	"Family_History",
	"Psychiatric_Medical_History",
	"Hospital_Transfers",
	"Escape_Absconding",
	"Diagnoses",
	"Secondary",
	"Tertiary",
	"Intelligence_Testing",
	"Criminal_History",
	"Index_Offence",
	"Dates",
	"Violent_or_Sexual_Details",
	"Treatment",
	"Current_Treatment",
	"Medication_Details",
	"Compliance",
	"Aggression_Risk",
	"Past_Review_Period",
	"Current_Review_Period",
	"Risk_Assessments",
}

// ---------------- FLATTEN -------------------

func flatten(prefix string, src interface{}, dest map[string]interface{}) {
	switch value := src.(type) {

	case map[string]interface{}:
		for k, v := range value {
			newKey := k
			if prefix != "" {
				newKey = prefix + "." + k
			}
			flatten(newKey, v, dest)
		}

	case []interface{}:
		b, _ := json.Marshal(value)
		dest[prefix] = string(b)

	default:
		dest[prefix] = value
	}
}

func parseAndFlatten(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]interface{}
	json.Unmarshal(data, &raw)

	flat := make(map[string]interface{})
	flatten("", raw, flat)
	return flat, nil
}

// ---------------- Helpers -------------------

//func extractNameID(file string) (string, string) {
//	base := strings.TrimSuffix(file, filepath.Ext(file))
//	parts := strings.Split(base, "-")
//	if len(parts) >= 2 {
//		return parts[1], parts[0]
//	}
//	return base, ""
//}

func extractNameID(file string) (string, string) {
	// حذف پسوند
	base := strings.TrimSuffix(file, filepath.Ext(file))

	// ساخت هش از نام
	h := sha1.New()
	h.Write([]byte(base))
	hashBytes := h.Sum(nil)

	// تبدیل 8 بایت اول به uint64
	num := binary.BigEndian.Uint64(hashBytes[:8])

	// عدد مثبت و کوچک‌تر (مثلاً 4 رقمی)
	id := num % 10000 // مقدار 0..9999

	// تبدیل به string
	idStr := fmt.Sprintf("%04d", id)

	return base, idStr
}

func ensureHeaders(f *excelize.File, sheet string, headers []string) {
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
}

func writeRow(f *excelize.File, sheet string, row int, values []interface{}) {
	for i, v := range values {
		cell, _ := excelize.CoordinatesToCellName(i+1, row)
		f.SetCellValue(sheet, cell, v)
	}
}

// FindJsonFilesInDirectory گشتن داخل یک فولدر و پیدا کردن تمام فایل های JSON
func FindJsonFilesInDirectory(dirPath string) ([]string, []string, error) {
	var paths []string
	var names []string

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// فقط فایل ها
		if info.IsDir() {
			return nil
		}

		// پسوند json
		if strings.ToLower(filepath.Ext(info.Name())) == ".json" {
			paths = append(paths, path)
			names = append(names, info.Name())
		}

		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	return paths, names, nil
}

// ------------- MAIN FUNCTION --------------------
func ConvertJsonListToExcel(jsonFiles []string, outputPath string) error {
	return ConvertAllJsonToOneExcel(jsonFiles, outputPath)
}
func ConvertAllJsonToOneExcel(jsonFiles []string, outputPath string) error {

	f := excelize.NewFile()

	// ساخت شیت‌های اصلی
	for i, sec := range sections {
		if i == 0 {
			f.SetSheetName("Sheet1", sec)
		} else {
			f.NewSheet(sec)
		}
	}

	// هدر ثابت
	for _, sec := range sections {
		ensureHeaders(f, sec, []string{"FileName", "ID"})
	}

	// پردازش هر JSON
	for _, path := range jsonFiles {

		fileName := filepath.Base(path)
		name, id := extractNameID(fileName)

		flat, err := parseAndFlatten(path)
		if err != nil {
			return err
		}

		for _, sec := range sections {

			// پیدا کردن کلیدهای مرتبط با آن بخش
			keys := []string{}
			values := []interface{}{name, id} // ستون‌های ثابت

			for k, v := range flat {
				if strings.HasPrefix(k, sec+".") {
					pure := strings.TrimPrefix(k, sec+".")
					keys = append(keys, pure)
					values = append(values, v)
				}
			}

			// اگر داده‌ای نبود → ردیف با فقط نام و ID اضافه می‌شود
			if len(keys) == 0 {
				rows, _ := f.GetRows(sec)
				writeRow(f, sec, len(rows)+1, values)
				continue
			}

			// باید هدرها را هم‌تراز کنیم
			rows, _ := f.GetRows(sec)
			headerRow := rows[0]

			// ساخت هدرهای جدید
			for _, key := range keys {
				if !contains(headerRow, key) {
					headerRow = append(headerRow, key)
					cell, _ := excelize.CoordinatesToCellName(len(headerRow), 1)
					f.SetCellValue(sec, cell, key)
				}
			}

			// ساخت ردیف داده
			rowData := make([]interface{}, len(headerRow))
			rowData[0] = name
			rowData[1] = id

			// مقداردهی به ستون درست
			for i, h := range headerRow {
				for j, key := range keys {
					if h == key {
						rowData[i] = values[j+2]
					}
				}
			}

			writeRow(f, sec, len(rows)+1, rowData)
		}
	}

	return f.SaveAs(outputPath)
}

func contains(list []string, t string) bool {
	for _, v := range list {
		if v == t {
			return true
		}
	}
	return false
}
