package queues

import "github.com/safrizalaji16/antrein/backend/internal/platform/fault"

// Safe, stable errors. Each message says what happened and what to do next.
var (
	ErrInvalidTransition = fault.Conflict("INVALID_QUEUE_TRANSITION", "Status tiket sudah berubah. Muat ulang untuk melihat status terbaru.")
	ErrStale             = fault.Conflict("QUEUE_STATE_CHANGED", "Tiket baru saja diperbarui oleh proses lain. Muat ulang lalu coba lagi.")
	ErrTicketFinished    = fault.Conflict("TICKET_ALREADY_FINISHED", "Tiket ini sudah selesai atau tidak berlaku lagi.")

	ErrTicketNotFound = fault.New(fault.KindNotFound, "TICKET_NOT_FOUND", "Tiket tidak ditemukan atau tautannya sudah tidak berlaku.")

	ErrAlreadyCheckedIn = fault.Conflict("ALREADY_CHECKED_IN", "Tiket ini sudah check-in.")
	ErrCheckInNotOpen   = fault.Conflict("CHECK_IN_WINDOW_NOT_OPEN", "Check-in belum dibuka untuk tiket ini.")
	ErrCheckInExpired   = fault.Conflict("CHECK_IN_WINDOW_EXPIRED", "Batas check-in sudah lewat. Hubungi petugas untuk mendaftar ulang.")
	ErrProofInvalid     = fault.New(fault.KindInvalid, "CHECK_IN_QR_INVALID", "Kode QR tidak dikenali. Pindai QR yang tampil di lokasi.")
	ErrProofExpired     = fault.Conflict("CHECK_IN_QR_EXPIRED", "Kode QR sudah berganti. Pindai QR terbaru yang tampil di lokasi.")
	ErrProofLocation    = fault.Conflict("CHECK_IN_QR_WRONG_LOCATION", "Kode QR ini milik lokasi lain. Pastikan Anda berada di lokasi yang tertera di tiket.")

	ErrCannotCancel = fault.Conflict("CANCELLATION_NOT_ALLOWED", "Tiket yang sudah dipanggil tidak dapat dibatalkan.")

	ErrCounterIncompatible = fault.Conflict("COUNTER_SERVICE_MISMATCH", "Loket ini tidak melayani layanan pada tiket tersebut.")
	ErrCounterBusy         = fault.Conflict("COUNTER_NOT_AVAILABLE", "Selesaikan tiket yang sedang ditangani sebelum memanggil berikutnya.")
	ErrTargetUnavailable   = fault.Conflict("COUNTER_NOT_AVAILABLE", "Loket tujuan tidak aktif atau sedang menangani tiket lain.")
	ErrNotOwned            = fault.Conflict("TICKET_NOT_AT_THIS_COUNTER", "Tiket ini ditangani di loket lain.")
	ErrSameCounter         = fault.Conflict("TICKET_ALREADY_AT_COUNTER", "Tiket ini sudah berada di loket tersebut.")
	ErrReassignState       = fault.Conflict("REASSIGN_NOT_ALLOWED", "Hanya tiket yang sedang dipanggil yang dapat dipindahkan.")

	ErrRecallTooSoon      = fault.Conflict("RECALL_TOO_SOON", "Tunggu 60 detik sebelum memanggil ulang.")
	ErrRecallLimit        = fault.Conflict("RECALL_LIMIT_REACHED", "Jumlah panggilan sudah mencapai batas.")
	ErrRecallWindowClosed = fault.Conflict("RECALL_WINDOW_CLOSED", "Waktu panggil ulang sudah lewat. Minta Supervisor melewati tiket ini.")
	ErrSkipTooEarly       = fault.Conflict("SKIP_TOO_EARLY", "Tiket baru dapat dilewati setelah tiga kali panggilan.")
	ErrSkipAfterRestore   = fault.Conflict("SKIP_AFTER_RESTORE", "Tiket yang sudah dipulihkan tidak dapat dilewati lagi. Mulai layanan atau tandai tidak hadir.")
	ErrRestoreExpired     = fault.Conflict("RESTORE_WINDOW_EXPIRED", "Batas 15 menit untuk memulihkan tiket sudah lewat.")

	ErrNoShowBeforeRestore = fault.Conflict("NO_SHOW_NOT_ALLOWED", "Lewati tiket ini terlebih dahulu. Tidak hadir hanya berlaku setelah tiket dipulihkan dan tetap tidak menjawab.")
	ErrNoShowTooEarly      = fault.Conflict("NO_SHOW_TOO_EARLY", "Panggil tiket dua kali setelah dipulihkan sebelum menandai tidak hadir.")

	ErrExtensionBounds    = fault.InvalidField("minutes", "Perpanjangan harus 1 sampai 30 menit.")
	ErrAlreadyExtended    = fault.Conflict("DEADLINE_ALREADY_EXTENDED", "Batas check-in hanya dapat diperpanjang satu kali.")
	ErrExtensionAtClosing = fault.Conflict("DEADLINE_AT_CLOSING", "Batas check-in sudah sama dengan jam tutup layanan.")

	ErrRegistrationClosed = fault.Conflict("REGISTRATION_CLOSED", "Pendaftaran untuk tanggal ini sudah ditutup. Pilih tanggal lain.")
	ErrServiceClosed      = fault.Conflict("SERVICE_CLOSED", "Layanan tutup pada tanggal ini. Pilih tanggal lain.")
	ErrOutsideHorizon     = fault.Conflict("OUTSIDE_BOOKING_WINDOW", "Tanggal ini belum dapat dipilih. Pilih tanggal yang tersedia.")
	ErrCapacityFull       = fault.Conflict("QUEUE_CAPACITY_FULL", "Kuota untuk tanggal ini sudah habis. Pilih tanggal lain.")
	ErrDuplicateTicket    = fault.Conflict("DUPLICATE_ACTIVE_TICKET", "Nomor telepon ini sudah memiliki tiket aktif untuk layanan dan tanggal yang sama.")
	ErrOtherService       = fault.Conflict("ACTIVE_TICKET_OTHER_SERVICE", "Nomor telepon ini sudah memiliki tiket aktif untuk layanan lain pada tanggal yang sama.")
	ErrConsent            = fault.InvalidField("consent", "Setujui ketentuan layanan dan kebijakan privasi terbaru untuk melanjutkan.")
	ErrWalkInDate         = fault.InvalidField("visitDate", "Pendaftaran di tempat hanya untuk hari ini.")
)
