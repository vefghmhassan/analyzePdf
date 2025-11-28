// package main
//
// import (
//
//	"encoding/csv"
//	"encoding/json"
//	"fmt"
//	"os"
//	"path/filepath"
//	"strings"
//
// )
//
// // ORBCase defines the subset of fields we flatten into the SPSS-ready CSV.
// // We do NOT need to model the entire JSON template here – only what we export.
//
//	type ORBCase struct {
//		ReportInfo struct {
//			DateOfReport       string `json:"Date_of_Report"`
//			CurrentORBStatus   string `json:"Current_ORB_Status"`
//			CurrentLegalStatus string `json:"Current_Legal_Status"`
//			Setting            string `json:"Setting"`
//		} `json:"Report_Info"`
//
//		Demographics struct {
//			Age       string `json:"Age"`
//			Sex       string `json:"Sex"`
//			Gender    string `json:"Gender"`
//			Race      string `json:"Race_Ethnicity"`
//			Marital   string `json:"Marital_Status"`
//			Education string `json:"Education"`
//
//			ChildhoodAbuse struct {
//				History string `json:"History_of_Childhood_Abuse"`
//			} `json:"Childhood_Abuse"`
//		} `json:"Demographics"`
//
//		PsychiatricHistory struct {
//			PreviousHospitalization    string `json:"Previous_Hospitalization"`
//			SelfHarmHistory            string `json:"Self_Harm_History"`
//			SuicideAttemptHistory      string `json:"Suicide_Attempt_History"`
//			ForensicLengthOfStayMonths string `json:"Forensic_Length_of_Stay_Months"`
//		} `json:"Psychiatric_Medical_History"`
//
//		CriminalHistory struct {
//			PreviousGeneralCharges string `json:"Previous_General_Charges"`
//			PreviousViolentCharges string `json:"Previous_Violent_Charges"`
//			PreviousSexualCharges  string `json:"Previous_Sexual_Charges"`
//		} `json:"Criminal_History"`
//
//		IndexOffence struct {
//			TotalIndexOffences string `json:"Total_Index_Offences"`
//			Intoxication       string `json:"Intoxication_at_Index"`
//		} `json:"Index_Offence"`
//
//		Treatment struct {
//			Compliance struct {
//				CurrentMedicationCompliance string `json:"Current_Medication_Compliance"`
//			} `json:"Compliance"`
//		} `json:"Treatment"`
//
//		// ساختار جدید Aggression_Risk – الان فقط برای CSV لازم نداریمش
//		AggressionRisk struct {
//			// اگر بعدا خواستی می‌تونی Past_Violence و غیره رو هم اینجا مدل کنی
//		} `json:"Aggression_Risk"`
//
//		// Risk_Assessments الان در سطح بالا است، نه زیر Aggression_Risk
//		RiskAssessments struct {
//			PCL_R      string `json:"PCL_R"`
//			VRAG       string `json:"VRAG"`
//			HCR_20     string `json:"HCR_20"`
//			LSI_R      string `json:"LSI_R"`
//			RRASOR     string `json:"RRASOR"`
//			Static99   string `json:"Static_99"`
//			Stable2007 string `json:"Stable_2007"`
//			RSVP       string `json:"RSVP"`
//		} `json:"Risk_Assessments"`
//
//		// این هم در JSON جدید سطح بالاست
//		CurrentRiskEvaluation string `json:"Current_Risk_Evaluation"`
//	}
//
// // spssHeaders defines the flat variable schema for the CSV output.
// // Most identifiers remain strings; selected clinical / binary variables are
// // numerically coded (0/1/99) following the user's ORB coding style.
//
//	var spssHeaders = []string{
//		"file_name",            // string identifier (source JSON)
//		"report_date",          // string YYYY-MM-DD
//		"current_orb_status",   // string (e.g., detention, CD, AD)
//		"current_legal_status", // string
//		"setting",              // string
//		"age_years",            // numeric-as-string
//
//		"sex_code",                     // 0 = female, 1 = male, 99 = not mentioned/other
//		"child_abuse_history_code",     // 0 = no, 1 = yes, 99 = not mentioned/unclear
//		"previous_hosp_code",           // 0 = no, 1 = yes, 99 = not mentioned/unclear
//		"self_harm_history_code",       // 0 = no, 1 = yes, 99 = not mentioned/unclear
//		"suicide_attempt_history_code", // 0 = no, 1 = yes, 99 = not mentioned/unclear
//
//		"forensic_los_months", // numeric-as-string
//
//		"prev_general_charges", // string summary
//		"prev_violent_charges", // string summary
//		"prev_sexual_charges",  // string summary
//		"index_total_offences", // numeric-as-string if available
//		"index_intox_code",     // 0 = no, 1 = yes, 99 = not mentioned/unclear
//
//		"current_med_compliance_code", // 0 = non/poor, 1 = good/compliant, 99 = not mentioned/unclear
//
//		"current_risk_eval", // string
//		"pcl_r",             // string score
//		"vrag",              // string score/category
//		"hcr_20",            // string score
//		"lsi_r",             // string score
//		"static_99",         // string score
//		"stable_2007",       // string score
//		"rsvp",              // string summary
//	}
//
// // BuildSPSSCSVFromJSONDir scans a directory for *_extracted.json files,
// // flattens selected fields, applies numeric recoding, and writes an
// // SPSS-ready CSV file.
//
//	func BuildSPSSCSVFromJSONDir(jsonDir, csvPath string) error {
//		entries, err := os.ReadDir(jsonDir)
//		if err != nil {
//			return fmt.Errorf("read json dir: %w", err)
//		}
//
//		f, err := os.Create(csvPath)
//		if err != nil {
//			return fmt.Errorf("create csv: %w", err)
//		}
//		defer f.Close()
//
//		writer := csv.NewWriter(f)
//		defer writer.Flush()
//
//		// Write header
//		if err := writer.Write(spssHeaders); err != nil {
//			return fmt.Errorf("write header: %w", err)
//		}
//
//		for _, e := range entries {
//			if e.IsDir() {
//				continue
//			}
//			if !strings.HasSuffix(e.Name(), "_extracted.json") {
//				continue
//			}
//
//			fullPath := filepath.Join(jsonDir, e.Name())
//			data, err := os.ReadFile(fullPath)
//			if err != nil {
//				fmt.Fprintf(os.Stderr, "warning: cannot read %s: %v\n", fullPath, err)
//				continue
//			}
//
//			var c ORBCase
//			if err := json.Unmarshal(data, &c); err != nil {
//				fmt.Fprintf(os.Stderr, "warning: cannot parse %s: %v\n", fullPath, err)
//				continue
//			}
//
//			row := buildSPSSRow(e.Name(), &c)
//			if err := writer.Write(row); err != nil {
//				fmt.Fprintf(os.Stderr, "warning: cannot write row for %s: %v\n", fullPath, err)
//				continue
//			}
//		}
//
//		writer.Flush()
//		if err := writer.Error(); err != nil {
//			return fmt.Errorf("csv flush: %w", err)
//		}
//
//		return nil
//	}
//
// // buildSPSSRow flattens a single ORBCase + filename into a CSV row.
// //func buildSPSSRow(fileName string, c *ORBCase) []string {
// //	sexCode := encodeSex(c.Demographics.Sex)
// //	childAbuseCode := encodeYesNoUnknown(c.Demographics.ChildhoodAbuse.History)
// //	prevHospCode := encodeYesNoUnknown(c.PsychiatricHistory.PreviousHospitalization)
// //	selfHarmCode := encodeYesNoUnknown(c.PsychiatricHistory.SelfHarmHistory)
// //	suicideAttemptCode := encodeYesNoUnknown(c.PsychiatricHistory.SuicideAttemptHistory)
// //
// //	indexIntoxCode := encodeIntoxication(c.IndexOffence.Intoxication)
// //	medComplianceCode := encodeMedicationCompliance(c.Treatment.Compliance.CurrentMedicationCompliance)
// //
// //	return []string{
// //		fileName,
// //		strings.TrimSpace(c.ReportInfo.DateOfReport),
// //		strings.TrimSpace(c.ReportInfo.CurrentORBStatus),
// //		strings.TrimSpace(c.ReportInfo.CurrentLegalStatus),
// //		strings.TrimSpace(c.ReportInfo.Setting),
// //		strings.TrimSpace(c.Demographics.Age),
// //
// //		sexCode,
// //		childAbuseCode,
// //		prevHospCode,
// //		selfHarmCode,
// //		suicideAttemptCode,
// //
// //		strings.TrimSpace(c.PsychiatricHistory.ForensicLengthOfStayMonths),
// //
// //		strings.TrimSpace(c.CriminalHistory.PreviousGeneralCharges),
// //		strings.TrimSpace(c.CriminalHistory.PreviousViolentCharges),
// //		strings.TrimSpace(c.CriminalHistory.PreviousSexualCharges),
// //		strings.TrimSpace(c.IndexOffence.TotalIndexOffences),
// //		indexIntoxCode,
// //
// //		medComplianceCode,
// //
// //		strings.TrimSpace(c.AggressionRisk.CurrentRiskEvaluation),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.PCL_R),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.VRAG),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.HCR_20),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.LSI_R),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.Static99),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.Stable2007),
// //		strings.TrimSpace(c.AggressionRisk.RiskAssessments.RSVP),
// //	}
// //}
//
//	func buildSPSSRow(fileName string, c *ORBCase) []string {
//		sexCode := encodeSex(c.Demographics.Sex)
//		childAbuseCode := encodeYesNoUnknown(c.Demographics.ChildhoodAbuse.History)
//		prevHospCode := encodeYesNoUnknown(c.PsychiatricHistory.PreviousHospitalization)
//		selfHarmCode := encodeYesNoUnknown(c.PsychiatricHistory.SelfHarmHistory)
//		suicideAttemptCode := encodeYesNoUnknown(c.PsychiatricHistory.SuicideAttemptHistory)
//
//		indexIntoxCode := encodeIntoxication(c.IndexOffence.Intoxication)
//		medComplianceCode := encodeMedicationCompliance(c.Treatment.Compliance.CurrentMedicationCompliance)
//
//		return []string{
//			fileName,
//			strings.TrimSpace(c.ReportInfo.DateOfReport),
//			strings.TrimSpace(c.ReportInfo.CurrentORBStatus),
//			strings.TrimSpace(c.ReportInfo.CurrentLegalStatus),
//			strings.TrimSpace(c.ReportInfo.Setting),
//			strings.TrimSpace(c.Demographics.Age),
//
//			sexCode,
//			childAbuseCode,
//			prevHospCode,
//			selfHarmCode,
//			suicideAttemptCode,
//
//			strings.TrimSpace(c.PsychiatricHistory.ForensicLengthOfStayMonths),
//
//			strings.TrimSpace(c.CriminalHistory.PreviousGeneralCharges),
//			strings.TrimSpace(c.CriminalHistory.PreviousViolentCharges),
//			strings.TrimSpace(c.CriminalHistory.PreviousSexualCharges),
//			strings.TrimSpace(c.IndexOffence.TotalIndexOffences),
//			indexIntoxCode,
//
//			medComplianceCode,
//
//			// این دو خط با ساختار جدید هماهنگ شده‌اند:
//			strings.TrimSpace(c.CurrentRiskEvaluation),
//			strings.TrimSpace(c.RiskAssessments.PCL_R),
//			strings.TrimSpace(c.RiskAssessments.VRAG),
//			strings.TrimSpace(c.RiskAssessments.HCR_20),
//			strings.TrimSpace(c.RiskAssessments.LSI_R),
//			strings.TrimSpace(c.RiskAssessments.Static99),
//			strings.TrimSpace(c.RiskAssessments.Stable2007),
//			strings.TrimSpace(c.RiskAssessments.RSVP),
//		}
//	}
//
// // encodeSex maps Sex text to numeric codes: 0=female, 1=male, 99=unknown/other.
//
//	func encodeSex(raw string) string {
//		s := strings.ToLower(strings.TrimSpace(raw))
//		if s == "" || s == "not mentioned" {
//			return "99"
//		}
//		if strings.Contains(s, "female") || strings.Contains(s, "woman") || strings.Contains(s, "girl") {
//			return "0"
//		}
//		if strings.Contains(s, "male") || strings.Contains(s, "man") || strings.Contains(s, "boy") {
//			return "1"
//		}
//		return "99"
//	}
//
// // encodeYesNoUnknown maps yes/no-style narrative text into 0/1/99.
//
//	func encodeYesNoUnknown(raw string) string {
//		s := strings.ToLower(strings.TrimSpace(raw))
//		if s == "" || s == "not mentioned" {
//			return "99"
//		}
//
//		// Clear "no" signal first so "no history of ..." is 0, not 1.
//		if s == "no" || strings.HasPrefix(s, "no ") || strings.Contains(s, "no history") {
//			return "0"
//		}
//
//		// Any positive history / presence
//		if s == "yes" || strings.HasPrefix(s, "yes ") ||
//			strings.Contains(s, "history of") ||
//			strings.Contains(s, "pattern of") ||
//			strings.Contains(s, "previous") ||
//			strings.Contains(s, "prior") {
//			return "1"
//		}
//
//		return "99"
//	}
//
// // encodeIntoxication maps intoxication-at-index text to 0/1/99.
//
//	func encodeIntoxication(raw string) string {
//		s := strings.ToLower(strings.TrimSpace(raw))
//		if s == "" || s == "not mentioned" {
//			return "99"
//		}
//		if strings.Contains(s, "not intoxicated") || strings.Contains(s, "sober") {
//			return "0"
//		}
//		if strings.Contains(s, "intoxicated") ||
//			strings.Contains(s, "under the influence") ||
//			strings.Contains(s, "drunk") ||
//			strings.Contains(s, "alcohol") ||
//			strings.Contains(s, "cannabis") ||
//			strings.Contains(s, "drug") {
//			return "1"
//		}
//		return "99"
//	}
//
// // encodeMedicationCompliance maps narrative compliance to 0/1/99.
//
//	func encodeMedicationCompliance(raw string) string {
//		s := strings.ToLower(strings.TrimSpace(raw))
//		if s == "" || s == "not mentioned" {
//			return "99"
//		}
//
//		if strings.Contains(s, "noncompliant") ||
//			strings.Contains(s, "non-compliant") ||
//			strings.Contains(s, "poor compliance") ||
//			strings.Contains(s, "stopped medication") ||
//			strings.Contains(s, "stopped taking") {
//			return "0"
//		}
//
//		if strings.Contains(s, "compliant") ||
//			strings.Contains(s, "good compliance") ||
//			strings.Contains(s, "adherent") {
//			return "1"
//		}
//
//		return "99"
//	}
package utils

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ORBCase struct {
	ReportInfo struct {
		DateOfReport       string `json:"Date_of_Report"`
		CurrentORBStatus   string `json:"Current_ORB_Status"`
		CurrentLegalStatus string `json:"Current_Legal_Status"`
		Setting            string `json:"Setting"`
	} `json:"Report_Info"`

	Demographics struct {
		Age       string `json:"Age"`
		Sex       string `json:"Sex"`
		Gender    string `json:"Gender"`
		Race      string `json:"Race_Ethnicity"`
		Marital   string `json:"Marital_Status"`
		Education string `json:"Education"`

		ChildhoodAbuse struct {
			History string `json:"History_of_Childhood_Abuse"`
		} `json:"Childhood_Abuse"`
	} `json:"Demographics"`

	PsychiatricHistory struct {
		PreviousHospitalization    string `json:"Previous_Hospitalization"`
		SelfHarmHistory            string `json:"Self_Harm_History"`
		SuicideAttemptHistory      string `json:"Suicide_Attempt_History"`
		ForensicLengthOfStayMonths string `json:"Forensic_Length_of_Stay_Months"`
	} `json:"Psychiatric_Medical_History"`

	CriminalHistory struct {
		PreviousGeneralCharges string `json:"Previous_General_Charges"`
		PreviousViolentCharges string `json:"Previous_Violent_Charges"`
		PreviousSexualCharges  string `json:"Previous_Sexual_Charges"`
	} `json:"Criminal_History"`

	IndexOffence struct {
		TotalIndexOffences string `json:"Total_Index_Offences"`
		Intoxication       string `json:"Intoxication_at_Index"`
	} `json:"Index_Offence"`

	Treatment struct {
		Compliance struct {
			CurrentMedicationCompliance string `json:"Current_Medication_Compliance"`
		} `json:"Compliance"`
	} `json:"Treatment"`

	RiskAssessments struct {
		PCL_R      string `json:"PCL_R"`
		VRAG       string `json:"VRAG"`
		HCR_20     string `json:"HCR_20"`
		LSI_R      string `json:"LSI_R"`
		RRASOR     string `json:"RRASOR"`
		Static99   string `json:"Static_99"`
		Stable2007 string `json:"Stable_2007"`
		RSVP       string `json:"RSVP"`
	} `json:"Risk_Assessments"`

	CurrentRiskEvaluation string `json:"Current_Risk_Evaluation"`
}

