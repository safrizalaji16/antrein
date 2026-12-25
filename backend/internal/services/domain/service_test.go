package services

import (
	"testing"
)

func number(value int) *int { return &value }

func sample() Service {
	return Service{Code: "CS", Prefix: "CS", Name: "Layanan Pelanggan", DurationMinutes: 10, Capacity: 100, HorizonDays: 7, CutoffMinutes: 30, OpensBeforeMinutes: 60, ToleranceMinutes: 15, Status: Active,
		Fields: []Field{
			{Key: "keperluan", Label: "Keperluan", Type: Select, Required: true, Options: []string{"Baru", "Perpanjangan"}, Purpose: "Menentukan loket yang sesuai"},
			{Key: "jumlahBerkas", Label: "Jumlah berkas", Type: Number, Min: number(1), Max: number(10), Purpose: "Memperkirakan durasi layanan"},
			{Key: "butuhBantuan", Label: "Butuh bantuan mobilitas", Type: Boolean, Purpose: "Menyiapkan akses di lokasi"},
		}}
}

func TestPolicyBounds(t *testing.T) {
	if err := sample().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Service){
		"horizon above 30": func(s *Service) { s.HorizonDays = 31 },
		"cutoff above 240": func(s *Service) { s.CutoffMinutes = 241 },
		"zero capacity":    func(s *Service) { s.Capacity = 0 },
		"lowercase prefix": func(s *Service) { s.Prefix = "cs" },
		"free text field":  func(s *Service) { s.Fields[0].Type = "TEXT" },
		"missing purpose":  func(s *Service) { s.Fields[0].Purpose = "" },
		"duplicate key":    func(s *Service) { s.Fields[1].Key = "keperluan" },
	} {
		service := sample()
		change(&service)
		if service.Validate() == nil {
			t.Errorf("%s must be rejected", name)
		}
	}
}

func TestAnswersAcceptDeclaredFieldsOnly(t *testing.T) {
	service := sample()
	answers, err := service.Answers(map[string]any{"keperluan": "Baru", "jumlahBerkas": float64(3), "butuhBantuan": true})
	if err != nil || len(answers) != 3 {
		t.Fatalf("answers = %v, err = %v", answers, err)
	}
	for name, input := range map[string]map[string]any{
		"missing required": {},
		"unknown option":   {"keperluan": "Lain"},
		"out of range":     {"keperluan": "Baru", "jumlahBerkas": float64(11)},
		"fraction":         {"keperluan": "Baru", "jumlahBerkas": 1.5},
		"wrong type":       {"keperluan": "Baru", "butuhBantuan": "ya"},
		"undeclared":       {"keperluan": "Baru", "nik": "3171"},
	} {
		if _, err := service.Answers(input); err == nil {
			t.Errorf("%s must be rejected", name)
		}
	}
}
