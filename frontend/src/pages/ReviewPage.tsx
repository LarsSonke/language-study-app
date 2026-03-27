import { useEffect, useState } from "react";
import { getDueReviews, submitReview } from "../api/client";
import type { Word } from "../api/types";

type Phase = "loading" | "reviewing" | "answer" | "done";

export default function ReviewPage() {
  const [queue, setQueue] = useState<Word[]>([]);
  const [index, setIndex] = useState(0);
  const [phase, setPhase] = useState<Phase>("loading");
  const [correct, setCorrect] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    getDueReviews()
      .then((words) => {
        setQueue(words);
        setPhase(words.length > 0 ? "reviewing" : "done");
      })
      .catch(() => setError("Failed to load reviews"));
  }, []);

  if (phase === "loading") return <p className="loading">Loading due reviews…</p>;
  if (error) return <p className="error">{error}</p>;

  const current = queue[index];

  async function handleAnswer(isCorrect: boolean) {
    await submitReview(current.id, isCorrect).catch(() => {});
    if (isCorrect) setCorrect((c) => c + 1);
    setPhase("answer");
  }

  function next() {
    const nextIndex = index + 1;
    if (nextIndex >= queue.length) {
      setPhase("done");
    } else {
      setIndex(nextIndex);
      setPhase("reviewing");
    }
  }

  if (phase === "done") {
    return (
      <div className="page">
        <div className="card centered">
          <h1>Review Session Complete!</h1>
          <p className="big-stat">
            {correct} / {queue.length} correct
          </p>
          <p>Great work! Come back tomorrow for more reviews.</p>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <h1>Spaced Repetition Review</h1>
      <p className="progress">
        Card {index + 1} of {queue.length}
      </p>

      <div className="flashcard">
        {phase === "reviewing" && (
          <>
            <div className="flashcard-word">{current.german_word}</div>
            <p>Do you know this word?</p>
            <div className="flashcard-actions">
              <button onClick={() => handleAnswer(false)} className="btn-danger">
                ✗ Don't know
              </button>
              <button onClick={() => handleAnswer(true)} className="btn-success">
                ✓ Know it
              </button>
            </div>
          </>
        )}

        {phase === "answer" && (
          <>
            <div className="flashcard-word">{current.german_word}</div>
            <div className="flashcard-answer">
              <strong>Translation:</strong> {current.translation}
              {current.example_sentence && (
                <p>
                  <em>{current.example_sentence}</em>
                </p>
              )}
            </div>
            <button onClick={next} className="btn-primary">
              Next →
            </button>
          </>
        )}
      </div>
    </div>
  );
}
