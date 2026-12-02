import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import api from "@/lib/axios";
import { toast } from "sonner";
import { BlokiMascot } from "@/pages/Home";
import "../styles/pages/login.css";

export function Login() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const handleLogin = async (e) => {
    e.preventDefault();

    try {
      const response = await api.post("/auth/login", {
        username,
        password,
      });

      const { token, user } = response;
      console.log("LOGIN RESPONSE:", response.data);

      // Simpan token dan data user untuk sesi login
      localStorage.setItem("token", token);

      const userWithPassword = {
        ...user,
        password: password,
      };

      localStorage.setItem(
        "currentUser",
        JSON.stringify(userWithPassword)
      );

      localStorage.setItem("role", user.role);

      console.log("Login berhasil:", user);
      console.log("Role:", user.role);
      console.log("Token:", token);

      navigate("/dashboard-role");
    } catch (error) {
      console.error("Login error:", error);

      const message =
        error.response?.data?.error ||
        "Username atau password salah.";

      toast.error(message);
    }
  };

  return (
    <main className="bb-login">
      <span className="bb-login__shape bb-login__shape--pink" aria-hidden="true" />
      <span className="bb-login__shape bb-login__shape--yellow" aria-hidden="true" />

      <div className="bb-login__layout">
        <section className="bb-login__welcome" aria-labelledby="bb-login-title">
          <span className="bb-login__badge">Otak Atik Merah Putih</span>
          <h1 id="bb-login-title">Mari kembali bermain,<br /><span>BRAINBLOCK AI!</span></h1>
          <p className="bb-login__description">Masukan detail akunmu untuk melanjutkan petualangan menyusun balok merah putih bersama Bloki.</p>

          <div className="bb-login__mascot-row">
            <BlokiMascot pose="halo" size={260} />
            <span className="bb-login__speech">Halo, ayo bermain dan belajar!</span>
          </div>
        </section>

        <section className="bb-login__panel" aria-labelledby="bb-login-form-title">
          <div className="bb-login__card">
            <h2 id="bb-login-form-title">Login</h2>
            <p className="bb-login__welcome-copy">Selamat datang kembali! Yuk lanjut bermain.</p>

            <form onSubmit={handleLogin} className="bb-login__form">
              <div className="bb-login__field">
                <label htmlFor="username">Username</label>
                <input
                  id="username"
                  name="username"
                  type="text"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  placeholder="Masukkan username"
                  required
                />
              </div>

              <div className="bb-login__field">
                <label htmlFor="password">Password</label>
                <input
                  id="password"
                  name="password"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Masukkan password"
                  required
                />
              </div>

              <button type="submit" className="bb-login__submit">Login</button>
            </form>

            <p className="bb-login__register">Belum punya akun?{" "}
              <Link to="/register-participant">Daftar sekarang</Link>
            </p>
          </div>
        </section>
      </div>
    </main>
  );
}
