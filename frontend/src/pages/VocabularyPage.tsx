import { useEffect, useState } from "react";
import { getWords, createWord, updateWord, deleteWord, generateWord } from "../api/client";
import type { Word } from "../api/types";

const DIFFICULTY_LABELS: Record<number, string> = { 1: "Easy", 2: "Medium", 3: "Hard" };

export default function VocabularyPage() {
  const [words, setWords] = useState<Word[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // New word form state
  const [form, setForm] = useState({
    german_word: "",
    translation: "",
    example_sentence: "",
    difficulty: 1,
  });
  const [submitting, setSubmitting] = useState(false);

  // Generate by AI state
  const [genDifficulty, setGenDifficulty] = useState<1 | 2 | 3>(1);
  const [genCount, setGenCount] = useState(1);
  const [generating, setGenerating] = useState(false);
  const [genProgress, setGenProgress] = useState(0);
  const [genWords, setGenWords] = useState<Word[]>([]);
  const [genError, setGenError] = useState("");

  useEffect(() => {
    fetchWords();
  }, []);

  async function fetchWords() {
    try {
      const data = await getWords();
      setWords(data);
    } catch {
      setError("Failed to load vocabulary");
    } finally {
      setLoading(false);
    }
  }

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    try {
      const word = await createWord({
        german_word: form.german_word,
        translation: form.translation,
        example_sentence: form.example_sentence,
        difficulty: form.difficulty as 1 | 2 | 3,
      });
      setWords((prev) => [word, ...prev]);
      setForm({ german_word: "", translation: "", example_sentence: "", difficulty: 1 });
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to add word");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleMarkLearned(word: Word) {
    try {
      const updated = await updateWord(word.id, { ...word, learned: !word.learned });
      setWords((prev) => prev.map((w) => (w.id === word.id ? updated : w)));
    } catch {
      setError("Failed to update word");
    }
  }

  async function handleDelete(id: number) {
    if (!window.confirm("Delete this word?")) return;
    try {
      await deleteWord(id);
      setWords((prev) => prev.filter((w) => w.id !== id));
    } catch {
      setError("Failed to delete word");
    }
  }

  async function handleGenerate() {
    setGenerating(true);
    setGenWords([]);
    setGenError("");
    setGenProgress(0);
    const results = await Promise.allSettled(
      Array.from({ length: genCount }, () =>
        generateWord(genDifficulty).then((w) => {
          setGenProgress((p) => p + 1);
          setWords((prev) => [w, ...prev]);
          return w;
        })
      )
    );
    const saved = results
      .filter((r): r is PromiseFulfilledResult<Word> => r.status === "fulfilled")
      .map((r) => r.value);
    const failed = results.filter((r) => r.status === "rejected").length;
    setGenWords(saved);
    if (failed > 0) {
      const firstErr = (results.find((r) => r.status === "rejected") as PromiseRejectedResult).reason;
      setGenError(
        failed === genCount
          ? (firstErr instanceof Error ? firstErr.message : "Generation failed")
          : `${saved.length} saved; ${failed} failed`
      );
    }
    setGenerating(false);
  }

  if (loading) return <p className="loading">Loading vocabulary…</p>;

  return (
    <div className="page">
      <h1>Vocabulary</h1>
      {error && <p className="error">{error}</p>}

      <section className="card">
        <h2>Add New Word</h2>
        <form onSubmit={handleAdd} className="word-form">
          <input
            placeholder="German word"
            value={form.german_word}
            onChange={(e) => setForm({ ...form, german_word: e.target.value })}
            required
          />
          <input
            placeholder="Translation"
            value={form.translation}
            onChange={(e) => setForm({ ...form, translation: e.target.value })}
            required
          />
          <input
            placeholder="Example sentence (optional)"
            value={form.example_sentence}
            onChange={(e) => setForm({ ...form, example_sentence: e.target.value })}
          />
          <select
            value={form.difficulty}
            onChange={(e) => setForm({ ...form, difficulty: Number(e.target.value) })}
          >
            <option value={1}>Easy</option>
            <option value={2}>Medium</option>
            <option value={3}>Hard</option>
          </select>
          <button type="submit" disabled={submitting}>
            {submitting ? "Adding…" : "Add Word"}
          </button>
        </form>
      </section>

      <section className="card">
        <h2>Generate by AI</h2>
        <p style={{ color: "var(--text-muted)", marginBottom: "1rem" }}>
          Pick a difficulty and let AI generate a German word, save it to your vocabulary, and use it in quizzes.
        </p>
        <div className="mode-selector" style={{ marginBottom: "1rem" }}>
          {([1, 2, 3] as const).map((d) => (
            <label key={d} className="radio-label">
              <input
                type="radio"
                name="gen-difficulty"
                value={d}
                checked={genDifficulty === d}
                onChange={() => setGenDifficulty(d)}
              />
              <span className="radio-custom" />
              {DIFFICULTY_LABELS[d]}
            </label>
          ))}
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: "0.75rem", marginBottom: "1rem" }}>
          <span style={{ color: "var(--text-muted)", fontSize: "0.85rem", textTransform: "uppercase", letterSpacing: "0.08em" }}>Amount</span>
          {([1, 3, 5, 10] as const).map((n) => (
            <button
              key={n}
              type="button"
              onClick={() => setGenCount(n)}
              style={{
                padding: "0.25rem 0.65rem",
                border: `1px solid ${genCount === n ? "var(--primary)" : "var(--border)"}`,
                background: genCount === n ? "var(--primary-glow)" : "transparent",
                color: genCount === n ? "var(--primary)" : "var(--text-muted)",
                fontFamily: "var(--mono)",
                fontSize: "0.85rem",
                cursor: "pointer",
              }}
            >
              {n}
            </button>
          ))}
        </div>
        <button onClick={handleGenerate} disabled={generating} className="btn-primary">
          {generating
            ? `Generating… (${genProgress}/${genCount})`
            : `Generate ${genCount > 1 ? genCount + " words" : "word"} & Save`}
        </button>
        {genError && <p className="error" style={{ marginTop: "0.75rem" }}>{genError}</p>}
        {genWords.length > 0 && (
          <div style={{ marginTop: "1rem" }}>
            <p className="saved-notice">{genWords.length} word{genWords.length > 1 ? "s" : ""} added to vocabulary</p>
            <div style={{ display: "flex", flexDirection: "column", gap: "0.5rem", marginTop: "0.5rem" }}>
              {genWords.map((w) => (
                <div key={w.id} style={{ padding: "0.6rem 0.75rem", background: "var(--surface-2)", borderLeft: "3px solid var(--primary)" }}>
                  <span style={{ fontFamily: "var(--mono)", fontSize: "1rem", color: "var(--primary)" }}>{w.german_word}</span>
                  <span style={{ color: "var(--text-muted)", margin: "0 0.5rem" }}>—</span>
                  <span>{w.translation}</span>
                  {w.example_sentence && (
                    <p style={{ margin: "0.25rem 0 0", color: "var(--text-muted)", fontStyle: "italic", fontSize: "0.85rem" }}>
                      {w.example_sentence}
                    </p>
                  )}
                </div>
              ))}
            </div>
          </div>
        )}
      </section>

      <section>
        <h2>My Words ({words.length})</h2>
        {words.length === 0 && <p>No words yet. Add your first word above!</p>}
        <div className="word-grid">
          {words.map((word) => (
            <div key={word.id} className={`word-card ${word.learned ? "learned" : ""}`}>
              <div className="word-header">
                <h3>{word.german_word}</h3>
                <span className={`badge difficulty-${word.difficulty}`}>
                  {DIFFICULTY_LABELS[word.difficulty]}
                </span>
              </div>
              <p className="translation">{word.translation}</p>
              {word.example_sentence && (
                <p className="example">
                  <em>{word.example_sentence}</em>
                </p>
              )}
              <div className="word-actions">
                <button
                  onClick={() => handleMarkLearned(word)}
                  className={word.learned ? "btn-secondary" : "btn-primary"}
                >
                  {word.learned ? "Mark Unlearned" : "Mark Learned"}
                </button>
                <button onClick={() => handleDelete(word.id)} className="btn-danger">
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
