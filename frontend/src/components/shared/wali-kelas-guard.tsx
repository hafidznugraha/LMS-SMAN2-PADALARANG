"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Loader2, ShieldAlert } from "lucide-react";
import { DashboardShell } from "@/components/shared/dashboard-shell";
import { Button } from "@/components/ui/button";
import { fetchAPI } from "@/lib/api";
import {
  AuthUser,
  getRedirectPathByRole,
  isUserWaliKelas,
  syncStoredUser,
} from "@/lib/auth";

interface WaliKelasGuardProps {
  initialUser?: AuthUser | null;
  children: React.ReactNode;
}

export function WaliKelasGuard({ initialUser = null, children }: WaliKelasGuardProps) {
  const router = useRouter();
  const [verifiedUser, setVerifiedUser] = useState<AuthUser | null>(() =>
    initialUser && isUserWaliKelas(initialUser) ? initialUser : null
  );
  const [status, setStatus] = useState<"checking" | "authorized" | "denied">(() =>
    initialUser && isUserWaliKelas(initialUser) ? "authorized" : "checking"
  );

  useEffect(() => {
    let cancelled = false;

    if (initialUser && isUserWaliKelas(initialUser)) {
      syncStoredUser(initialUser);
      setVerifiedUser(initialUser);
      setStatus("authorized");
      return;
    }

    fetchAPI<{ success: boolean; data?: AuthUser }>("/auth/me")
      .then((res) => {
        if (cancelled) return;
        const profile = res?.data;
        if (res?.success && profile) {
          syncStoredUser(profile);
          if (isUserWaliKelas(profile)) {
            setVerifiedUser(profile);
            setStatus("authorized");
            return;
          }
          setStatus("denied");
          router.replace(getRedirectPathByRole(profile.role));
          return;
        }
        setStatus("denied");
        router.replace("/guru");
      })
      .catch(() => {
        if (cancelled) return;
        setStatus("denied");
        router.replace("/guru");
      });

    return () => {
      cancelled = true;
    };
  }, [initialUser, router]);

  if (status === "checking") {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-50 text-slate-500 gap-2.5 text-sm">
        <Loader2 className="w-5 h-5 animate-spin text-[#1E3A8A]" />
        <span>Memverifikasi hak akses Wali Kelas...</span>
      </div>
    );
  }

  if (status === "denied" || !verifiedUser) {
    return (
      <DashboardShell role="guru">
        <div className="bg-white rounded-3xl border border-slate-200/80 p-8 text-center space-y-4 max-w-lg mx-auto mt-12 shadow-sm">
          <div className="w-12 h-12 bg-amber-100 text-amber-600 rounded-full flex items-center justify-center mx-auto">
            <ShieldAlert className="w-6 h-6" />
          </div>
          <h2 className="text-lg font-bold text-slate-900">Akses Khusus Wali Kelas</h2>
          <p className="text-xs text-slate-600 leading-relaxed">
            Halaman ini hanya dapat diakses oleh Pendidik yang ditugaskan secara aktif sebagai Wali Kelas pada rombongan belajar tertentu.
          </p>
          <Link href="/guru">
            <Button variant="primary" size="sm" className="bg-[#142d72] text-white">
              Kembali ke Dashboard Guru
            </Button>
          </Link>
        </div>
      </DashboardShell>
    );
  }

  return (
    <DashboardShell role="wali_kelas" initialUser={verifiedUser}>
      {children}
    </DashboardShell>
  );
}
