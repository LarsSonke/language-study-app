import { useEffect, useState } from "react";
import { getUserAnalytics, getAuditLog } from "../api/client";
import type { UserStats, AuditLogEntry } from "../api/types";

export default function AnalyticsPage() {
  const [stats, setStats] = useState<UserStats | null>(null);
  const [logs, setLogs] = useState<AuditLogEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    fetchAnalytics();
  }, []);

  async function fetchAnalytics() {
    try {
      const [statsData, auditData] = await Promise.all([
        getUserAnalytics(),
        getAuditLog(20, 0),
      ]);
      setStats(statsData);
      setLogs(auditData.logs);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load analytics");
    } finally {
      setLoading(false);
    }
  }

  if (loading) return <p className="loading">Loading analytics…</p>;
  if (error) return <p className="error">{error}</p>;
  if (!stats) return null;

  const learnProgress =
    stats.total_words > 0
      ? Math.round((stats.learned_words / stats.total_words) * 100)
      : 0;

  const actionLabels: Record<string, string> = {
    login: "🔐 Login",
    logout: "🚪 Logout",
    register: "📝 Register",
    create_word: "➕ Created word",
    update_word: "✏️ Updated word",
    delete_word: "🗑️ Deleted word",
    review_word: "📚 Reviewed word",
    generate_quiz: "❓ Generated quiz",
    analyze_text: "🔍 Analyzed text",
    view_dashboard: "📊 Viewed dashboard",
    view_words: "👁️ Viewed words",
    view_analytics: "📈 Viewed analytics",
  };

  return (
    <div className="page">
      <h1>Learning Analytics</h1>

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.total_words}</div>
          <div className="stat-label">Total Words</div>
        </div>
        <div className="stat-card highlight">
          <div className="stat-value">{stats.learned_words}</div>
          <div className="stat-label">Words Learned</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{learnProgress}%</div>
          <div className="stat-label">Progress</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.due_reviews}</div>
          <div className="stat-label">Due for Review</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.avg_success_rate.toFixed(1)}%</div>
          <div className="stat-label">Success Rate</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.total_quizzes}</div>
          <div className="stat-label">Quizzes Completed</div>
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.streak_days}</div>
          <div className="stat-label">Current Streak (days)</div>
        </div>
      </div>

      <div className="card">
        <h2>Recent Activity</h2>
        {logs.length === 0 ? (
          <p>No recent activity</p>
        ) : (
          <div className="audit-list">
            {logs.map((log) => (
              <div key={log.id} className="audit-entry">
                <div className="audit-action">
                  {actionLabels[log.action] || log.action}
                </div>
                <div className="audit-details">
                  <div className="audit-time">
                    {new Date(log.created_at).toLocaleString()}
                  </div>
                  {log.resource_type && (
                    <div className="audit-resource">{log.resource_type}</div>
                  )}
                  {log.ip_address && (
                    <div className="audit-ip">{log.ip_address}</div>
                  )}
                </div>
                <div className={`audit-status ${log.status_code >= 400 ? "error" : "success"}`}>
                  {log.status_code}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <style>{`
        .audit-list {
          border-top: 1px solid #eee;
        }

        .audit-entry {
          display: flex;
          align-items: center;
          justify-content: space-between;
          padding: 12px 0;
          border-bottom: 1px solid #f0f0f0;
          font-size: 0.9rem;
        }

        .audit-entry:last-child {
          border-bottom: none;
        }

        .audit-action {
          flex: 2;
          font-weight: 500;
        }

        .audit-details {
          flex: 3;
          display: flex;
          gap: 12px;
          align-items: center;
          font-size: 0.8rem;
          color: #666;
        }

        .audit-time {
          flex: 1;
          white-space: nowrap;
        }

        .audit-resource {
          background: #f0f0f0;
          padding: 2px 8px;
          border-radius: 3px;
          font-size: 0.75rem;
        }

        .audit-ip {
          color: #999;
          font-family: monospace;
        }

        .audit-status {
          text-align: right;
          font-weight: 600;
          padding: 4px 8px;
          border-radius: 4px;
        }

        .audit-status.success {
          color: #4caf50;
          background: #e8f5e9;
        }

        .audit-status.error {
          color: #f44336;
          background: #ffebee;
        }
      `}</style>
    </div>
  );
}
