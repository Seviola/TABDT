import { useEffect, useId, useRef, useState } from "react";
import { Link } from "react-router-dom";
import "../styles/pages/home.css";

function BlockCube({ motif = "diagonal", size = 60 }) {
  const reactId = useId().replaceAll(":", "");
  const id = (name) => `${name}-cube-${reactId}`;
  const back = motif === "white" ? `url(#${id("white")})` : `url(#${id("red")})`;
  const triangle = {
    diagonal: "M74 26 L74 90 L10 90 Z",
    diagonal2: "M10 26 L74 26 L10 90 Z",
  }[motif] || "";
  const base = motif === "red" ? `url(#${id("red")})` : `url(#${id("white")})`;

  return (
    <svg className={`bb-cube bb-cube--${motif}`} style={{ width: size, height: size }} viewBox="0 0 100 100" aria-hidden="true">
      <defs>
        <linearGradient id={id("red")} x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#F27377" /><stop offset="1" stopColor="#D63C43" /></linearGradient>
        <linearGradient id={id("white")} x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#FFFFFF" /><stop offset="1" stopColor="#F0E2DE" /></linearGradient>
        <linearGradient id={id("dA")} x1="0" y1="0" x2="1" y2="1"><stop offset=".46" stopColor="#E3D2CD" /><stop offset=".54" stopColor="#B7343B" /></linearGradient>
        <linearGradient id={id("dB")} x1="0" y1="0" x2="1" y2="1"><stop offset=".46" stopColor="#B7343B" /><stop offset=".54" stopColor="#E3D2CD" /></linearGradient>
        <clipPath id={id("clip")}><rect x="10" y="26" width="64" height="64" rx="16" /></clipPath>
        <filter id={id("shadow")} x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="3" /></filter>
      </defs>
      <ellipse cx="48" cy="94" rx="34" ry="4" fill="#5A2A30" opacity=".28" filter={`url(#${id("shadow")})`} />
      <rect x="24" y="12" width="64" height="64" rx="16" fill={back} />
      <g clipPath={`url(#${id("clip")})`}>
        <rect x="10" y="26" width="64" height="64" fill={base} />
        {triangle && <path d={triangle} fill={`url(#${id("red")})`} />}
      </g>
      <ellipse cx="24" cy="36" rx="9" ry="4" fill="#FFFFFF" opacity=".75" transform="rotate(-25 24 36)" />
    </svg>
  );
}