var spssHeaders = []string{
	"file_name",
	"report_date",
	"current_orb_status",
	"current_legal_status",
	"setting",
	"age_years",

	"sex_code",
	"child_abuse_history_code",
	"previous_hosp_code",
	"self_harm_history_code",
	"suicide_attempt_history_code",

	"forensic_los_months",

	"prev_general_charges",
	"prev_violent_charges",
	"prev_sexual_charges",
	"index_total_offences",
	"index_intox_code",

	"current_med_compliance_code",

	"current_risk_eval",
	"pcl_r",
	"vrag",
	"hcr_20",
	"lsi_r",
	"static_99",
	"stable_2007",
	"rsvp",
}

func BuildSPSSCSVFromJSONDir(jsonDir, csvPath string) error {
	entries, err := os.ReadDir(jsonDir)
	if err != nil {
		return fmt.Errorf("read json dir: %w", err)
	}

	f, err := os.Create(csvPath)
	if err != nil {
		return fmt.Errorf("create csv: %w", err)
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	if err := writer.Write(spssHeaders); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(e.Name(), "_extracted.json") {
			continue
		}

		fullPath := filepath.Join(jsonDir, e.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			fmt.Println("warning:", err)
			continue
		}

		var c ORBCase
		if err := json.Unmarshal(data, &c); err != nil {
			fmt.Println("warning:", err)
			continue
		}

		row := buildSPSSRow(e.Name(), &c)
		writer.Write(row)
	}

	return writer.Error()
}

