import React from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { WaliKelasGuard } from "@/components/shared/wali-kelas-guard";
import { AuthUser, getRedirectPathByRole, isUserWaliKelas } from "@/lib/auth";

export default async function WaliKelasLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const cookieStore = await cookies();
  const token = cookieStore.get("lms_access_token")?.value;

  if (!token) {
    redirect("/login?from=/wali-kelas");
  }

  const backendUrl =
    process.env.INTERNAL_API_URL ||
    process.env.BACKEND_URL ||
    "http://127.0.0.1:8080";

  let fetchedUser: AuthUser | null = null;

  try {
    const res = await fetch(`${backendUrl}/api/v1/auth/me`, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
      },
      cache: "no-store",
    });

    if (res.ok) {
      const json = (await res.json().catch(() => null)) as {
        success?: boolean;
        data?: AuthUser;
      } | null;

      if (json?.success && json.data) {
        fetchedUser = json.data;
      }
    }
  } catch {
  }

  if (fetchedUser && !isUserWaliKelas(fetchedUser)) {
    redirect(getRedirectPathByRole(fetchedUser.role));
  }

  return <WaliKelasGuard initialUser={fetchedUser}>{children}</WaliKelasGuard>;
}
