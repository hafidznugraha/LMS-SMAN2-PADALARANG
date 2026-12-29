-- 000018_tighten_storage_rls.up.sql
-- Memperketat policy RLS pada storage.objects agar operasi tulis (INSERT, UPDATE, DELETE)
-- hanya dapat dilakukan oleh backend melalui service_role (SUPABASE_SECRET_KEY)
-- dan tidak terbuka untuk klien publik (anon / authenticated).

DROP POLICY IF EXISTS "Public Insert for materi-pelajaran" ON storage.objects;
DROP POLICY IF EXISTS "Public Update for materi-pelajaran" ON storage.objects;
DROP POLICY IF EXISTS "Public Delete for materi-pelajaran" ON storage.objects;
DROP POLICY IF EXISTS "Public Insert for pengumpulan-tugas" ON storage.objects;
