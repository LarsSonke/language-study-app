import { useState } from "react";
import { analyzeText, createWord } from "../api/client";
import type { AnalysisResult, GrammarResult, SentenceResult } from "../api/types";

export default function AnalyzePage() {
  const [text, setText] = useState("");
  const [mode, setMode] = useState<"sentence" | "grammar">("sentence");
  const [result, setResult] = useState<AnalysisResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [savedMsg, setSavedMsg] = useState("");

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setResult(null);
    setSavedMsg("");
    setLoading(true);
    try {
      const data = await analyzeText(text, mode);
      setResult(data);
      // Auto-save word when generating an example sentence
      if (data.mode === "sentence") {
        const r = data.result as SentenceResult;
        try {
          await createWord({
            german_word: data.input_text,
            translation: r.word_translation || r.translation,
            example_sentence: r.german_sentence,
            difficulty: 1,
          });
          setSavedMsg(`"${data.input_text}" saved to vocabulary.`);
        } catch {
          // Word likely already exists — not an error worth surfacing
        }
      }
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Analysis failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <h1>AI Language Analyzer</h1>
      <p>Enter a German word or sentence to get AI-powered explanations.</p>

      <div className="card">
        <form onSubmit={handleSubmit} className="analyze-form">
          <div className="mode-selector">
            <label className="radio-label">
              <input
                type="radio"
                value="sentence"
                checked={mode === "sentence"}
                onChange={() => setMode("sentence")}
              />
              <span className="radio-custom" />
              Generate example sentence
            </label>
            <label className="radio-label">
              <input
                type="radio"
                value="grammar"
                checked={mode === "grammar"}
                onChange={() => setMode("grammar")}
              />
              <span className="radio-custom" />
              Explain grammar
            </label>
          </div>
          <input
            type="text"
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={mode === "sentence" ? "e.g. laufen" : "e.g. Ich gehe zur Schule"}
            required
            className="analyze-input"
          />
          <button type="submit" disabled={loading} className="btn-primary">
            {loading ? "Analyzing…" : "Analyze"}
          </button>
        </form>
      </div>

      {error && <p className="error">{error}</p>}
      {savedMsg && <p className="saved-notice">{savedMsg}</p>}

      {result && (
        <div className="card result-card">
          <h2>Result for: <em>{result.input_text}</em></h2>

          {result.mode === "sentence" && (
            <SentenceResultView result={result.result as SentenceResult} />
          )}
          {result.mode === "grammar" && (
            <GrammarResultView result={result.result as GrammarResult} inputText={result.input_text} />
          )}
        </div>
      )}
    </div>
  );
}

function SentenceResultView({ result }: { result: SentenceResult }) {
  return (
    <div className="sentence-result">
      <p className="german-sentence">{result.german_sentence}</p>
      <p className="translation">{result.translation}</p>
      {result.notes && <p className="notes"><strong>Note:</strong> {result.notes}</p>}
    </div>
  );
}

function GrammarResultView({ result, inputText }: { result: GrammarResult; inputText: string }) {
  const [saved, setSaved] = useState<Record<number, boolean>>({});

  async function saveToken(i: number, token: string, translation: string) {
    try {
      await createWord({
        german_word: token,
        translation,
        example_sentence: inputText,
        difficulty: 1,
      });
      setSaved((prev) => ({ ...prev, [i]: true }));
    } catch {
      setSaved((prev) => ({ ...prev, [i]: true })); // mark saved even if duplicate
    }
  }

  return (
    <div className="grammar-result">
      <p className="translation"><strong>Translation:</strong> {result.translation}</p>
      <p className="explanation">{result.explanation}</p>
      <h3>Word Breakdown</h3>
      <table className="breakdown-table">
        <thead>
          <tr>
            <th>German</th>
            <th>Translation</th>
            <th>Part of Speech</th>
            <th>Save</th>
          </tr>
        </thead>
        <tbody>
          {result.breakdown.map((row, i) => (
            <tr key={i}>
              <td style={{ fontFamily: "var(--mono)", color: "var(--text-bright)" }}>{row.token}</td>
              <td>{row.translation}</td>
              <td style={{ color: "var(--text-muted)", fontSize: ".8rem" }}>{row.part_of_speech}</td>
              <td>
                <button
                  className={saved[i] ? "btn-success" : "btn-secondary"}
                  style={{ fontSize: ".7rem", padding: ".25rem .6rem" }}
                  onClick={() => saveToken(i, row.token, row.translation)}
                  disabled={saved[i]}
                >
                  {saved[i] ? "Saved" : "+Vocab"}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
