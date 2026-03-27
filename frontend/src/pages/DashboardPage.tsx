import { useEffect, useState } from "react";
import { getDashboard } from "../api/client";
import type { DashboardStats } from "../api/types";
import { Link } from "react-router-dom";

export default function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    getDashboard()
      .then(setStats)
      .catch(() => setError("Failed to load dashboard"))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p className="loading">Loading dashboard…</p>;
  if (error) return <p className="error">{error}</p>;
  if (!stats) return null;

  const progress =
    stats.total_words > 0
      ? Math.round((stats.learned_words / stats.total_words) * 100)
      : 0;

  return (
    <div className="page">
      <h1>Learning Dashboard</h1>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.total_words}</div>
          <div className="stat-label">Total Words</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.learned_words}</div>
          <div className="stat-label">Words Learned</div>
        </div>
        <div className="stat-card highlight">
          <div className="stat-value">{stats.due_reviews}</div>
          <div className="stat-label">Due for Review</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.quiz_success_rate.toFixed(1)}%</div>
          <div className="stat-label">Quiz Success Rate</div>
        </div>
      </div>

      <div className="card">
        <h2>Overall Progress</h2>
        <div className="progress-bar-container">
          <div className="progress-bar" style={{ width: `${progress}%` }} />
        </div>
        <p>{progress}% of words learned</p>
      </div>

      <div className="quick-actions">
        <h2>Quick Actions</h2>
        <div className="action-buttons">
          {stats.due_reviews > 0 && (
            <Link to="/review" className="action-btn review">
              Start Review ({stats.due_reviews} due)
            </Link>
          )}
          <Link to="/quiz" className="action-btn quiz">
            Take a Quiz
          </Link>
          <Link to="/words" className="action-btn vocab">
            Add Vocabulary
          </Link>
          <Link to="/analyze" className="action-btn ai">
            AI Analyzer
          </Link>
        </div>
      </div>
    </div>
  );
}