export function BlokiMascot({ pose = "halo", size = 220, mascotRef }) {
  const [jump, setJump] = useState(0);
  const reactId = useId().replaceAll(":", "");
  const id = (name) => `${name}-bloki-${reactId}`;
  const angles = { halo: [18, -150], tunjuk: [14, -170], rayakan: [150, -150], pikir: [16, 112] };
  const [leftAngle, rightAngle] = angles[pose] || angles.halo;
  const happy = pose === "rayakan";
  const leftAnimation = happy ? "bb-wave-arm 1s ease-in-out infinite" : "none";
  const rightAnimation = pose === "halo" || happy ? "bb-wave-arm 1.2s ease-in-out infinite" : "none";

  function sayHello(event) {
    setJump((value) => value + 1);
    event.currentTarget.dispatchEvent(new CustomEvent("bloki-sapa", { bubbles: true }));
  }

  function arm(x, rotation, animation) {
    return (
      <g transform={`rotate(${rotation} ${x} 176)`}>
        <g style={{ transformOrigin: `${x}px 176px`, animation }}>
          <rect x={x - 12} y="170" width="24" height="58" rx="12" fill={`url(#${id("white")})`} />
          <rect x={x - 12} y="212" width="24" height="9" fill="#E8575C" />
          <circle cx={x} cy="232" r="11" fill="#FFD9CB" />
        </g>
      </g>
    );
  }

  return (
    <svg ref={mascotRef} className={`bloki bloki--${pose}`} style={{ width: size, height: Math.round(size * 1.25) }} viewBox="0 0 240 300" role="button" tabIndex={0} aria-label="Bloki, maskot BrainBlock. Tekan untuk menyapa" onClick={sayHello} onKeyDown={(event) => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); sayHello(event); } }} xmlns="http://www.w3.org/2000/svg">
      <defs>
        <linearGradient id={id("red")} x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#F27377" /><stop offset="1" stopColor="#D63C43" /></linearGradient>
        <linearGradient id={id("white")} x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#FFFFFF" /><stop offset="1" stopColor="#F2E5E1" /></linearGradient>
        <linearGradient id={id("inside")} x1="0" y1="0" x2="1" y2="1"><stop offset=".46" stopColor="#E6D5D0" /><stop offset=".54" stopColor="#B7343B" /></linearGradient>
        <radialGradient id={id("shade")} cx="32%" cy="28%" r="85%"><stop offset=".45" stopColor="#5A1A20" stopOpacity="0" /><stop offset="1" stopColor="#5A1A20" stopOpacity=".2" /></radialGradient>
        <clipPath id={id("face")}><rect x="48" y="30" width="136" height="132" rx="36" /></clipPath>
        <filter id={id("blur")} x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="6" /></filter>
      </defs>
      <ellipse cx="120" cy="286" rx="64" ry="9" fill="#5A2A30" opacity=".35" filter={`url(#${id("blur")})`} style={{ transformOrigin: "120px 286px", animation: "bb-shadow 3.6s ease-in-out infinite" }} />
      <g key={jump} className="bloki-tubuh" style={{ transformOrigin: "120px 280px", animation: jump ? "bb-hop .6s ease-out" : "none" }}>
        <g style={{ animation: "bb-float 3.6s ease-in-out infinite" }}>
          <rect x="91" y="234" width="24" height="42" rx="12" fill={`url(#${id("red")})`} />
          <rect x="125" y="234" width="24" height="42" rx="12" fill={`url(#${id("red")})`} />
          {arm(82, leftAngle, leftAnimation)}
          <rect x="72" y="154" width="96" height="94" rx="38" fill={`url(#${id("white")})`} />
          <rect x="72" y="154" width="96" height="94" rx="38" fill={`url(#${id("shade")})`} />
          <path d="M90 162 Q120 182 150 162" stroke="#E7D3CD" strokeWidth="8" fill="none" strokeLinecap="round" />
          <path d="M108 172 V190 M132 172 V190" stroke="#E8575C" strokeWidth="3.5" strokeLinecap="round" />
          <rect x="114" y="197" width="13" height="13" rx="3" fill="#E8575C" transform="rotate(45 120.5 203.5)" />
          <path d="M92 222 Q120 214 148 222 V234 Q120 240 92 234 Z" fill="#F1E1DC" />
          <g style={{ transformOrigin: "120px 158px", animation: "bb-tilt 5s ease-in-out infinite" }}>
            <rect x="62" y="16" width="136" height="132" rx="36" fill={`url(#${id("inside")})`} />
            <g clipPath={`url(#${id("face")})`}>
              <rect x="48" y="30" width="136" height="132" fill={`url(#${id("white")})`} />
              <path d="M184 30 L184 162 L48 162 Z" fill={`url(#${id("red")})`} />
              <rect x="48" y="30" width="136" height="132" fill={`url(#${id("shade")})`} />
            </g>
            <ellipse cx="80" cy="52" rx="20" ry="9" fill="#FFFFFF" opacity=".85" transform="rotate(-25 80 52)" />
            {happy ? <>
              <path d="M84 100 Q96 82 108 100" stroke="#3B2A2F" strokeWidth="6" fill="none" strokeLinecap="round" />
              <path d="M130 100 Q142 82 154 100" stroke="#FFFFFF" strokeWidth="6" fill="none" strokeLinecap="round" />
              <path d="M105 117 Q119 142 133 117 Z" fill="#3B2A2F" />
            </> : <>
              <g style={{ transformOrigin: "96px 94px", animation: "bb-blink 4.5s infinite" }}><ellipse cx="96" cy="94" rx="15" ry="17" fill="#FFF" stroke="#EAD8D3" strokeWidth="1.5" /><g className="bloki-pupil"><ellipse cx="96" cy="97" rx="10" ry="12" fill="#3B2A2F" /><circle cx="92" cy="92" r="4" fill="#FFF" /></g></g>
              <g style={{ transformOrigin: "142px 94px", animation: "bb-blink 4.5s infinite" }}><ellipse cx="142" cy="94" rx="15" ry="17" fill="#FFF" /><g className="bloki-pupil"><ellipse cx="142" cy="97" rx="10" ry="12" fill="#3B2A2F" /><circle cx="138" cy="92" r="4" fill="#FFF" /></g></g>
              <path d="M108 121 Q119 133 130 121" stroke="#3B2A2F" strokeWidth="5" fill="none" strokeLinecap="round" />
            </>}
            <ellipse cx="76" cy="122" rx="11" ry="7" fill="#FF9AA2" opacity=".75" />
            <ellipse cx="164" cy="122" rx="11" ry="7" fill="#FFC3C7" opacity=".9" />
          </g>
          {arm(158, rightAngle, rightAnimation)}
          {pose === "pikir" && <><circle cx="200" cy="40" r="6" fill="#F8C9C4" style={{ animation: "bb-pop 2s ease-in-out infinite" }} /><circle cx="214" cy="22" r="9" fill="#F8C9C4" style={{ animation: "bb-pop 2s ease-in-out .3s infinite" }} /></>}
          {happy && <><rect x="20" y="30" width="10" height="16" rx="3" fill="#F6CF7A" transform="rotate(-20 25 38)" style={{ animation: "bb-pop 1.6s ease-in-out infinite" }} /><circle cx="214" cy="40" r="6" fill="#B9D7BE" style={{ animation: "bb-pop 1.6s ease-in-out .4s infinite" }} /><rect x="200" y="96" width="10" height="16" rx="3" fill="#F49A9E" transform="rotate(25 205 104)" style={{ animation: "bb-pop 1.6s ease-in-out .8s infinite" }} /><circle cx="28" cy="110" r="5" fill="#BFD6EA" style={{ animation: "bb-pop 1.6s ease-in-out 1.1s infinite" }} /></>}
        </g>
      </g>
    </svg>
  );
}

