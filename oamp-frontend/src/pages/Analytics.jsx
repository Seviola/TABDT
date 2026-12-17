import { useParams, Link, useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { useState, useEffect } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import api from "@/lib/axios";
import { ParticipantCard } from "@/components/ParticipantCard";
import { SessionBarChart } from "@/components/SessionBarChart";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Button } from "@/components/ui/button";
import {
  ArrowLeft,
  Loader2,
  AlertCircle,
  Clock,
  Zap,
  TrendingUp,
  FileText,
  Trophy,
  Sparkles,
  WifiOff,
  Lock,
  CreditCard,
  CheckCircle,
} from "lucide-react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { cn } from "@/lib/utils";
import { toast } from "sonner";

const chartColors = [ "#2563EB", "#10B981", "#F97316", "#8B5CF6", "#06B6D4", "#EAB308", "#EC4899", "#4F46E5", "#65A30D", "#64748B", ];

function getChronologicalSessions(sessions) {
  return [...(sessions || [])].sort((a, b) => {
    const timeA = Date.parse(a?.created_at);
    const timeB = Date.parse(b?.created_at);
    const hasTimeA = Number.isFinite(timeA);
    const hasTimeB = Number.isFinite(timeB);

    if (hasTimeA && hasTimeB && timeA !== timeB) return timeA - timeB;
    if (hasTimeA !== hasTimeB) return hasTimeA ? -1 : 1;

    const idA = Number(a?.id);
    const idB = Number(b?.id);
    if (Number.isFinite(idA) && Number.isFinite(idB) && idA !== idB) {
      return idA - idB;
    }

    return String(a?.id ?? "").localeCompare(String(b?.id ?? ""));
  });
}

