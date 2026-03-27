import { useEffect, useState } from "react";
import { getAnalyticsTrend } from "../api/client";
import type { AnalyticsTrend, AnalyticsSnapshot } from "../api/types";

export default function AdminAnalyticsPage() {
  const [trend, setTrend] = useState<AnalyticsTrend | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [startDate, setStartDate] = useState(() => {
    const date = new Date();
    date.setDate(date.getDate() - 7);
    return date.toISOString().split("T")[0];
  });
  const [endDate, setEndDate] = useState(new Date().toISOString().split("T")[0]);

  useEffect(() => {
    fetchTrend();
  }, [startDate, endDate]);

  async function fetchTrend() {
    setLoading(true);
    try {
      const data = await getAnalyticsTrend(startDate, endDate);
      setTrend(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load analytics");
    } finally {
      setLoading(false);
    }
  }

  if (loading) return <p className="loading">Loading analytics…</p>;
  if (error) return <p className="error">{error}</p>;
  if (!trend || trend.data.length === 0)
    return <p>No analytics data available</p>;

  const maxUsers = Math.max(...trend.data.map((s) => s.total_users), 1);
  const maxActive = Math.max(...trend.data.map((s) => s.active_users), 1);
  const maxReviews = Math.max(...trend.data.map((s) => s.total_reviews), 1);

  const avgSuccessRate =
    trend.data.length > 0
      ? trend.data.reduce((sum, s) => sum + s.avg_success_rate, 0) / trend.data.length
      : 0;

  return (
    <div className="page">
      <h1>Platform Analytics</h1>

      <div className="filter-section">
        <label>
          Start Date:
          <input
            type="date"
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
          />
        </label>
        <label>
          End Date:
          <input
            type="date"
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
          />
        </label>
      </div>

      <div className="summary-cards">
        <div className="summary-card">
          <div className="summary-label">Total Users</div>
          <div className="summary-value">
            {Math.max(...trend.data.map((s) => s.total_users))}
          </div>
        </div>
        <div className="summary-card">
          <div className="summary-label">Avg Active Users/Day</div>
          <div className="summary-value">
            {(
              trend.data.reduce((sum, s) => sum + s.active_users, 0) /
              trend.data.length
            ).toFixed(0)}
          </div>
        </div>
        <div className="summary-card">
          <div className="summary-label">Total Words Added</div>
          <div className="summary-value">
            {trend.data.reduce((sum, s) => sum + s.total_words_added, 0)}
          </div>
        </div>
        <div className="summary-card">
          <div className="summary-label">Avg Success Rate</div>
          <div className="summary-value">{avgSuccessRate.toFixed(1)}%</div>
        </div>
        <div className="summary-card">
          <div className="summary-label">Total AI Requests</div>
          <div className="summary-value">
            {trend.data.reduce((sum, s) => sum + s.total_ai_requests, 0)}
          </div>
        </div>
      </div>

      <div className="chart-section">
        <div className="chart">
          <h3>Total Users Trend</h3>
          <div className="bar-chart">
            {trend.data.map((snapshot) => (
              <div
                key={snapshot.date}
                className="chart-bar-container"
                title={`${snapshot.date}: ${snapshot.total_users} users`}
              >
                <div
                  className="chart-bar"
                  style={{
                    height: `${(snapshot.total_users / maxUsers) * 150}px`,
                  }}
                />
                <div className="chart-label">{snapshot.date.slice(5)}</div>
              </div>
            ))}
          </div>
        </div>

        <div className="chart">
          <h3>Active Users/Day</h3>
          <div className="bar-chart">
            {trend.data.map((snapshot) => (
              <div
                key={snapshot.date}
                className="chart-bar-container"
                title={`${snapshot.date}: ${snapshot.active_users} active users`}
              >
                <div
                  className="chart-bar active"
                  style={{
                    height: `${(snapshot.active_users / maxActive) * 150}px`,
                  }}
                />
                <div className="chart-label">{snapshot.date.slice(5)}</div>
              </div>
            ))}
          </div>
        </div>

        <div className="chart">
          <h3>Reviews/Day</h3>
          <div className="bar-chart">
            {trend.data.map((snapshot) => (
              <div
                key={snapshot.date}
                className="chart-bar-container"
                title={`${snapshot.date}: ${snapshot.total_reviews} reviews`}
              >
                <div
                  className="chart-bar reviews"
                  style={{
                    height: `${(snapshot.total_reviews / maxReviews) * 150}px`,
                  }}
                />
                <div className="chart-label">{snapshot.date.slice(5)}</div>
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className="data-table">
        <h3>Daily Breakdown</h3>
        <table>
          <thead>
            <tr>
              <th>Date</th>
              <th>Total Users</th>
              <th>Active</th>
              <th>Words Added</th>
              <th>Reviews</th>
              <th>Success Rate</th>
              <th>Quizzes</th>
              <th>AI Requests</th>
            </tr>
          </thead>
          <tbody>
            {trend.data.map((snapshot) => (
              <tr key={snapshot.date}>
                <td>{snapshot.date}</td>
                <td>{snapshot.total_users}</td>
                <td>{snapshot.active_users}</td>
                <td>{snapshot.total_words_added}</td>
                <td>{snapshot.total_reviews}</td>
                <td>{snapshot.avg_success_rate.toFixed(1)}%</td>
                <td>{snapshot.total_quizzes}</td>
                <td>{snapshot.total_ai_requests}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <style>{`
        .filter-section {
          display: flex;
          gap: 20px;
          margin-bottom: 20px;
          padding: 15px;
          background: #f9f9f9;
          border-radius: 8px;
        }

        .filter-section label {
          display: flex;
          flex-direction: column;
          gap: 5px;
          font-weight: 500;
        }

        .filter-section input {
          padding: 8px;
          border: 1px solid #ddd;
          border-radius: 4px;
          font-size: 1rem;
        }

        .summary-cards {
          display: grid;
          grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
          gap: 15px;
          margin-bottom: 30px;
        }

        .summary-card {
          background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
          color: white;
          padding: 20px;
          border-radius: 8px;
          box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }

        .summary-label {
          font-size: 0.9rem;
          opacity: 0.9;
          margin-bottom: 10px;
        }

        .summary-value {
          font-size: 2rem;
          font-weight: bold;
        }

        .chart-section {
          display: grid;
          grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
          gap: 20px;
          margin-bottom: 30px;
        }

        .chart {
          background: white;
          padding: 20px;
          border-radius: 8px;
          box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }

        .chart h3 {
          margin-top: 0;
          margin-bottom: 15px;
          font-size: 1.1rem;
          color: #333;
        }

        .bar-chart {
          display: flex;
          align-items: flex-end;
          justify-content: space-around;
          height: 200px;
          gap: 4px;
        }

        .chart-bar-container {
          display: flex;
          flex-direction: column;
          align-items: center;
          gap: 8px;
          flex: 1;
        }

        .chart-bar {
          width: 100%;
          background: #667eea;
          border-radius: 4px 4px 0 0;
          transition: background 0.3s;
          cursor: pointer;
        }

        .chart-bar:hover {
          background: #5568d3;
          opacity: 0.8;
        }

        .chart-bar.active {
          background: #4caf50;
        }

        .chart-bar.active:hover {
          background: #45a049;
        }

        .chart-bar.reviews {
          background: #ff9800;
        }

        .chart-bar.reviews:hover {
          background: #e68900;
        }

        .chart-label {
          font-size: 0.75rem;
          color: #666;
          text-align: center;
        }

        .data-table {
          background: white;
          padding: 20px;
          border-radius: 8px;
          box-shadow: 0 2px 4px rgba(0,0,0,0.1);
          overflow-x: auto;
        }

        .data-table h3 {
          margin-top: 0;
          margin-bottom: 15px;
        }

        table {
          width: 100%;
          border-collapse: collapse;
          font-size: 0.9rem;
        }

        th {
          background: #f5f5f5;
          padding: 12px;
          text-align: left;
          font-weight: 600;
          border-bottom: 2px solid #ddd;
        }

        td {
          padding: 10px 12px;
          border-bottom: 1px solid #eee;
        }

        tr:hover {
          background: #f9f9f9;
        }
      `}</style>
    </div>
  );
}
