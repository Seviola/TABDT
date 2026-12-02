import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ChevronDown } from "lucide-react";
import api from "@/lib/axios";
import { toast } from "sonner";
import { BlokiMascot } from "@/pages/Home";
import "../styles/pages/register.css";

export function RegisterParticipant() {
  const navigate = useNavigate();

  const [formData, setFormData] = useState({
    name: "",
    username: "",
    password: "",
    school_id: "",
    role: "",
  });

  const handleChange = (e) => {
    const { name, value } = e.target;

    setFormData({
      ...formData,
      [name]: value,
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (!formData.role) {
      alert("Silakan pilih role terlebih dahulu.");
      return;
    }

    try {
      const response = await api.post(
        "/auth/registerParticipant",
        {
          name: formData.name,
          username: formData.username,
          password: formData.password,
          role: formData.role,
          school_id: Number(formData.school_id),
        }
      );

      console.log("Akun berhasil dibuat:", response.data);
      toast.success("Akun berhasil dibuat. Silakan login.");

      navigate("/login");
    } catch (error) {
      console.error("Register error:", error);

      const message =
        error.response?.data?.error ||
        "Gagal membuat akun. Silakan coba lagi.";

      toast.error(message);
    }
  };

  return (
    <main className="register-page">
      <span className="register-page__shape register-page__shape--pink" aria-hidden="true" />
      <span className="register-page__shape register-page__shape--yellow" aria-hidden="true" />
      <div className="register-page__layout">
        <section className="register-page__intro" aria-labelledby="register-page-title">
          <span className="register-page__badge">Otak Atik Merah Putih</span>
          <h1 id="register-page-title">Gabung dan asah logika bersama <span>Bloki!</span></h1>
          <p className="register-page__description">Daftarkan akun guru atau orang tua untuk mendampingi anak belajar sambil bermain.</p>
          <div className="register-page__mascot-row">
            <BlokiMascot pose="rayakan" size={260} />
            <span className="register-page__speech">Halo, ayo bermain dan belajar!</span>
          </div>
        </section>

        <section className="register-page__panel" aria-labelledby="register-page-form-title">
          <div className="register-page__panel-inner">

        {/* Card */}
        <div className="register-page__card bg-card border border-border rounded-2xl shadow-lg p-6 sm:p-8">

          {/* Judul */}
          <h2 id="register-page-form-title" className="register-page__card-title text-[30px] font-bold text-red-600 mb-2">
            Register
          </h2>
          <p className="register-page__welcome-copy">Daftarkan akun dan mulai menemani proses belajar anak.</p>

          <form onSubmit={handleSubmit} className="register-page__form">

            {/* Nama */}
            <div className="register-page__field">
              <label
                htmlFor="name"
                className="block text-sm font-medium text-foreground mb-2" >
                Nama
              </label>

              <input
                id="name"
                name="name"
                type="text"
                value={formData.name}
                onChange={handleChange}
                placeholder="Masukkan nama lengkap"
                required
                className="w-full px-4 py-3 bg-background text-foreground placeholder:text-muted-foreground border border-border rounded-lg outline-none focus:border-red-600 focus:ring-1 focus:ring-red-600 transition">
              </input>
            </div>

            {/* Username */}
            <div className="register-page__field">
              <label
                htmlFor="username"
                className="block text-sm font-medium text-foreground mb-2">
                Username
              </label>

              <input
                id="username"
                name="username"
                type="text"
                value={formData.username}
                onChange={handleChange}
                placeholder="Masukkan username"
                required
                className="w-full px-4 py-3 bg-background text-foreground placeholder:text-muted-foreground border border-border rounded-lg outline-none focus:border-red-600 focus:ring-1 focus:ring-red-600 transition"/>

              <p className="text-xs text-muted-foreground mt-1">
                username digunakan untuk login*
              </p>
            </div>

            {/* Password */}
            <div className="register-page__field">
              <label
                htmlFor="password"
                className="block text-sm font-medium text-foreground mb-2">
                Password
              </label>

              <input
                id="password"
                name="password"
                type="password"
                value={formData.password}
                onChange={handleChange}
                placeholder="Masukkan password"
                required
                className="w-full px-4 py-3 bg-background text-foreground placeholder:text-muted-foreground border border-border rounded-lg outline-none focus:border-red-600 focus:ring-1 focus:ring-red-600 transition"/>
            </div>

            {/* Asal Sekolah */}
            <div className="register-page__field">
            <label
                htmlFor="school_id"
                className="block text-sm font-medium text-foreground mb-2">
                Asal Sekolah
            </label>

            <div className="register-page__select-wrap">
              <select
                id="school_id"
                name="school_id"
                value={formData.school_id}
                onChange={handleChange}
                required
                style={{ appearance: "none", WebkitAppearance: "none" }}
                className="w-full px-4 py-3 pr-12 bg-background text-foreground border border-border rounded-lg outline-none focus:border-red-600 focus:ring-1 focus:ring-red-600 transition"
              >
                <option value="">Pilih sekolah</option>
                <option value="1">SDIT Al Uswah Surabaya</option>
                <option value="2">SDN Menur Pumpungan IV</option>
              </select>

              <div className="register-page__select-icon">
                <ChevronDown
                  className="w-4 h-4 text-foreground"
                  strokeWidth={1.5}
                />
              </div>
            </div>
            </div>

            {/* Role */}
            <div className="register-page__role-field">
              <label className="block text-sm font-medium text-foreground mb-2">
                Role
              </label>

            <div className="register-page__role-options grid grid-cols-2 gap-3">
              <button
                type="button"
                onClick={() =>
                  setFormData({ ...formData, role: "guru" })
                }
                aria-pressed={formData.role === "guru"}
                className={`register-page__role-option ${formData.role === "guru" ? "is-active" : ""}`}
              >
                Guru
              </button>

              <button
                type="button"
                onClick={() =>
                  setFormData({ ...formData, role: "orang_tua" })
                }
                aria-pressed={formData.role === "orang_tua"}
                className={`register-page__role-option ${formData.role === "orang_tua" ? "is-active" : ""}`}>
                Orang Tua
              </button>

              {/* <button
                type="button"
                onClick={() =>
                  setFormData({ ...formData, role: "admin" })
                }
                className={`px-4 py-3 rounded-lg border transition ${
                  formData.role === "admin"
                    ? "border-red-600 bg-red-50 text-red-600"
                    : "border-gray-300 bg-card border border-border text-foreground hover:border-red-400"
                }`}>
                Admin
              </button> */}
            </div>
          </div>

            {/* Tombol Daftar */}
            <button
              type="submit"
              className="register-page__submit">
              Daftar
            </button>

          </form>

          {/* Link Login */}
          <p className="register-page__login-link">
            <span>
              Sudah punya akun?{" "}
            </span>

            <Link
              to="/login"
              >
              Login
            </Link>
          </p>

        </div>
          </div>
        </section>
      </div>
    </main>
  );
}