function LevelTimeChart({ sessions, gameResult }) {
  const [selectedSession, setSelectedSession] = useState("all");

  const taskKeys = [
    "task01", "task02", "task03", "task04",
    "task05", "task06", "task07", "task08",
  ];

  const hasValidTime = (session) =>
    taskKeys.some((key) => {
      const value = session?.[key];

      return (
        value !== null &&
        value !== undefined &&
        value !== "" &&
        Number.isFinite(Number(value)) &&
        Number(value) > 0
      );
    });

  // Utamakan riwayat sesi yang mempunyai data waktu per level.
  const sessionData = getChronologicalSessions(sessions)
    .map((session, index) => ({
      session,
      sessionNumber: index + 1,
      isLatestResult: false,
    }))
    .filter(({ session }) => hasValidTime(session));

  // Jika semua sesi tidak mempunyai waktu per level,
  // gunakan hasil terbaru dari endpoint results sebagai cadangan.
  const validSessions =
    sessionData.length > 0
      ? sessionData
      : hasValidTime(gameResult)
        ? [
            {
              session: gameResult,
              sessionNumber: null,
              isLatestResult: true,
            },
          ]
        : [];

  if (validSessions.length === 0) {
    return (
      <div className="w-full space-y-3">
        <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
          Riwayat Waktu Pengerjaan
        </p>
        <p className="py-6 text-center text-sm text-muted-foreground">
          Belum ada data waktu per level dari riwayat sesi.
        </p>
      </div>
    );
  }

  const chartData = taskKeys.map((key, index) => {
    const point = { level: `L${index + 1}` };

    validSessions.forEach(({ session, sessionNumber }) => {
      const rawTime = session[key];
      const time = Number(rawTime);

      if (
        rawTime !== null &&
        rawTime !== undefined &&
        rawTime !== "" &&
        Number.isFinite(time) &&
        time > 0
      ) {
        point[`session${sessionNumber ?? "latest"}`] = time;
      }
    });

    return point;
  });

  const displayedSessions =
    selectedSession === "all"
      ? validSessions
      : validSessions.filter(({ sessionNumber, isLatestResult }) =>
          isLatestResult
            ? selectedSession === "latest"
            : String(sessionNumber) === selectedSession
        );

  return (
    <div className="w-full space-y-3">
      <div className="flex w-full flex-wrap items-center gap-3">
        <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
          Riwayat Waktu Pengerjaan
        </p>
        <Select
          value={selectedSession}
          onValueChange={setSelectedSession}
        >
          <SelectTrigger className="ml-auto h-9 w-[170px] shrink-0 rounded-xl border border-rose-300 bg-background px-3 text-xs font-medium text-foreground shadow-sm transition hover:border-rose-400 focus:ring-2 focus:ring-rose-200 sm:w-[190px]">
            <SelectValue placeholder="Pilih Sesi" />
          </SelectTrigger>

          <SelectContent className="rounded-2xl border border-rose-200 bg-background shadow-lg">
            <SelectItem value="all">Semua Sesi</SelectItem>

            {validSessions.map(({ sessionNumber, isLatestResult }) => (
              <SelectItem
                key={isLatestResult ? "latest" : sessionNumber}
                value={isLatestResult ? "latest" : String(sessionNumber)}
              >
                {isLatestResult ? "Hasil Terbaru" : `Sesi ${sessionNumber}`}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="h-[360px] w-full rounded-xl border border-border bg-card p-3 sm:p-4">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart
            data={chartData}
            margin={{ top: 12, right: 16, left: 4, bottom: 24 }}
          >
            <CartesianGrid
              strokeDasharray="3 3"
              vertical={false}
              stroke="#e5e7eb"
            />

            <XAxis
              dataKey="level"
              tickFormatter={(value) => `Soal ${value.slice(1)}`}
              tick={{ fontSize: 12, fill: "#6b7280" }}
              axisLine={{ stroke: "#e5e7eb" }}
              tickLine={false}
              tickMargin={10}
              label={{ value: "Urutan Soal", position: "insideBottom", offset: -16, style: { fill: "#6b7280", fontSize: 12, fontWeight: 500, }, }}/>

            <YAxis
              domain={[0, "auto"]}
              tick={{ fontSize: 11, fill: "#6b7280" }}
              axisLine={false}
              tickLine={false}
              width={48}
              tickFormatter={(value) => `${value}s`}
              label={{ value: "Waktu (detik)", angle: -90, position: "insideLeft", offset: 10, style: { fill: "#6b7280", fontSize: 12, fontWeight: 500, textAnchor: "middle", },}} />

            <Tooltip
              contentStyle={{
                borderRadius: 12,
                border: "1px solid #e5e7eb",
                boxShadow: "0 4px 16px rgba(0,0,0,0.08)",
              }}
              labelStyle={{
                fontWeight: 700,
                marginBottom: 6,
              }}
              labelFormatter={(label) => `Level ${label.slice(1)}`}
              formatter={(value, name) => {
                const session = displayedSessions.find(
                  ({ sessionNumber, isLatestResult }) =>
                    `session${isLatestResult ? "latest" : sessionNumber}` === name
                );

                const label = session?.isLatestResult
                  ? "Hasil Terbaru"
                  : `Sesi ${session?.sessionNumber}`;

                return [`${Number(value).toFixed(2)} detik`, label];
              }}
            />

            {displayedSessions.map(({ sessionNumber, isLatestResult }) => (
              <Line
                key={isLatestResult ? "latest" : sessionNumber}
                type="monotone"
                dataKey={`session${isLatestResult ? "latest" : sessionNumber}`}
                name={`session${isLatestResult ? "latest" : sessionNumber}`}
                stroke={chartColors[((sessionNumber ?? 1) - 1) % chartColors.length]}
                strokeWidth={2.5}
                dot={{
                  r: 4,
                  strokeWidth: 2,
                  fill: chartColors[((sessionNumber ?? 1) - 1) % chartColors.length],
                }}
                activeDot={{ r: 6 }}
                connectNulls={false}
                isAnimationActive
              />
            ))}
          </LineChart>
        </ResponsiveContainer>
      </div>

      <div className="flex flex-wrap justify-center gap-x-5 gap-y-2">
        {displayedSessions.map(({ sessionNumber, isLatestResult }) => (
          <div
            key={isLatestResult ? "latest" : sessionNumber}
            className="flex items-center gap-2 text-xs font-medium text-muted-foreground"
          >
            <span
              className="h-2.5 w-2.5 rounded-full"
              style={{
                backgroundColor: chartColors[((sessionNumber ?? 1) - 1) % chartColors.length],
              }}
            />
            {isLatestResult ? "Hasil Terbaru" : `Sesi ${sessionNumber}`}
          </div>
        ))}
      </div>
    </div>
  );
}

function TotalTimeAttemptChart({ sessions }) {
  const chartData = getChronologicalSessions(sessions)
    .map((session, index) => ({ session, sessionNumber: index + 1 }))
    .filter(({ session }) => {
      const time = Number(session.total_time);

      return (
        session.total_time !== null &&
        session.total_time !== undefined &&
        session.total_time !== "" &&
        Number.isFinite(time) &&
        time > 0
      );
    })
    .map(({ session, sessionNumber }) => ({
      session: `Sesi ${sessionNumber}`,
      totalTime: Number(session.total_time),
    }));

  if (chartData.length === 0) {
    return (
      <p className="py-6 text-center text-sm text-muted-foreground">
        Belum ada data total waktu sesi.
      </p>
    );
  }
  // Lebar plot mengikuti jumlah sesi,
  const chartWidth = chartData.length * 56 + 48;

  return (
    <div className="w-full rounded-xl border border-border bg-card p-3 sm:p-4">
      <div className="w-full overflow-x-auto">
        <div
          style={{ width: `${chartWidth}px`, height: "244px", }} >
          <ResponsiveContainer width="100%" height="100%">
            <BarChart
              data={chartData}
              margin={{ top: 8, right: 4, left: 0, bottom: 28, }}
              barCategoryGap={4}
              barGap={0} >

              <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#e5e7eb" />

              <XAxis
                dataKey="session"
                tick={{ fontSize: 11, fill: "#6b7280" }}
                axisLine={{ stroke: "#e5e7eb" }}
                tickLine={false}
                tickMargin={6}
                interval={0}
                padding={{ left: 2, right: 2 }}
                tickSize={0}
                label={{ value: "Sesi Pengerjaan", position: "insideBottom", offset: -22, style: { fill: "#6b7280", fontSize: 12,fontWeight: 500, }, }} />

              <YAxis
                domain={[0, "auto"]}
                tick={{ fontSize: 10, fill: "#6b7280" }}
                axisLine={false}
                tickLine={false}
                width={52}
                tickFormatter={(value) => `${value}s`}
                label={{ value: "Waktu (detik)", angle: -90, position: "insideLeft", offset: 8, style: { fill: "#6b7280",fontSize: 12, fontWeight: 500, textAnchor: "middle", }, }} />

              <Tooltip
                contentStyle={{
                  borderRadius: 12,
                  border: "1px solid #e5e7eb",
                  boxShadow: "0 4px 16px rgba(0,0,0,0.08)",
                }}
                labelStyle={{
                  fontWeight: 700,
                  marginBottom: 6,
                }}
                formatter={(value) => [
                  `${Number(value).toFixed(2)} detik`,
                  "Total Waktu",
                ]}
                labelFormatter={(label) => label}
              />

              <Bar
                dataKey="totalTime"
                name="Total Waktu"
                barSize={36}
                maxBarSize={36}
                radius={[0, 0, 0, 0]}
              >
                {chartData.map((entry, index) => (
                  <Cell
                    key={entry.session}
                    fill={
                      chartColors[index % chartColors.length]
                    }
                  />
                ))}
              </Bar>
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>
    </div>
  );
}

function PlayingTimeSummary({ sessions }) {
  const taskKeys = [
    "task01", "task02", "task03", "task04",
    "task05", "task06", "task07", "task08",
  ];
  const validAttempts = getChronologicalSessions(sessions)
    .map((session, index) => {
      const taskTimes = taskKeys.map((key) => session?.[key]);
      const hasCompleteValidTimes = taskTimes.every((value) =>
        value !== null &&
        value !== undefined &&
        value !== "" &&
        Number.isFinite(Number(value)) &&
        Number(value) > 0
      );

      return hasCompleteValidTimes
        ? {
            sessionNumber: index + 1,
            totalTime: taskTimes.reduce((sum, value) => sum + Number(value), 0),
          }
        : null;
    })
    .filter(Boolean);

  const formatNumber = (value) =>
    new Intl.NumberFormat("id-ID", {
      maximumFractionDigits: 2,
    }).format(value);
  const formatSeconds = (value) => `${formatNumber(value)} detik`;
  const formatDisplayDuration = (value) => {
    if (value < 60) return formatSeconds(value);

    const roundedValue = Math.round(value * 100) / 100;
    const minutes = Math.floor(roundedValue / 60);
    const remainingSeconds = roundedValue - minutes * 60;
    const minuteLabel = remainingSeconds === 0
      ? `${minutes} menit`
      : `${minutes}m ${formatNumber(remainingSeconds)}s`;

    return `${formatSeconds(roundedValue)} (${minuteLabel})`;
  };

  const metricCard = (label, value, detail, tone) => (
    <div key={label} className={`min-w-0 rounded-2xl border p-4 shadow-sm motion-safe:transition-all motion-safe:duration-300 motion-reduce:transform-none motion-reduce:transition-none motion-safe:hover:-translate-y-0.5 motion-safe:hover:scale-[1.01] motion-safe:hover:shadow-md ${tone}`}>
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-bold leading-tight tabular-nums text-foreground sm:text-2xl">
        {value}
      </p>
      <div className="mt-1 flex min-h-5 flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
        {detail}
      </div>
    </div>
  );

  if (validAttempts.length === 0) {
    return (
      <Card className="border border-border shadow-sm">
        <CardHeader className="bg-muted border-b border-border py-4">
          <CardTitle className="flex items-center gap-2 text-foreground text-base">
            <Clock className="h-5 w-5 text-blue-600" />
            Ringkasan Waktu Bermain
          </CardTitle>
        </CardHeader>
        <CardContent className="py-5">
          <p className="py-4 text-center text-sm text-muted-foreground">
            Belum ada data waktu sesi yang lengkap.
          </p>
        </CardContent>
      </Card>
    );
  }

  const sortedTimes = validAttempts
    .map(({ totalTime }) => totalTime)
    .sort((a, b) => a - b);
  const count = sortedTimes.length;
  const totalTime = validAttempts.reduce((sum, attempt) => sum + attempt.totalTime, 0);
  const mean = sortedTimes.reduce((sum, time) => sum + time, 0) / count;
  const middle = Math.floor(count / 2);
  const median = count % 2 === 0
    ? (sortedTimes[middle - 1] + sortedTimes[middle]) / 2
    : sortedTimes[middle];
  const fastest = validAttempts.reduce((best, attempt) =>
    attempt.totalTime < best.totalTime ? attempt : best
  );
  const slowest = validAttempts.reduce((worst, attempt) =>
    attempt.totalTime > worst.totalTime ? attempt : worst
  );
  return (
    <Card className="border border-border shadow-sm">
      <CardHeader className="bg-muted border-b border-border py-4">
        <CardTitle className="flex items-center gap-2 text-foreground text-base">
          <Clock className="h-5 w-5 text-blue-600" />
          Ringkasan Waktu Bermain
        </CardTitle>
      </CardHeader>
      <CardContent className="py-5">
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {metricCard(
            "Total Sesi",
            `${count} Percobaan`,
            `Total waktu: ${formatSeconds(totalTime)}`,
            "border-blue-400 bg-blue-100/70 hover:border-blue-500 dark:border-blue-800 dark:bg-blue-950/60 dark:hover:border-blue-700"
          )}
          {metricCard(
            "Rentang Waktu",
            formatDisplayDuration(slowest.totalTime - fastest.totalTime),
            "Selisih terlama & tercepat",
            "border-pink-400 bg-pink-100/70 hover:border-pink-500 dark:border-pink-800 dark:bg-pink-950/60 dark:hover:border-pink-700"
          )}
          {metricCard("Rata-rata Waktu", formatDisplayDuration(mean), "Dari semua sesi", "border-emerald-400 bg-emerald-100/70 hover:border-emerald-500 dark:border-emerald-800 dark:bg-emerald-950/60 dark:hover:border-emerald-700")}
          {metricCard("Median Waktu", formatDisplayDuration(median), "Nilai tengah", "border-violet-400 bg-violet-100/70 hover:border-violet-500 dark:border-violet-800 dark:bg-violet-950/60 dark:hover:border-violet-700")}
          {metricCard(
            "Waktu Tercepat",
            formatDisplayDuration(fastest.totalTime),
            <><span className="rounded-full border border-amber-300 bg-white/80 px-2 py-0.5 font-semibold text-foreground dark:border-amber-800 dark:bg-slate-900/70">Sesi {fastest.sessionNumber}</span><span>Hebat, paling kilat!</span></>,
            "border-amber-400 bg-amber-100/70 hover:border-amber-500 dark:border-amber-800 dark:bg-amber-950/60 dark:hover:border-amber-700"
          )}
          {metricCard(
            "Waktu Terlama",
            formatDisplayDuration(slowest.totalTime),
            <><span className="rounded-full border border-orange-300 bg-white/80 px-2 py-0.5 font-semibold text-foreground dark:border-orange-800 dark:bg-slate-900/70">Sesi {slowest.sessionNumber}</span><span>Masih bisa lebih cepat.</span></>,
            "border-orange-400 bg-orange-100/70 hover:border-orange-500 dark:border-orange-800 dark:bg-orange-950/60 dark:hover:border-orange-700"
          )}
        </div>
      </CardContent>
    </Card>
  );
}

export function Analytics() {
  const { uid } = useParams();
  const navigate = useNavigate();
  const [downloadingRapor, setDownloadingRapor] = useState(false);
  const [aiAnalysis, setAiAnalysis] = useState(null);
  const [aiLoading, setAiLoading] = useState(false);
  const [aiError, setAiError] = useState(false);
  const [aiPaymentRequired, setAiPaymentRequired] = useState(false);
  const [paymentModalOpen, setPaymentModalOpen] = useState(false);
  const [processingPayment, setProcessingPayment] = useState(false);

  useEffect(() => {
    if (document.querySelector('script[src*="snap.js"]')) return;
    const clientKey = import.meta.env.VITE_MIDTRANS_CLIENT_KEY;
    if (!clientKey) return;
    const script = document.createElement("script");
    script.src = "https://app.sandbox.midtrans.com/snap/snap.js";
    script.setAttribute("data-client-key", clientKey);
    script.async = true;
    document.body.appendChild(script);
  }, []);

  async function handleDownloadRapor() {
    setDownloadingRapor(true);
    try {
      const res = await api.get(`/export/rapor/${uid}`, { responseType: "blob" });
      const url = window.URL.createObjectURL(res);
      const link = document.createElement("a");
      link.href = url;
      link.setAttribute("download", `rapor-${uid}.pdf`);
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.URL.revokeObjectURL(url);
      toast.success("Rapor berhasil diunduh!");
    } catch {
      toast.error("Gagal mengunduh rapor. Server tidak tersedia.");
    } finally {
      setDownloadingRapor(false);
    }
  }

  async function handleGenerateAI() {
    setAiLoading(true);
    setAiError(false);
    setAiAnalysis(null);
    setAiPaymentRequired(false);

    try {
      const res = await api.get(`/participants/analysis/${uid}`, { timeout: 60000 });

      if (res.status === "success") {
        setAiAnalysis(res.data?.analysis || "");
        setAiPaymentRequired(false);
        toast.success("Analisis AI berhasil dibuat!");
      } else if (res.status === "fallback") {
        setAiAnalysis(res.data?.analysis || "");
        setAiPaymentRequired(false);
        toast.warning("AI sedang sibuk. Menampilkan pesan fallback.");
      } else if (res.status === "payment_required") {
        setAiPaymentRequired(true);
        toast.info("Hasil analisis terkunci. Selesaikan pembayaran untuk membuka.");
      } else {
        throw new Error("Invalid response status");
      }
    } catch {
      setAiError(true);
      toast.error("Gagal terhubung ke server.");
    } finally {
      setAiLoading(false);
    }
  }

  async function handlePaymentSuccess() {
    const clientKey = import.meta.env.VITE_MIDTRANS_CLIENT_KEY;
    setProcessingPayment(true);
    setPaymentModalOpen(false);

    try {
      const checkoutRes = await api.post(`/payment/checkout/${uid}`);
      if (checkoutRes.status !== "success") {
        throw new Error("Checkout failed");
      }
      const snapToken = checkoutRes.data?.token;
      if (!snapToken) {
        throw new Error("No token returned");
      }

      if (clientKey && window.snap) {
        window.snap.pay(snapToken, {
          onSuccess(_result) {
            toast.success("Pembayaran berhasil! Mengambil hasil analisis...");
            setAiPaymentRequired(false);
            setAiLoading(true);
            setAiError(false);
            api.get(`/participants/analysis/${uid}`, { timeout: 60000 })
              .then((res) => {
                if (res.status === "success") {
                  setAiAnalysis(res.data?.analysis || "");
                  toast.success("Analisis AI berhasil dibuka!");
                } else if (res.status === "fallback") {
                  setAiAnalysis(res.data?.analysis || "");
                } else {
                  throw new Error("Invalid response status");
                }
              })
              .catch(() => {
                setAiError(true);
                toast.error("Gagal mengambil hasil analisis.");
              })
              .finally(() => setAiLoading(false));
          },
          onPending(_result) {
            toast.info("Pembayaran pending. Selesaikan pembayaran untuk membuka hasil.");
          },
          onError(_result) {
            toast.error("Pembayaran gagal. Silakan coba lagi.");
          },
        });
      } else {
        const transactionId = checkoutRes.data?.transaction_id;
        await api.post(`/payment/simulate-success/${uid}`, { transaction_id: transactionId });
        toast.success("Pembayaran berhasil! Mengambil hasil analisis...");
        setAiPaymentRequired(false);
        setAiLoading(true);
        setAiError(false);
        const res = await api.get(`/participants/analysis/${uid}`, { timeout: 60000 });
        if (res.status === "success") {
          setAiAnalysis(res.data?.analysis || "");
          toast.success("Analisis AI berhasil dibuka!");
        } else if (res.status === "fallback") {
          setAiAnalysis(res.data?.analysis || "");
        } else {
          throw new Error("Invalid response status");
        }
      }
    } catch {
      toast.error("Pembayaran gagal. Coba lagi.");
    } finally {
      setProcessingPayment(false);
    }
  }

  const { data, isLoading, isError } = useQuery({
    queryKey: ["analytics", uid],
    queryFn: async () => {
      const [participantRes, sessionsRes, resultsRes] = await Promise.all([
        api.get(`/participants/uid/${uid}`),
        api.get(`/participants/uid/${uid}/sessions`),
        api.get(`/participants/uid/${uid}/results`).catch(() => ({ data: null })),
      ]);
      return { participant: participantRes.data, sessions: sessionsRes.data || [], gameResult: resultsRes.data || null };
    },
    retry: false,
  });

  if (isLoading) {
    return (
      <div className="flex flex-col items-center justify-center py-20 gap-3">
        <Loader2 className="h-8 w-8 animate-spin text-blue-600" />
        <p className="text-sm text-muted-foreground">Loading participant data...</p>
      </div>
    );
  }

  if (isError || !data) {
    return (
      <div className="flex flex-col items-center justify-center py-20 gap-4">
        <div className="h-20 w-20 rounded-full bg-red-50 flex items-center justify-center">
          <AlertCircle className="h-10 w-10 text-red-500" />
        </div>
        <h2 className="text-xl font-semibold text-foreground">Peserta tidak ditemukan</h2>
        <p className="text-muted-foreground">UID &quot;{uid}&quot; tidak terdaftar di sistem.</p>
        <Button variant="outline" onClick={() => navigate(-1)}>
          <ArrowLeft className="h-4 w-4 mr-2" />
            Kembali
          </Button>
      </div>
    );
  }

  const { participant, sessions, gameResult } = data;
  const chronologicalSessions = getChronologicalSessions(sessions);
  const totalSessions = sessions?.length || 0;
  const tasks = gameResult ? [
    gameResult.task01, gameResult.task02, gameResult.task03, gameResult.task04,
    gameResult.task05, gameResult.task06, gameResult.task07, gameResult.task08,
  ] : [];
  const averageLevelTime =
    tasks.length === 8 && tasks.every((t) => typeof t === "number" && t > 0)
      ? tasks.reduce((sum, t) => sum + t, 0) / 8
      : null;
  const hasTasks = tasks.some(t => t > 0);
  const cognitiveAge = gameResult?.cognitive_age;
  const variants = gameResult?.variant_list || [];

  function getSessionScore(s) {
    if (s.score != null) return s.score;
    // Fallback: level_reached × 1000 - total_time × 10
    if (s.level_reached != null) {
      return Math.max(0, Math.round(s.level_reached * 1000 - (s.total_time || 0) * 10));
    }
    return null;
  }

  const bestScore =
    totalSessions > 0
      ? Math.max(...sessions.map(getSessionScore).filter((v) => v != null))
      : null;
  const avgTime =
    totalSessions > 0
      ? (sessions.reduce((a, s) => a + (s.total_time || 0), 0) / totalSessions).toFixed(1)
      : null;
  const maxLevel =
    totalSessions > 0
      ? Math.max(...sessions.map((s) => s.level_reached ?? 0))
      : null;
  const totalScore =
    totalSessions > 0
      ? sessions.reduce((a, s) => a + (getSessionScore(s) || 0), 0)
      : null;

  const isPremium = participant?.is_premium || false;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <Button
            variant="ghost"
            size="icon"
            onClick={() => navigate(-1)}
          >
            <ArrowLeft className="h-5 w-5" />
          </Button>

          <div>
            <h1 className="text-2xl font-bold tracking-tight text-foreground">
              Detail Peserta
            </h1>
            <p className="text-sm text-muted-foreground">
              Data performa dan hasil assessment
            </p>
          </div>
        </div>
        <Button
          onClick={handleDownloadRapor}
          disabled={downloadingRapor}
          variant="outline"
        >
          {downloadingRapor ? (
            <>
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              Downloading...
            </>
          ) : (
            <>
              <FileText className="h-4 w-4 mr-2" />
              Download Rapor
            </>
          )}
        </Button>
      </div>

      {/* Premium gate banner */}
      {/* {!isPremium && (
        <div className="bg-amber-50 border border-amber-200 text-amber-800 px-4 py-3 rounded-lg text-sm flex items-center justify-between gap-3">
          <span className="flex items-center gap-2"><Lock className="h-4 w-4" />Data peserta terkunci. Bayar untuk membuka akses penuh.</span>
          <Button size="sm" asChild>
            <Link to={`/paywall/${uid}`}><CreditCard className="h-3.5 w-3.5 mr-1" />Bayar Rp 10.000</Link>
          </Button>
        </div>
      )} */}

      {/* Profile card */}
      <ParticipantCard participant={participant} sessions={sessions} />

      {/* Session summary cards */}
      {totalSessions > 0 && (
        <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
          <PremiumLock locked={!isPremium}>
            <MiniStat
              icon={<Trophy className="h-5 w-5" />}
              label="Best Score"
              value={bestScore != null ? Math.round(bestScore) : "N/A"}
              accent="amber"
            />
          </PremiumLock>
          <PremiumLock locked={!isPremium}>
            <MiniStat
              icon={<Trophy className="h-5 w-5" />}
              label="Total Points"
              value={totalScore != null ? Math.round(totalScore) : "N/A"}
              accent="yellow"
            />
          </PremiumLock>
          <PremiumLock locked={!isPremium}>
            <MiniStat
              icon={<TrendingUp className="h-5 w-5" />}
              label="Max Level"
              value={maxLevel ?? "N/A"}
              accent="green"
            />
          </PremiumLock>
          <PremiumLock locked={!isPremium}>
            <MiniStat
              icon={<Clock className="h-5 w-5" />}
              label="Avg Time"
              value={avgTime ? `${avgTime}s` : "N/A"}
              accent="blue"
            />
          </PremiumLock>
          <MiniStat
            icon={<Zap className="h-5 w-5" />}
            label="Sessions"
            value={totalSessions}
            accent="purple"
          />
        </div>
      )}

      {/* Per-level times + Cognitive Age + Variant — from game_results */}
      {gameResult && hasTasks && (
        <Card className="border border-border shadow-sm">
          <CardHeader className="bg-muted border-b border-border py-4">
            <CardTitle className="flex items-center gap-2 text-foreground text-base">
              <Zap className="h-5 w-5 text-blue-600" />
              Detail Performa
            </CardTitle>
          </CardHeader>
          <CardContent className="py-5 space-y-5">
            {/* Cognitive Age card */}
            {cognitiveAge > 0 && (
              <div className="rounded-xl bg-gradient-to-r from-red-50 to-white dark:from-red-950/30 dark:to-card border border-border p-4">
                <div className="flex items-center gap-4 flex-wrap">
                  <div className="rounded-full bg-primary/10 p-3">
                    <Sparkles className="h-6 w-6 text-primary" />
                  </div>
                  <div>
                    <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">Usia Kognitif</p>
                    <p className="text-2xl font-black text-foreground">{cognitiveAge} th</p>
                  </div>
                  <div className="text-sm text-muted-foreground">
                    (Aktual: {participant.age} th
                    <span className={cn("ml-1 font-bold", cognitiveAge > participant.age ? "text-amber-600" : "text-green-600")}>
                      {cognitiveAge > participant.age ? `+${cognitiveAge - participant.age}` : cognitiveAge < participant.age ? `-${participant.age - cognitiveAge}` : ""}
                    </span>
                    )
                  </div>
                </div>
              </div>
            )}

            {/* Per-level breakdown */}
            {/* <div>
              <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground mb-3">Waktu per Level</p>
              <div className="grid grid-cols-4 gap-2">
                {tasks.map((t, i) => (
                  <div key={i} className="rounded-lg bg-muted/50 border border-border p-3 text-center">
                    <div className="text-[10px] font-bold text-muted-foreground uppercase">L{i + 1}</div>
                    <div className="text-sm font-black tabular-nums text-foreground">{t.toFixed(2)}s</div>
                  </div>
                ))}
              </div>
            </div> */}

            {/* Grafik waktu per level */}
            <div className="border-t border-border pt-5">
              <LevelTimeChart sessions={chronologicalSessions} gameResult={gameResult}/>
            </div>

            {/* Grafik total waktu setiap sesi */}
            <div className="border-t border-border pt-5">
              <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground mb-3">
                Total Waktu per Sesi
              </p>
              <TotalTimeAttemptChart sessions={chronologicalSessions} />
            </div>

            {/* Variant list */}
            {variants.length > 0 && (
              <div>
                <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground mb-2">Varian Level</p>
                <div className="flex gap-1.5 flex-wrap">
                  {variants.map((v, i) => (
                    <Badge key={i} variant="outline" className="font-mono text-xs">
                      {i + 1}: {v}
                    </Badge>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      )}

      <PlayingTimeSummary sessions={chronologicalSessions} />

      {/* AI Health Consultant Card */}
      <Card className="border border-border shadow-sm">
        <CardHeader className="bg-muted border-b border-border py-4">
          <CardTitle className="flex items-center gap-2 text-foreground text-base">
            <Sparkles className="h-5 w-5 text-blue-600" />
            AI Health Consultant
          </CardTitle>
        </CardHeader>
        <CardContent className="py-6">
          {!aiAnalysis && !aiLoading && !aiError && (
            <div className="flex flex-col items-center justify-center py-8 gap-4">
              <div className="rounded-full bg-blue-50 p-4">
                <Sparkles className="h-8 w-8 text-blue-600" />
              </div>
              <div className="text-center">
                <p className="font-medium text-foreground">Dapatkan analisis kesehatan bertenaga AI</p>
                <p className="text-sm text-muted-foreground mt-1">AI akan menganalisis data performa peserta untuk memberikan rekomendasi kesehatan kognitif.</p>
              </div>
              <Button onClick={handleGenerateAI}>
                <Sparkles className="h-4 w-4 mr-2" />
                Generate AI Health Analysis
              </Button>
            </div>
          )}

          {aiLoading && (
            <div className="flex flex-col items-center justify-center py-8 gap-4">
              <Loader2 className="h-8 w-8 animate-spin text-blue-600" />
              <p className="text-sm text-muted-foreground">AI sedang menganalisis data peserta...</p>
              <div className="w-full max-w-md space-y-2">
                <div className="h-3 w-full bg-muted/60 rounded-full animate-pulse" />
                <div className="h-3 w-5/6 bg-muted/60 rounded-full animate-pulse" />
                <div className="h-3 w-4/6 bg-muted/60 rounded-full animate-pulse" />
              </div>
            </div>
          )}

          {aiPaymentRequired && !aiLoading && (
            <div className="relative flex flex-col items-center justify-center py-10 gap-4">
              <div className="absolute inset-0 flex flex-col gap-3 px-6 opacity-30 pointer-events-none select-none blur-[2px]">
                <div className="h-4 w-full bg-slate-300 rounded" />
                <div className="h-4 w-5/6 bg-slate-300 rounded" />
                <div className="h-4 w-4/6 bg-slate-300 rounded" />
                <div className="h-4 w-full bg-slate-300 rounded" />
                <div className="h-4 w-3/4 bg-slate-300 rounded" />
              </div>
              <div className="relative flex flex-col items-center gap-4 text-center">
                <div className="rounded-full bg-amber-100 p-5">
                  <Lock className="h-10 w-10 text-amber-600" />
                </div>
                <div>
                  <p className="font-semibold text-foreground text-lg">Analisis Premium</p>
                  <p className="text-sm text-muted-foreground mt-1 max-w-xs">Hasil lengkap AI Health Consultant hanya tersedia untuk pengguna premium.</p>
                </div>
                <Button onClick={() => setPaymentModalOpen(true)} className="font-semibold px-6">
                  <CreditCard className="h-4 w-4 mr-2" />
                  Buka Rapor AI Premium — Rp 50.000
                </Button>
                <p className="text-xs text-muted-foreground">Pembayaran aman via QRIS — Proses instant</p>
              </div>
            </div>
          )}

          {aiError && (
            <div className="flex flex-col items-center justify-center py-6 gap-3">
              <div className="rounded-full bg-muted p-4">
                <WifiOff className="h-8 w-8 text-muted-foreground" />
              </div>
              <div className="text-center">
                <p className="font-medium text-foreground">AI Consultant sedang offline</p>
                <p className="text-sm text-muted-foreground mt-1">Koneksi ke server AI terputus, namun data profil dan skor tetap aman.</p>
              </div>
              <Button variant="outline" onClick={handleGenerateAI} className="mt-2">
                <Sparkles className="h-4 w-4 mr-2" />
                Coba Lagi
              </Button>
            </div>
          )}

          {aiAnalysis && !aiLoading && !aiError && (
            <div className="space-y-4">
              <div className="rounded-lg bg-blue-50 p-6 prose prose-sm prose-slate max-w-none">
                <ReactMarkdown
                  remarkPlugins={[remarkGfm]}
                  components={{
                    a: ({ href, children, ...props }) => {
                      const safe = href && !href.startsWith("javascript:");
                      return safe
                        ? <a href={href} target="_blank" rel="noopener noreferrer" {...props}>{children}</a>
                        : <span className="text-red-400">{children}</span>;
                    },
                  }}
                >
                  {aiAnalysis}
                </ReactMarkdown>
              </div>
              <div className="rounded-lg border border-dashed border-border bg-muted px-4 py-3 text-xs text-muted-foreground">
                Hasil ini di-generate oleh AI untuk tujuan edukasi dan skrining awal, bukan sebagai diagnosis medis pengganti dokter.
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Session table */}
      <Card className="border border-border shadow-sm">
        <CardHeader className="bg-muted border-b border-border py-4">
          <CardTitle className="flex items-center justify-between text-foreground text-base">
            <span>Riwayat Sesi</span>
            <Badge variant="secondary">{totalSessions} sesi</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {totalSessions === 0 ? (
            <div className="text-center py-12 text-muted-foreground">
              <Zap className="h-10 w-10 mx-auto mb-3 text-muted-foreground/40" />
              <p className="font-medium text-foreground">Belum ada sesi dimainkan.</p>
              <p className="text-sm">Data sesi akan muncul setelah peserta bermain.</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <Table className="min-w-[760px]">
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="w-12 text-sm uppercase text-muted-foreground">#</TableHead>
                    <TableHead className="text-sm uppercase text-muted-foreground">Mode</TableHead>
                    <TableHead className="text-center text-sm uppercase text-muted-foreground">Level</TableHead>
                    <TableHead className="text-center text-sm uppercase text-muted-foreground">Rata-Rata Waktu</TableHead>
                    <TableHead className="text-center text-sm uppercase text-muted-foreground">Waktu</TableHead>
                    {/* <TableHead className="text-center text-xs uppercase text-muted-foreground">Ketangkasan</TableHead> */}
                    <TableHead className="text-center text-sm uppercase text-muted-foreground">Umur Kognitif</TableHead>
                    <TableHead className="text-sm uppercase text-muted-foreground">Tanggal</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {chronologicalSessions.map((s, i) => {
                    const score = getSessionScore(s);
                    const isBest = bestScore != null && score === bestScore;
                    const isMaxLevel = maxLevel != null && s.level_reached === maxLevel;
                    const averageSessionTime = s.level_reached === 8 && s.total_time != null ? s.total_time / s.level_reached : null;

                    return (
                      <TableRow key={s.id} className="group">
                        <TableCell className="font-mono text-muted-foreground">{i + 1}</TableCell>
                        <TableCell>
                          <Badge
                            variant={s.mode === "normal" ? "secondary" : "outline"}
                            className="capitalize text-xs"
                          >
                            {s.mode}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-center">
                          <span
                            className={cn(
                              "inline-flex items-center justify-center rounded-full w-8 h-8 text-sm font-bold",
                              isMaxLevel
                                ? "bg-green-100 text-green-700"
                                : "bg-muted text-foreground"
                            )}
                          >
                            {s.level_reached}
                          </span>
                        </TableCell>
                        <TableCell className="text-center">
                          <span className="font-bold text-base tabular-nums text-foreground">
                            {averageSessionTime != null ? `${averageSessionTime.toFixed(2)}s` : "—"}
                          </span>
                        </TableCell>
                        <TableCell className="text-center font-mono text-muted-foreground">
                          {s.total_time?.toFixed(1)}s
                        </TableCell>
                        {/* <TableCell className="text-center font-mono text-foreground">
                          {s.dexterity_score?.toFixed(1) ?? "—"}
                        </TableCell> */}
                        <TableCell className="text-center text-muted-foreground">
                          {s.cognitive_age ?? "—"}
                        </TableCell>
                        <TableCell className="text-muted-foreground text-sm">
                          {new Date(s.created_at).toLocaleString("id-ID", {
                            day: "numeric",
                            month: "short",
                            year: "numeric",
                            hour: "2-digit",
                            minute: "2-digit",
                          })}
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Score chart */}
      {/* {totalSessions > 0 && (
        <Card className="border border-border shadow-sm">
          <CardHeader className="bg-muted border-b border-border py-4">
            <CardTitle className="flex items-center gap-2 text-foreground text-base">
              <TrendingUp className="h-5 w-5" />
              Score Progress
            </CardTitle>
          </CardHeader>
          <CardContent>
            <SessionBarChart sessions={sessions} />
          </CardContent>
        </Card>
      )} */}

      {/* Payment Modal */}
      <Dialog open={paymentModalOpen} onOpenChange={setPaymentModalOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <CreditCard className="h-5 w-5 text-amber-600" />
              Pembayaran OAMP Premium
            </DialogTitle>
            <DialogDescription>
              Scan QRIS berikut untuk menyelesaikan pembayaran sebesar{" "}
              <strong>Rp 50.000</strong>
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col items-center gap-4 py-4">
            <div className="w-48 h-48 border border-dashed border-border rounded-xl flex items-center justify-center bg-muted">
              <div className="text-center">
                <div className="text-4xl mb-2">📱</div>
                <p className="text-xs text-muted-foreground font-medium">QRIS DUMMY</p>
                <p className="text-[10px] text-muted-foreground mt-1">Gopay • OVO • Dana • Shopeepay</p>
              </div>
            </div>

            <div className="w-full text-center space-y-1">
              <p className="text-sm font-semibold text-foreground">Total: Rp 50.000</p>
              <p className="text-xs text-muted-foreground">Pembayaran aman &amp; instant via QRIS</p>
            </div>

            <div className="w-full border-t border-border pt-4 space-y-2">
              <Button
                onClick={handlePaymentSuccess}
                disabled={processingPayment}
                className="w-full font-semibold"
              >
                {processingPayment ? (
                  <>
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                    Memproses...
                  </>
                ) : (
                  <>
                    <CheckCircle className="h-4 w-4 mr-2" />
                    Konfirmasi Pembayaran
                  </>
                )}
              </Button>
              <Button
                variant="outline"
                onClick={() => setPaymentModalOpen(false)}
                disabled={processingPayment}
                className="w-full"
              >
                Batal
              </Button>
            </div>

            <Button
              variant="ghost"
              size="sm"
              onClick={handlePaymentSuccess}
              disabled={processingPayment}
              className="text-xs text-muted-foreground hover:text-foreground"
            >
              [TEST] Simulasikan Bayar Sukses
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

const accentStyles = {
  blue: "border-blue-200 bg-blue-50 text-blue-700",
  green: "border-green-200 bg-green-50 text-green-700",
  amber: "border-amber-200 bg-amber-50 text-amber-700",
  yellow: "border-yellow-200 bg-yellow-50 text-yellow-700",
  purple: "border-purple-200 bg-purple-50 text-purple-700",
};

function MiniStat({ icon, label, value, accent }) {
  return (
    <div className={cn("flex items-center gap-3 rounded-xl border p-4", accentStyles[accent])}>
      <div className="rounded-md bg-white p-2">{icon}</div>
      <div>
        <p className="text-xs text-muted-foreground font-medium">{label}</p>
        <p className="text-lg font-bold">{value}</p>
      </div>
    </div>
  );
}

function PremiumLock({ children, locked }) {
  if (!locked) return children;
  return (
    <div className="relative">
      <div className="opacity-20 pointer-events-none select-none blur-[2px]">{children}</div>
      <div className="absolute inset-0 flex items-center justify-center">
        <div className="rounded-full bg-muted p-3 shadow-sm">
          <Lock className="h-5 w-5 text-muted-foreground" />
        </div>
      </div>
  </div>
  );
}
