"use client";

import React, { useState, useEffect } from "react";
import { Sidebar } from "@/components/shared/sidebar";
import { Topbar } from "@/components/shared/topbar";
import { getStoredUser, isUserWaliKelas, syncStoredUser, AuthUser } from "@/lib/auth";
import { fetchAPI } from "@/lib/api";
import { formatNamaWithGelar } from "@/lib/utils";
import { UserRole } from "@/types";

interface DashboardShellProps {
  role: UserRole;
  initialUser?: AuthUser | null;
  children: React.ReactNode;
}

const roleLabels: Record<UserRole, string> = {
  kurikulum: "Kurikulum (Admin)",
  guru: "Guru Pendidik",
  wali_kelas: "Wali Kelas",
  siswa: "Siswa",
};

function formatUserDisplayName(user: AuthUser | null, role: UserRole): string {
  if (!user?.nama_lengkap) return "Pengguna";
  const isGuruRole =
    role === "guru" || role === "wali_kelas" || user.role === "guru" || user.role === "wali_kelas";
  const gelar = (user.extra?.gelar as string) || "";
  return isGuruRole ? formatNamaWithGelar(user.nama_lengkap, gelar) : user.nama_lengkap;
}

export function DashboardShell({ role, initialUser = null, children }: DashboardShellProps) {
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [currentUser, setCurrentUser] = useState<AuthUser | null>(initialUser);
  const [userName, setUserName] = useState<string>(() => formatUserDisplayName(initialUser, role));

  useEffect(() => {
    if (initialUser) {
      syncStoredUser(initialUser);
      setCurrentUser(initialUser);
      setUserName(formatUserDisplayName(initialUser, role));
    }

    const user = initialUser || getStoredUser();
    if (user) {
      setCurrentUser(user);
      setUserName(formatUserDisplayName(user, role));
    }

    if (role === "guru" || role === "wali_kelas" || user?.role === "guru" || user?.role === "wali_kelas") {
      fetchAPI<{ success: boolean; data?: AuthUser }>("/auth/me")
        .then((res) => {
          if (res?.success && res.data) {
            const profile = res.data;
            setCurrentUser(profile);
            setUserName(formatUserDisplayName(profile, role));
            syncStoredUser(profile);
          }
        })
        .catch(() => {
        });
    }
  }, [role, initialUser]);

  const effectiveRoleLabel =
    role === "wali_kelas" && !isUserWaliKelas(currentUser)
      ? roleLabels.guru
      : roleLabels[role] || "Pengguna";

  return (
    <div className="flex h-screen overflow-hidden bg-slate-50">
      <div className="hidden lg:flex lg:w-64 lg:flex-col lg:shrink-0">
        <Sidebar role={role} initialUser={currentUser} />
      </div>

      {mobileNavOpen && (
        <div className="fixed inset-0 z-50 flex lg:hidden m-0">
          <div
            className="fixed inset-0 bg-black/50 backdrop-blur-xs transition-opacity m-0"
            onClick={() => setMobileNavOpen(false)}
          />
          <div className="relative flex w-4/5 max-w-xs flex-1 flex-col bg-[#1E3A8A]">
            <Sidebar role={role} initialUser={currentUser} onCloseMobile={() => setMobileNavOpen(false)} />
          </div>
        </div>
      )}

      <div className="flex flex-col flex-1 min-w-0 overflow-y-auto">
        <Topbar
          onToggleMobileNav={() => setMobileNavOpen(true)}
          userName={userName}
          userRole={effectiveRoleLabel}
        />

        <main className="flex-1 p-4 md:p-6 lg:p-8">{children}</main>
      </div>
    </div>
  );
}
