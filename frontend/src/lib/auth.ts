import { UserRole } from "@/types";
import { getApiBaseUrl } from "./api";

export interface KelasBinaanInfo {
  id: string;
  nama_kelas: string;
  tingkat: number;
  jurusan: string;
}

export interface AuthUserExtra {
  guru_id?: string;
  nip?: string;
  gelar?: string;
  no_telepon?: string;
  mapel_id?: string;
  mapel?: {
    id: string;
    kode_mapel: string;
    nama_mapel: string;
    kategori?: string;
  };
  is_wali_kelas?: boolean;
  kelas_binaan?: KelasBinaanInfo[];
  siswa_id?: string;
  nis?: string;
  nisn?: string;
  kelas?: unknown;
  [key: string]: unknown;
}

export interface AuthUser {
  id: string;
  username: string;
  nama_lengkap: string;
  email: string;
  role: UserRole;
  extra?: AuthUserExtra;
}

export interface LoginResult {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: AuthUser;
}

function getSecureCookieFlag(): string {
  if (typeof window !== "undefined" && window.location.protocol === "https:") {
    return "; Secure";
  }
  return "";
}

function setCookie(name: string, value: string, days: number = 7) {
  if (typeof document === "undefined") return;
  const expires = new Date(Date.now() + days * 864e5).toUTCString();
  document.cookie = `${name}=${encodeURIComponent(value)}; expires=${expires}; path=/; SameSite=Lax${getSecureCookieFlag()}`;
}

function deleteCookie(name: string) {
  if (typeof document === "undefined") return;
  document.cookie = `${name}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/; SameSite=Lax${getSecureCookieFlag()}`;
}

export function getCookie(name: string): string | null {
  if (typeof document === "undefined") return null;
  const matches = document.cookie.match(
    new RegExp("(?:^|; )" + name.replace(/([\.$?*|{}\(\)\[\]\\\/\+^])/g, "\\$1") + "=([^;]*)")
  );
  return matches ? decodeURIComponent(matches[1]) : null;
}

export function isUserWaliKelas(user: AuthUser | null | undefined): boolean {
  if (!user) return false;
  if (user.role !== "guru" && user.role !== "wali_kelas") return false;
  return Boolean(
    user.extra?.is_wali_kelas ||
      (Array.isArray(user.extra?.kelas_binaan) && user.extra.kelas_binaan.length > 0)
  );
}

export function syncStoredUser(user: AuthUser, days: number = 1) {
  setCookie("lms_role", user.role, days);
  setCookie("lms_username", user.username, days);
  setCookie("lms_nama", user.nama_lengkap, days);
  setCookie("lms_is_wali_kelas", isUserWaliKelas(user) ? "true" : "false", days);

  if (typeof window !== "undefined") {
    localStorage.setItem("lms_user", JSON.stringify(user));
    window.dispatchEvent(new Event("lms-auth-updated"));
  }
}

export function setAuthSession(data: LoginResult, rememberMe: boolean = false) {
  const days = rememberMe ? 30 : 1;
  setCookie("lms_access_token", data.access_token, days);
  syncStoredUser(data.user, days);

  if (typeof window !== "undefined") {
    localStorage.setItem("lms_access_token", data.access_token);
  }
}

export function updateStoredAccessToken(newToken: string) {
  setCookie("lms_access_token", newToken, 1);
  if (typeof window !== "undefined") {
    localStorage.setItem("lms_access_token", newToken);
  }
}

export function clearAuthSession() {
  deleteCookie("lms_access_token");
  deleteCookie("lms_role");
  deleteCookie("lms_username");
  deleteCookie("lms_nama");
  deleteCookie("lms_is_wali_kelas");

  if (typeof window !== "undefined") {
    localStorage.removeItem("lms_user");
    localStorage.removeItem("lms_access_token");
    window.dispatchEvent(new Event("lms-auth-updated"));
  }
}

export function getStoredUser(): AuthUser | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = localStorage.getItem("lms_user");
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function getStoredToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("lms_access_token") || getCookie("lms_access_token");
}

export async function loginUser(
  identifier: string,
  password: string,
  rememberMe: boolean = false,
  altchaPayload: string = ""
): Promise<LoginResult> {
  const response = await fetch(`${getApiBaseUrl()}/auth/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include",
    body: JSON.stringify({
      identifier: identifier.trim(),
      password: password.trim(),
      remember_me: rememberMe,
      altcha: altchaPayload,
    }),
  });

  let data: any = null;
  try {
    data = await response.json();
  } catch {
  }

  if (!response.ok) {
    if (data?.message) {
      throw new Error(data.message);
    }
    if (response.status >= 500) {
      throw new Error(
        "Gagal terhubung ke server backend (Internal Server Error). Pastikan server backend Go sudah berjalan di port 8080."
      );
    }
    throw new Error("Username atau password salah");
  }

  if (!data?.data) {
    throw new Error("Format respons server tidak sesuai");
  }

  const result: LoginResult = data.data;
  setAuthSession(result, rememberMe);
  return result;
}

export async function logoutUser(): Promise<void> {
  try {
    await fetch(`${getApiBaseUrl()}/auth/logout`, {
      method: "POST",
      credentials: "include",
    });
  } catch (err) {
    console.error("Gagal logout dari server:", err);
  } finally {
    clearAuthSession();
  }
}

export function getRedirectPathByRole(role: UserRole): string {
  switch (role) {
    case "kurikulum":
      return "/admin/jadwal";
    case "guru":
    case "wali_kelas":
      return "/guru";
    case "siswa":
      return "/siswa";
    default:
      return "/login";
  }
}