func buildSPSSRow(fileName string, c *ORBCase) []string {

	sexCode := encodeSex(c.Demographics.Sex)
	childAbuseCode := encodeYesNoUnknown(c.Demographics.ChildhoodAbuse.History)
	prevHospCode := encodeYesNoUnknown(c.PsychiatricHistory.PreviousHospitalization)
	selfHarmCode := encodeYesNoUnknown(c.PsychiatricHistory.SelfHarmHistory)
	suicideAttemptCode := encodeYesNoUnknown(c.PsychiatricHistory.SuicideAttemptHistory)

	indexIntoxCode := encodeIntoxication(c.IndexOffence.Intoxication)
	medComplianceCode := encodeMedicationCompliance(c.Treatment.Compliance.CurrentMedicationCompliance)

	return []string{
		fileName,
		strings.TrimSpace(c.ReportInfo.DateOfReport),
		strings.TrimSpace(c.ReportInfo.CurrentORBStatus),
		strings.TrimSpace(c.ReportInfo.CurrentLegalStatus),
		strings.TrimSpace(c.ReportInfo.Setting),
		strings.TrimSpace(c.Demographics.Age),

		sexCode,
		childAbuseCode,
		prevHospCode,
		selfHarmCode,
		suicideAttemptCode,

		c.PsychiatricHistory.ForensicLengthOfStayMonths,

		c.CriminalHistory.PreviousGeneralCharges,
		c.CriminalHistory.PreviousViolentCharges,
		c.CriminalHistory.PreviousSexualCharges,
		c.IndexOffence.TotalIndexOffences,
		indexIntoxCode,

		medComplianceCode,

		c.CurrentRiskEvaluation,
		c.RiskAssessments.PCL_R,
		c.RiskAssessments.VRAG,
		c.RiskAssessments.HCR_20,
		c.RiskAssessments.LSI_R,
		c.RiskAssessments.Static99,
		c.RiskAssessments.Stable2007,
		c.RiskAssessments.RSVP,
	}
}

func encodeSex(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "not mentioned" {
		return "99"
	}
	if strings.Contains(s, "female") {
		return "0"
	}
	if strings.Contains(s, "male") {
		return "1"
	}
	return "99"
}

func encodeYesNoUnknown(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "not mentioned" {
		return "99"
	}
	if strings.Contains(s, "no") {
		return "0"
	}
	if strings.Contains(s, "yes") || strings.Contains(s, "history") {
		return "1"
	}
	return "99"
}

func encodeIntoxication(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "not mentioned" {
		return "99"
	}
	if strings.Contains(s, "not intox") {
		return "0"
	}
	if strings.Contains(s, "intox") || strings.Contains(s, "alcohol") || strings.Contains(s, "drug") {
		return "1"
	}
	return "99"
}

func encodeMedicationCompliance(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "not mentioned" {
		return "99"
	}
	if strings.Contains(s, "non") || strings.Contains(s, "poor") {
		return "0"
	}
	if strings.Contains(s, "good") || strings.Contains(s, "compliant") {
		return "1"
	}
	return "99"
}