function Wave({ variant = "hero" }) {
  const paths = {
    hero: "M0 60 C 240 120, 420 0, 720 50 S 1200 110, 1440 40 V110 H0 Z",
    steps: "M0 40 C 300 100, 500 0, 800 50 S 1250 90, 1440 30 V111 H0 Z",
    report: "M0 50 C 260 0, 520 100, 760 50 S 1180 10, 1440 60 V111 H0 Z",
  };
  return <svg className={`bb-wave bb-wave--${variant}`} viewBox="0 0 1440 110" preserveAspectRatio="none" aria-hidden="true"><path d={paths[variant]} /></svg>;
}

export function Home() {
  const mascotRef = useRef(null);

  useEffect(() => {
    let frame = null;
    function followCursor(event) {
      if (frame !== null) return;
      const pointerX = event.clientX;
      const pointerY = event.clientY;
      frame = window.requestAnimationFrame(() => {
        frame = null;
        const x = Math.round(((pointerX / window.innerWidth) - 0.5) * 12);
        const y = Math.round(((pointerY / window.innerHeight) - 0.5) * 10);
        mascotRef.current?.querySelectorAll(".bloki-pupil").forEach((pupil) => {
          pupil.style.transform = `translate(${x}px, ${y}px)`;
        });
      });
    }

    document.addEventListener("mousemove", followCursor);
    return () => {
      document.removeEventListener("mousemove", followCursor);
      if (frame !== null) window.cancelAnimationFrame(frame);
    };
  }, []);

  return (
    <main className="bb-home">
      <svg className="bb-grain" aria-hidden="true"><filter id="bb-grain-filter"><feTurbulence type="fractalNoise" baseFrequency=".9" numOctaves="3" stitchTiles="stitch" /><feColorMatrix type="saturate" values="0" /></filter><rect width="100%" height="100%" filter="url(#bb-grain-filter)" /></svg>
      <section className="bb-hero">
        <span className="bb-blob bb-blob--one" /><span className="bb-blob bb-blob--two" />
        <div className="bb-wrap bb-hero__inner">
          <div className="bb-hero__copy">
            <span className="bb-label bb-label--left">Otak Atik Merah Puitih</span>
            <h1>Game menyusun balok,<br /><span className="bb-underline">BRAINBLOCK AI<svg viewBox="0 0 300 20" preserveAspectRatio="none" aria-hidden="true"><path d="M4 12 C 50 2, 90 20, 140 9 S 240 4, 296 12" /></svg></span></h1>
            <p>Ajak murid belajar sambil bermain! Susun balok merah putih mengikuti pola yang ditampilkan, lalu latih logika, ketelitian, dan kreativitas mereka di setiap tantangan.</p>
            <div className="bb-buttons">
              <Link to="/register-participant" className="bb-button bb-button--red">Daftar Akun</Link>
              <Link to="/login" className="bb-button bb-button--yellow">Masuk</Link>
              <a href="#cara" className="bb-button bb-button--white">Lihat Cara Kerja</a>
            </div>
          </div>
          <div className="bb-hero__art">
            <div className="bb-stage">
              <div className="bb-monitor"><div className="bb-monitor__frame"><div className="bb-monitor__screen"><div className="bb-pattern"><i /><i /><i /><i /></div><div className="bb-monitor__info"><span>Pola 1-8</span><b>Susun di meja</b></div></div></div><div className="bb-monitor__neck" /><div  className="bb-monitor__foot" />
              </div>
              <div className="bb-speech" aria-live="polite">Halo, Ayo Bermain dan Belajar!</div>
              <div className="bb-mascot-hero"><BlokiMascot pose="halo" size={260} mascotRef={mascotRef} /></div>
            </div>
          </div>
        </div>
        <Wave />
      </section>

      <section className="bb-steps" id="cara">
        <div className="bb-wrap bb-steps__inner">
          <div className="bb-heading"><h2>Empat langkah, tanpa ribet</h2><p>Dari mendaftarkan murid sampai laporan masuk, semuanya dari satu akun guru.</p></div>
          <svg className="bb-route" viewBox="0 0 900 70" preserveAspectRatio="none" aria-hidden="true"><path d="M0 35 C 110 -5, 220 75, 330 35 S 560 -5, 680 35 S 820 70, 900 35" /></svg>
          <div className="bb-step-grid">
            <article className="bb-step"><div className="bb-step__art"><div className="bb-mini-form"><small>Nama murid</small><span>Riri Ayu</span><div><span>Kelas 5A</span><b>+</b></div></div></div><span className="bb-step__number">Langkah 1</span><h3>Daftarkan murid</h3><p>Isi nama dan kelas, satu per satu atau sekaligus dari daftar.</p></article>
            <article className="bb-step"><div className="bb-step__art"><div className="bb-uid"><small>UID MURID</small><strong>riri1/riri01</strong></div></div><span className="bb-step__number">Langkah 2</span><h3>Dapatkan UID</h3><p>Setiap murid mendapat UID unik. Bisa disalin atau dicetak jadi kartu.</p></article>
            <article className="bb-step"><div className="bb-step__art"><div className="bb-pc"><div className="bb-pc__screen"><span className="bb-pc__field"><span className="bb-pc__typed">riri1/riri01</span><i className="bb-pc__caret" aria-hidden="true" /></span><b>Mulai</b></div><i className="bb-pc__stand" aria-hidden="true" /></div></div><span className="bb-step__number">Langkah 3</span><h3>Masukkan UID di PC</h3><p>Murid atau guru mengetik UID di PC BrainBlock untuk memulai.</p></article>
            <article className="bb-step">
              <div className="bb-step__art bb-step__art--cubes">
                <BlockCube motif="diagonal" size={70} />
                <BlockCube motif="diagonal2" size={64} />
                <BlockCube motif="white" size={60} />
              </div>  
              <span className="bb-step__number">Langkah 4</span>
              <h3>Murid menyusun balok</h3>
              <p>Pola muncul di layar, murid menyusun balok asli di meja sampai sama.</p>
            </article>
          </div>
          <div className="bb-ribbon"><span>✓</span> Selesai bermain, waktu akan otomatis masuk.</div>
        </div>
        <Wave variant="steps" />
      </section>

      <section className="bb-report" id="laporan">
        <div className="bb-wrap bb-report__inner">
          <div className="bb-report__visual"><div className="bb-mascot-corner"><BlokiMascot pose="tunjuk" size={130} /></div>
            <div className="bb-report-card"><div className="bb-report-card__head"><small>LAPORAN PERMAINAN</small><strong>Riri · Kelas 5A</strong></div>
              <div className="bb-report-stats"><div className="bb-stat bb-stat--red"><small>Durasi total</small><b>81.83</b></div><div className="bb-stat bb-stat--yellow"><small>Pola selesai</small><b>8 / 8</b></div><div className="bb-stat bb-stat--green"><small>Rata-rata / pola</small><b>9.97</b></div></div>
              <div className="bb-bars"><div><span>Pola 1</span><i><b style={{ width: "30%" }} /></i><span>7.11</span></div><div><span>Pola 2</span><i><b style={{ width: "52%" }} /></i><span>10.68</span></div><div><span>Pola 3</span><i><b className="bb-bar-long" style={{ width: "42%" }} /></i><span>9.97</span></div></div>
            </div>
          </div>
          <div className="bb-report__copy"><span className="bb-label bb-label--right">Laporan tiap permainan</span><h2>Durasi tercatat,<br />rekap tinggal unduh.</h2><div className="bb-point"><span>1</span>Hasil Waktu Setiap Tantangan.</div><div className="bb-point"><span>2</span>Total Waktu Masing-Masing Peserta.</div><div className="bb-point"><span>3</span>Rekap Hasil Permainan.</div><div className="bb-point"><span>4</span>Catatan Perkembangan Peserta.</div></div>
        </div>
        <Wave variant="report" />
      </section>

      <section className="bb-cta"><div className="bb-wrap bb-cta__box"><div className="bb-cta__mascot"><BlokiMascot pose="rayakan" size={120} /></div><div><h2>Siap mengajak murid bermain?</h2><p>Ayo bermain dan belajar bersama! Buat UID untuk kamu bermain, <br></br> lalu mencoba serunya menyusun balok di BrainBlock.</p></div><Link to="/register-participant" className="bb-button bb-button--red">Daftar Akun Anda</Link></div></section>
      <footer className="bb-footer"><div className="bb-wrap"><strong><a href="https://brainblock.id/" target="_blank" rel="noopener noreferrer">BrainBlock.id</a></strong><nav><a href="https://wa.me/6285645399871?text=Halo%2C%20saya%20ingin%20bertanya%20tentang%20BrainBlock%20AI." target="_blank" rel="noopener noreferrer">Kontak</a><a href="#privasi">Privasi Data Murid</a></nav></div></footer>
    </main>
  );
}
