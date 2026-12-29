package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/config"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/model"
	"github.com/hafidznugraha/lms-sman2-padalarang/backend/internal/repository"
)

func JWTProtected(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tokenString string
		authHeader := c.Get("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
					Success: false,
					Message: "Format token harus 'Bearer <token>'",
				})
			}
			tokenString = parts[1]
		} else if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
			// Browser navigation, <iframe src>, dan <video src> hanya mengirim cookie pada GET/HEAD
			tokenString = strings.TrimSpace(c.Cookies("lms_access_token"))
		}

		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
				Success: false,
				Message: "Token autentikasi tidak ditemukan",
			})
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
				Success: false,
				Message: "Token tidak valid atau telah kedaluwarsa",
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
				Success: false,
				Message: "Klaim token tidak valid",
			})
		}

		c.Locals("user_id", claims["user_id"])
		c.Locals("username", claims["username"])
		c.Locals("role", claims["role"])

		return c.Next()
	}
}

func RequireRole(allowedRoles ...model.UserRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoleStr, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
				Success: false,
				Message: "Peran pengguna tidak teridentifikasi",
			})
		}

		userRole := model.UserRole(userRoleStr)
		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
			Success: false,
			Message: "Akses ditolak: Anda tidak memiliki izin untuk tindakan ini",
		})
	}
}

func requireWaliKelasInternal(allowKurikulum bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoleStr, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
				Success: false,
				Message: "Peran pengguna tidak teridentifikasi",
			})
		}

		userRole := model.UserRole(userRoleStr)
		if allowKurikulum && userRole == model.RoleKurikulum {
			return c.Next()
		}

		if userRole != model.RoleGuru && userRole != model.RoleWaliKelas {
			return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
				Success: false,
				Message: "Akses ditolak: Anda tidak memiliki izin untuk tindakan ini",
			})
		}

		userIDStr, ok := c.Locals("user_id").(string)
		if !ok || strings.TrimSpace(userIDStr) == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
				Success: false,
				Message: "Identitas pengguna tidak ditemukan di sesi",
			})
		}

		userUUID, err := uuid.Parse(userIDStr)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(model.APIResponse{
				Success: false,
				Message: "Format identitas pengguna tidak valid",
			})
		}

		db := repository.GetDB()
		if db == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(model.APIResponse{
				Success: false,
				Message: "Layanan database tidak tersedia",
			})
		}

		var guru model.Guru
		if err := db.Where("user_id = ?", userUUID).First(&guru).Error; err != nil {
			return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
				Success: false,
				Message: "Akses ditolak: Profil pendidik tidak ditemukan",
			})
		}

		var kelasIDs []uuid.UUID
		if err := db.Model(&model.Kelas{}).
			Where("wali_guru_id = ?", guru.ID).
			Pluck("id", &kelasIDs).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(model.APIResponse{
				Success: false,
				Message: "Gagal memverifikasi status wali kelas",
			})
		}

		if len(kelasIDs) == 0 {
			return c.Status(fiber.StatusForbidden).JSON(model.APIResponse{
				Success: false,
				Message: "Akses ditolak: Hanya Wali Kelas aktif yang dapat mengakses fitur ini",
			})
		}

		c.Locals("guru_id", guru.ID)
		c.Locals("wali_kelas_ids", kelasIDs)
		return c.Next()
	}
}

func RequireWaliKelas() fiber.Handler {
	return requireWaliKelasInternal(false)
}

func RequireWaliKelasOrKurikulum() fiber.Handler {
	return requireWaliKelasInternal(true)
}

func IsKurikulum(c *fiber.Ctx) bool {
	userRoleStr, ok := c.Locals("role").(string)
	return ok && model.UserRole(userRoleStr) == model.RoleKurikulum
}

func HasWaliKelasAccess(c *fiber.Ctx, targetKelasID uuid.UUID) bool {
	if IsKurikulum(c) {
		return true
	}

	kelasIDs, ok := c.Locals("wali_kelas_ids").([]uuid.UUID)
	if !ok {
		return false
	}

	for _, id := range kelasIDs {
		if id == targetKelasID {
			return true
		}
	}
	return false
}
