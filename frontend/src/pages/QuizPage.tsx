import { useState } from "react";
import { getQuiz, submitReview } from "../api/client";
import type { QuizQuestion } from "../api/types";

type Option = "A" | "B" | "C";
type Phase = "idle" | "question" | "result";

export default function QuizPage() {
  const [quiz, setQuiz] = useState<QuizQuestion | null>(null);
  const [selected, setSelected] = useState<Option | null>(null);
  const [phase, setPhase] = useState<Phase>("idle");
  const [score, setScore] = useState({ correct: 0, total: 0 });
  const [error, setError] = useState("");

  async function loadQuiz() {
    setError("");
    setSelected(null);
    try {
      const q = await getQuiz();
      setQuiz(q);
      setPhase("question");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not load quiz");
    }
  }

  async function handleSelect(option: Option) {
    if (phase !== "question" || !quiz) return;
    setSelected(option);
    const isCorrect = option === quiz.answer;
    setScore((s) => ({ correct: s.correct + (isCorrect ? 1 : 0), total: s.total + 1 }));
    await submitReview(quiz.word_id, isCorrect).catch(() => {});
    setPhase("result");
  }

  const optionClass = (opt: Option): string => {
    if (phase !== "result" || !quiz) return "";
    if (opt === quiz.answer) return "correct";
    if (opt === selected) return "incorrect";
    return "";
  };

  return (
    <div className="page">
      <h1>Quiz</h1>
      {score.total > 0 && (
        <p className="score-badge">
          Score: {score.correct}/{score.total} (
          {Math.round((score.correct / score.total) * 100)}%)
        </p>
      )}

      {error && <p className="error">{error}</p>}

      {phase === "idle" && (
        <div className="card centered">
          <p>Test your knowledge of your vocabulary words!</p>
          <button onClick={loadQuiz} className="btn-primary btn-large">
            Start Quiz
          </button>
        </div>
      )}

      {quiz && phase !== "idle" && (
        <div className="quiz-card">
          <p className="quiz-question">{quiz.question}</p>
          <div className="quiz-options">
            {(["A", "B", "C"] as Option[]).map((opt) => (
              <button
                key={opt}
                onClick={() => handleSelect(opt)}
                disabled={phase === "result"}
                className={`quiz-option ${optionClass(opt)} ${selected === opt ? "selected" : ""}`}
              >
                <strong>{opt})</strong> {quiz.options[opt]}
              </button>
            ))}
          </div>

          {phase === "result" && (
            <div className="result-feedback">
              {selected === quiz.answer ? (
                <p className="feedback-correct">✓ Correct!</p>
              ) : (
                <p className="feedback-incorrect">
                  ✗ Incorrect. Answer: {quiz.answer}) {quiz.options[quiz.answer]}
                </p>
              )}
              <button onClick={loadQuiz} className="btn-primary">
                Next Question →
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
