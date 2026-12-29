package app

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/config"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/handler"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/middleware"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/model"
)

func SetupRouter(cfg *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:        "LMS SMAN 2 Padalarang API v1.0.0",
		ServerHeader:   "Fiber",
		ReadBufferSize: 32768,
		BodyLimit:      100 * 1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
			}
			return c.Status(code).JSON(model.APIResponse{
				Success: false,
				Message: err.Error(),
			})
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())

	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			if cfg.AllowedOrigins == "*" || cfg.Environment == "development" {
				return true
			}
			for _, o := range strings.Split(cfg.AllowedOrigins, ",") {
				if strings.TrimSpace(o) == origin {
					return true
				}
			}
			return false
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, PATCH, OPTIONS",
		AllowCredentials: true,
		ExposeHeaders:    "Set-Cookie",
	}))

	masterHandler := handler.NewMasterHandler()
	jadwalHandler := handler.NewJadwalHandler()
	guruHandler := handler.NewGuruHandler(cfg)
	laporanHandler := handler.NewLaporanHandler()
	pengaturanHandler := handler.NewPengaturanHandler()
	absensiHandler := handler.NewAbsensiHandler()
	siswaHandler := handler.NewSiswaHandler(cfg)
	notifikasiHandler := handler.NewNotifikasiHandler(cfg)

	api := app.Group("/api/v1")

	app.Static("/uploads", "./uploads")

	api.Get("/health", handler.HealthCheckHandler)

	auth := api.Group("/auth")
	auth.Get("/altcha-challenge", handler.AltchaChallengeHandler(cfg))
	auth.Post("/login", handler.LoginHandler(cfg))
	auth.Post("/refresh", handler.RefreshTokenHandler(cfg))
	auth.Post("/logout", handler.LogoutHandler(cfg))
	auth.Get("/me", middleware.JWTProtected(cfg), handler.MeHandler())

	protected := api.Group("", middleware.JWTProtected(cfg))
	protected.Get("/materi", middleware.RequireRole(model.RoleGuru, model.RoleWaliKelas, model.RoleKurikulum), guruHandler.GetMateriList)
	protected.Get("/materi/:id/download", guruHandler.DownloadMateri)
	protected.Get("/tugas/:id/komentar", guruHandler.GetKomentarTugas)
	protected.Post("/tugas/:id/komentar", guruHandler.CreateKomentarTugas)
	protected.Delete("/tugas/:id/komentar/:komentarId", guruHandler.DeleteKomentarTugas)

	guru := protected.Group("/guru", middleware.RequireRole(model.RoleGuru, model.RoleWaliKelas, model.RoleKurikulum))
	guru.Get("/kelas", guruHandler.GetKelasAjar)
	guru.Get("/kelas/:id/anggota", guruHandler.GetAnggotaKelas)
	guru.Get("/anggota-kelas", guruHandler.GetAnggotaKelas)
	guru.Get("/materi", guruHandler.GetMateriList)
	guru.Post("/materi", guruHandler.CreateMateri)
	guru.Put("/materi/:id", guruHandler.UpdateMateri)
	guru.Delete("/materi/:id", guruHandler.DeleteMateri)
	guru.Get("/materi/:id/download", guruHandler.DownloadMateri)
	guru.Get("/tugas", guruHandler.GetTugasList)
	guru.Post("/tugas", guruHandler.CreateTugas)
	guru.Post("/tugas/upload", guruHandler.UploadLampiranTugas)
	guru.Get("/tugas/:id", guruHandler.GetTugasDetail)
	guru.Put("/tugas/:id", guruHandler.UpdateTugas)
	guru.Delete("/tugas/:id", guruHandler.DeleteTugas)
	guru.Get("/topik", guruHandler.GetTopikList)
	guru.Post("/topik", guruHandler.CreateTopik)
	guru.Get("/tugas/:id/komentar", guruHandler.GetKomentarTugas)
	guru.Post("/tugas/:id/komentar", guruHandler.CreateKomentarTugas)
	guru.Delete("/tugas/:id/komentar/:komentarId", guruHandler.DeleteKomentarTugas)
	guru.Get("/tugas/:id/submissions", guruHandler.GetTugasSubmissions)
	guru.Put("/submissions/:id/grade", guruHandler.GradeSubmission)
	guru.Post("/submissions/:id/grade", guruHandler.GradeSubmission)

	guru.Get("/absensi", middleware.RequireWaliKelasOrKurikulum(), guruHandler.GetAbsensiKelas)
	guru.Post("/absensi", middleware.RequireWaliKelasOrKurikulum(), guruHandler.SaveOrUpdateAbsensi)
	guru.Put("/absensi/:id", middleware.RequireWaliKelasOrKurikulum(), guruHandler.SaveOrUpdateAbsensi)
	guru.Post("/absensi/verify", middleware.RequireWaliKelasOrKurikulum(), guruHandler.VerifyAbsensiKelas)

	guru.Get("/nilai", guruHandler.GetNilaiList)
	guru.Put("/nilai", guruHandler.UpdateNilai)
	guru.Post("/nilai", guruHandler.UpdateNilai)

	notif := protected.Group("/notifikasi")
	notif.Get("/", notifikasiHandler.GetNotifikasi)
	notif.Put("/read-all", notifikasiHandler.MarkAllAsRead)
	notif.Put("/:id/read", notifikasiHandler.MarkAsRead)

	master := protected.Group("/master")
	master.Get("/kelas", masterHandler.GetKelasList)
	master.Post("/kelas", middleware.RequireRole(model.RoleKurikulum), masterHandler.CreateKelas)
	master.Put("/kelas/:id", middleware.RequireRole(model.RoleKurikulum), masterHandler.UpdateKelas)
	master.Delete("/kelas/:id", middleware.RequireRole(model.RoleKurikulum), masterHandler.DeleteKelas)
	master.Get("/mapel", masterHandler.GetMapelList)
	master.Post("/mapel", middleware.RequireRole(model.RoleKurikulum), masterHandler.CreateMapel)
	master.Put("/mapel/:id", middleware.RequireRole(model.RoleKurikulum), masterHandler.UpdateMapel)
	master.Delete("/mapel/:id", middleware.RequireRole(model.RoleKurikulum), masterHandler.DeleteMapel)
	master.Get("/guru", masterHandler.GetGuruList)
	master.Get("/siswa", masterHandler.GetSiswaList)

	users := protected.Group("/users", middleware.RequireRole(model.RoleKurikulum))
	users.Get("/generate-credentials", masterHandler.GenerateCredentials)
	users.Get("/check-availability", masterHandler.CheckAvailability)
	users.Get("/", masterHandler.GetUsersList)
	users.Post("/", masterHandler.CreateUser)
	users.Put("/:id", masterHandler.UpdateUser)
	users.Delete("/:id", masterHandler.DeleteUser)

	jadwal := protected.Group("/jadwal")
	jadwal.Get("/", jadwalHandler.GetJadwalList)
	jadwal.Post("/", middleware.RequireRole(model.RoleKurikulum), jadwalHandler.CreateJadwal)
	jadwal.Put("/:id", middleware.RequireRole(model.RoleKurikulum), jadwalHandler.UpdateJadwal)
	jadwal.Delete("/:id", middleware.RequireRole(model.RoleKurikulum), jadwalHandler.DeleteJadwal)

	laporan := protected.Group("/laporan")
	laporan.Get("/summary", middleware.RequireRole(model.RoleKurikulum), laporanHandler.GetLaporanSummary)
	laporan.Get("/kelas/:id_kelas", middleware.RequireWaliKelasOrKurikulum(), laporanHandler.GetLaporanByKelas)
	laporan.Get("/progres-nilai/:id_kelas", middleware.RequireWaliKelasOrKurikulum(), laporanHandler.GetProgresNilaiKelas)
	laporan.Get("/export-csv", middleware.RequireRole(model.RoleKurikulum), laporanHandler.ExportLegerCSV)
	laporan.Post("/generate", middleware.RequireRole(model.RoleKurikulum), laporanHandler.GenerateLaporan)
	laporan.Put("/finalize-batch", middleware.RequireRole(model.RoleKurikulum), laporanHandler.FinalizeBatch)
	laporan.Put("/:id/finalize", middleware.RequireRole(model.RoleKurikulum), laporanHandler.FinalizeLaporan)
	laporan.Post("/revisi", middleware.RequireRole(model.RoleKurikulum), laporanHandler.RevisiLaporan)
	laporan.Put("/:id/catatan-wali", middleware.RequireWaliKelasOrKurikulum(), laporanHandler.UpdateCatatanWali)

	pengaturan := protected.Group("/pengaturan")
	pengaturan.Get("/", pengaturanHandler.GetPengaturan)
	pengaturan.Put("/", middleware.RequireRole(model.RoleKurikulum), pengaturanHandler.UpdatePengaturan)
	pengaturan.Post("/sinkron-dapodik", middleware.RequireRole(model.RoleKurikulum), pengaturanHandler.TriggerSinkronDapodik)

	absensi := protected.Group("/absensi")
	absensi.Get("/rekap", middleware.RequireRole(model.RoleKurikulum), absensiHandler.GetRekapSekolah)
	absensi.Get("/peringatan", middleware.RequireRole(model.RoleKurikulum), absensiHandler.GetPeringatanAbsensi)
	absensi.Get("/kelas/:id_kelas", middleware.RequireWaliKelasOrKurikulum(), absensiHandler.GetRekapRombelDetail)
	absensi.Get("/export-csv", middleware.RequireWaliKelasOrKurikulum(), absensiHandler.ExportAbsensiCSV)

	kurikulum := protected.Group("/kurikulum", middleware.RequireRole(model.RoleKurikulum))
	kurikulum.Get("/jadwal", func(c *fiber.Ctx) error {
		return c.JSON(model.APIResponse{Success: true, Message: "Data jadwal kurikulum"})
	})

	wali := protected.Group("/wali-kelas", middleware.RequireWaliKelas())
	wali.Get("/summary", func(c *fiber.Ctx) error {
		return c.JSON(model.APIResponse{Success: true, Message: "Data pembinaan wali kelas"})
	})

	siswa := protected.Group("/siswa", middleware.RequireRole(model.RoleSiswa))
	siswa.Get("/me", siswaHandler.GetMe)
	siswa.Get("/dashboard", siswaHandler.GetDashboard)
	siswa.Get("/jadwal", siswaHandler.GetJadwal)
	siswa.Get("/materi", siswaHandler.GetMateriList)
	siswa.Get("/materi/:id/download", siswaHandler.DownloadMateri)
	siswa.Get("/notifikasi", notifikasiHandler.GetNotifikasi)
	siswa.Put("/notifikasi/read-all", notifikasiHandler.MarkAllAsRead)
	siswa.Put("/notifikasi/:id/read", notifikasiHandler.MarkAsRead)
	siswa.Get("/tugas", siswaHandler.GetTugasList)
	siswa.Get("/tugas/:id", siswaHandler.GetTugasDetail)
	siswa.Get("/anggota-kelas", guruHandler.GetAnggotaKelas)
	siswa.Post("/tugas/:id/submit", siswaHandler.SubmitTugas)
	siswa.Put("/submissions/:id", siswaHandler.UpdatePengumpulan)
	siswa.Get("/absensi", siswaHandler.GetAbsensi)
	siswa.Post("/absensi/self", siswaHandler.AbsenMandiri)
	siswa.Get("/nilai", siswaHandler.GetNilai)
	siswa.Get("/rapor", siswaHandler.GetRaporList)
	siswa.Get("/rapor/:id", siswaHandler.GetRaporDetail)
	siswa.Put("/password", siswaHandler.UbahPassword)

	return app
}
