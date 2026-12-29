import { useEffect, useState } from "react";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:7080";
const TESTER_USER_ID = "11111111-1111-1111-1111-111111111111";
const SEED_EXAM_ID = "22222222-2222-2222-2222-222222222222";

type Question = {
  id: string;
  position: number;
  prompt_text: string;
  passage_text?: string;
  options: string[];
  cefr_level: string;
};

type Attempt = {
  id: string;
  status: string;
  expires_at: string;
  raw_score?: number;
  nclc_level?: number;
};

type Screen = "start" | "exam" | "result";

export default function App() {
  const [dark, setDark] = useState(false);
  const [screen, setScreen] = useState<Screen>("start");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [attempt, setAttempt] = useState<Attempt | null>(null);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [currentIndex, setCurrentIndex] = useState(0);
  const [answers, setAnswers] = useState<Record<string, number>>({});
  const [timeLeft, setTimeLeft] = useState<number>(0);

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", dark ? "dark" : "light");
  }, [dark]);

  useEffect(() => {
    if (screen !== "exam" || !attempt?.expires_at) return;

    const tick = () => {
      const remaining = Math.max(
        0,
        Math.floor((new Date(attempt.expires_at).getTime() - Date.now()) / 1000)
      );
      setTimeLeft(remaining);
    };

    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, [screen, attempt]);

  const formatTime = (secs: number) => {
    const m = Math.floor(secs / 60).toString().padStart(2, "0");
    const s = (secs % 60).toString().padStart(2, "0");
    return `${m}:${s}`;
  };

  async function startExam() {
    setLoading(true);
    setError(null);
    try {
      const [qRes, aRes] = await Promise.all([
        fetch(`${API_URL}/api/v1/exams/${SEED_EXAM_ID}/modules/READING/questions`),
        fetch(`${API_URL}/api/v1/exams/${SEED_EXAM_ID}/modules/READING/attempts`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ user_id: TESTER_USER_ID, exam: "TEF" }),
        }),
      ]);

      if (!qRes.ok || !aRes.ok) {
        throw new Error("Could not load exam. Ensure the API and seed data are running.");
      }

      const qData: Question[] = await qRes.json();
      const aData: Attempt = await aRes.json();

      setQuestions(qData);
      setAttempt(aData);
      setAnswers({});
      setCurrentIndex(0);
      setScreen("exam");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to start exam");
    } finally {
      setLoading(false);
    }
  }

  async function selectOption(questionId: string, optionIndex: number) {
    setAnswers((prev) => ({ ...prev, [questionId]: optionIndex }));
    if (!attempt) return;

    try {
      await fetch(`${API_URL}/api/v1/exams/attempts/${attempt.id}/answers`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          question_id: questionId,
          selected_option: optionIndex,
        }),
      });
    } catch {
      // Answer remains in local state; user can keep going
    }
  }

  async function submitExam() {
    if (!attempt) return;
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(`${API_URL}/api/v1/exams/attempts/${attempt.id}/submit`, {
        method: "POST",
      });
      if (!res.ok) throw new Error("Submission failed");

      const graded: Attempt = await res.json();
      setAttempt(graded);
      setScreen("result");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to submit");
    } finally {
      setLoading(false);
    }
  }

  const currentQuestion = questions[currentIndex];

  return (
    <div className="app">
      <header className="header">
        <div className="brand">CapNCLC</div>
        <div className="header-right">
          {screen === "exam" && <div className="timer">{formatTime(timeLeft)}</div>}
          <button onClick={() => setDark((d) => !d)}>
            {dark ? "Light" : "Dark"}
          </button>
        </div>
      </header>

      <main className="container">
        {error && <div className="error-box">{error}</div>}

        {screen === "start" && (
          <div className="card">
            <h1>TEF Canada — Mini Diagnostic</h1>
            <p>
              5-question Reading comprehension sample covering CEFR A2 through C1.
              Your answers save automatically as you select them.
            </p>
            <button className="primary" onClick={startExam} disabled={loading}>
              {loading ? "Loading..." : "Start Test"}
            </button>
          </div>
        )}

        {screen === "exam" && currentQuestion && (
          <>
            <div className="exam-grid">
              <section className="panel">
                <div className="meta">
                  Passage {currentIndex + 1} of {questions.length} · {currentQuestion.cefr_level}
                </div>
                <p className="passage">{currentQuestion.passage_text}</p>
              </section>

              <section className="panel">
                <div className="meta">Question {currentQuestion.position}</div>
                <p className="prompt">{currentQuestion.prompt_text}</p>
                <div className="options">
                  {currentQuestion.options.map((opt, idx) => {
                    const isSelected = answers[currentQuestion.id] === idx;
                    return (
                      <button
                        key={idx}
                        className={`option-btn ${isSelected ? "selected" : ""}`}
                        onClick={() => selectOption(currentQuestion.id, idx)}
                      >
                        {String.fromCharCode(65 + idx)}. {opt}
                      </button>
                    );
                  })}
                </div>
              </section>
            </div>

            <div className="nav-bar">
              <button
                onClick={() => setCurrentIndex((i) => Math.max(0, i - 1))}
                disabled={currentIndex === 0}
              >
                Previous
              </button>

              <div className="nav-dots">
                {questions.map((q, idx) => (
                  <button
                    key={q.id}
                    className={`dot ${idx === currentIndex ? "current" : ""} ${
                      answers[q.id] !== undefined ? "answered" : ""
                    }`}
                    onClick={() => setCurrentIndex(idx)}
                  >
                    {idx + 1}
                  </button>
                ))}
              </div>

              {currentIndex < questions.length - 1 ? (
                <button
                  onClick={() => setCurrentIndex((i) => Math.min(questions.length - 1, i + 1))}
                >
                  Next
                </button>
              ) : (
                <button className="primary" onClick={submitExam} disabled={loading}>
                  {loading ? "Grading..." : "Submit Test"}
                </button>
              )}
            </div>
          </>
        )}

        {screen === "result" && attempt && (
          <div className="card">
            <h1>Test Complete</h1>
            <div className="score-row">
              <span>Raw Score</span>
              <strong>{attempt.raw_score ?? 0} / 260</strong>
            </div>
            <div className="score-row">
              <span>Estimated NCLC Level</span>
              <strong>NCLC {attempt.nclc_level ?? "-"}</strong>
            </div>
            <div className="score-row">
              <span>Express Entry NCLC 7+</span>
              <strong>{(attempt.nclc_level ?? 0) >= 7 ? "Met" : "Not Met"}</strong>
            </div>
            <button onClick={() => setScreen("start")}>Take Again</button>
          </div>
        )}
      </main>
    </div>
  );
}