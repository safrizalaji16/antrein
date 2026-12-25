package bootstrap

import (
	"context"
	"errors"
	"fmt"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	counters "github.com/safrizalaji16/antrein/backend/internal/counters/domain"
	locations "github.com/safrizalaji16/antrein/backend/internal/locations/domain"
	schedules "github.com/safrizalaji16/antrein/backend/internal/schedules/domain"
	services "github.com/safrizalaji16/antrein/backend/internal/services/domain"
	usersapp "github.com/safrizalaji16/antrein/backend/internal/users/app"
)

// ErrSeeded reports that the database already has an organization.
var ErrSeeded = errors.New("the database already contains an organization")

type seedService struct {
	code, prefix, name, description, requirements string
	minutes, capacity                             int
	fields                                        []services.Field
}

type seedLocation struct {
	location locations.Location
	services []seedService
	counters map[string][]int // counter name to service positions
	staff    []usersapp.Input
}

// seedPlan is synthetic. No entry describes a real place or person.
func seedPlan() []seedLocation {
	return []seedLocation{
		{
			location: locations.Location{Code: "JKT", Name: "Kantor Layanan Jakarta", Address: "Jl. Contoh No. 1, Jakarta Pusat", Timezone: "Asia/Jakarta", Contact: "Meja informasi lantai 1",
				ArrivalInstructions: "Masuk lewat pintu utama, lalu pindai kode QR di meja informasi.", AllowMultiService: true, DisplayRecentLimit: 6},
			services: []seedService{
				{code: "PELANGGAN", prefix: "CS", name: "Layanan Pelanggan", description: "Pertanyaan umum, keluhan, dan perubahan data.", requirements: "Bawa kartu identitas asli.", minutes: 8, capacity: 120},
				{code: "PEMBAYARAN", prefix: "KS", name: "Pembayaran", description: "Pembayaran tagihan di kasir.", requirements: "Bawa nomor tagihan.", minutes: 5, capacity: 90},
				{code: "KONSULTASI", prefix: "KO", name: "Konsultasi", description: "Konsultasi langsung dengan petugas ahli.", minutes: 20, capacity: 24,
					fields: []services.Field{{Key: "topik", Label: "Topik konsultasi", Type: services.Select, Required: true, Options: []string{"Produk baru", "Kendala layanan", "Lainnya"}, Purpose: "Menyiapkan petugas yang sesuai."}}},
			},
			counters: map[string][]int{"Loket Umum": {0, 1}, "Loket Pelanggan": {0}, "Ruang Konsultasi": {2}},
			staff: []usersapp.Input{
				{Name: "Admin Jakarta", Login: "admin.jkt", Role: auth.RoleLocationAdmin},
				{Name: "Supervisor Jakarta", Login: "supervisor.jkt", Role: auth.RoleSupervisor},
				{Name: "Petugas Satu", Login: "petugas1.jkt", Role: auth.RoleOfficer},
				{Name: "Petugas Dua", Login: "petugas2.jkt", Role: auth.RoleOfficer},
			},
		},
		{
			location: locations.Location{Code: "DPS", Name: "Kantor Layanan Denpasar", Address: "Jl. Contoh No. 2, Denpasar", Timezone: "Asia/Makassar", Contact: "Meja informasi",
				ArrivalInstructions: "Ambil tempat duduk setelah memindai kode QR di pintu masuk.", DisplayRecentLimit: 6},
			services: []seedService{
				{code: "PELANGGAN", prefix: "CS", name: "Layanan Pelanggan", description: "Pertanyaan umum, keluhan, dan perubahan data.", requirements: "Bawa kartu identitas asli.", minutes: 10, capacity: 60},
			},
			counters: map[string][]int{"Loket Umum": {0}},
			staff: []usersapp.Input{
				{Name: "Supervisor Denpasar", Login: "supervisor.dps", Role: auth.RoleSupervisor},
				{Name: "Petugas Denpasar", Login: "petugas1.dps", Role: auth.RoleOfficer},
			},
		},
	}
}

// Seed fills an empty development database through the ordinary use cases, so
// seeded data obeys the same rules and audit trail as real configuration.
func (m *Modules) Seed(ctx context.Context, password string, start, end schedules.Clock) error {
	if !m.Config.Development() {
		return errors.New("seeding is only allowed when APP_ENV is development or test")
	}
	var exists bool
	if err := m.DB.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT FROM organizations)`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrSeeded
	}
	adminID, err := CreateAdmin(ctx, m.DB, m.Now, "Organisasi Contoh", "Administrator", "admin", password)
	if err != nil {
		return fmt.Errorf("create administrator: %w", err)
	}
	actor := auth.Principal{UserID: adminID, Role: auth.RoleAdmin, Global: true}
	for _, permission := range []auth.Permission{auth.LocationsManage, auth.ServicesManage, auth.SchedulesManage, auth.CountersManage, auth.UsersManage} {
		actor.Permissions = append(actor.Permissions, string(permission))
	}
	for _, plan := range seedPlan() {
		if err := m.seedLocation(ctx, actor, plan, password, start, end); err != nil {
			return fmt.Errorf("seed %s: %w", plan.location.Code, err)
		}
	}
	return nil
}

func (m *Modules) seedLocation(ctx context.Context, actor auth.Principal, plan seedLocation, password string, start, end schedules.Clock) error {
	location, err := m.Locations.Create(ctx, actor, plan.location)
	if err != nil {
		return err
	}
	serviceIDs := make([]string, len(plan.services))
	for index, item := range plan.services {
		service, err := m.Services.Create(ctx, actor, services.Service{LocationID: location.ID, Code: item.code, Prefix: item.prefix, Name: item.name, Description: item.description,
			Requirements: item.requirements, DurationMinutes: item.minutes, Capacity: item.capacity, HorizonDays: 7, CutoffMinutes: 30, OpensBeforeMinutes: 60, ToleranceMinutes: 15, Fields: item.fields})
		if err != nil {
			return err
		}
		serviceIDs[index] = service.ID
		weekly := make([]schedules.Weekly, 0, 7)
		for weekday := 1; weekday <= 7; weekday++ {
			weekly = append(weekly, schedules.Weekly{Weekday: weekday, Start: start, End: end})
		}
		if err := m.Schedules.ReplaceWeekly(ctx, actor, service.ID, weekly); err != nil {
			return err
		}
	}
	number := 0
	for _, name := range []string{"Loket Umum", "Loket Pelanggan", "Ruang Konsultasi"} {
		positions, ok := plan.counters[name]
		if !ok {
			continue
		}
		number++
		counter := counters.Counter{LocationID: location.ID, Number: number, Name: name}
		for _, position := range positions {
			counter.ServiceIDs = append(counter.ServiceIDs, serviceIDs[position])
		}
		if _, err := m.Counters.Create(ctx, actor, counter); err != nil {
			return err
		}
	}
	for _, person := range plan.staff {
		person.Password, person.LocationIDs = password, []string{location.ID}
		if _, err := m.Users.Create(ctx, actor, person); err != nil {
			return err
		}
	}
	return nil
}
