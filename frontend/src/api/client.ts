import type {
  AnalysisResult,
  DashboardStats,
  QuizQuestion,
  Word,
  UserStats,
  AnalyticsTrend,
  AuditLogResponse,
} from "./types";

const BASE = "/api";

function getToken(): string | null {
  return localStorage.getItem("token");
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE}${path}`, { ...options, headers });

  if (res.status === 204) return undefined as T;

  const data = await res.json();
  if (!res.ok) {
    throw new Error(data?.error ?? data?.detail ?? "Request failed");
  }
  return data as T;
}

// ---- Auth ----
export async function login(email: string, password: string): Promise<void> {
  const { token } = await request<{ token: string }>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
  localStorage.setItem("token", token);
}

export async function register(email: string, password: string): Promise<void> {
  await request("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function logout(): void {
  localStorage.removeItem("token");
}

export function isLoggedIn(): boolean {
  return Boolean(getToken());
}

// ---- Words ----
export const getWords = (): Promise<Word[]> => request("/words");

export const createWord = (w: Omit<Word, "id" | "user_id" | "created_at" | "learned">): Promise<Word> =>
  request("/words", { method: "POST", body: JSON.stringify(w) });

export const updateWord = (id: number, w: Partial<Word>): Promise<Word> =>
  request(`/words/${id}`, { method: "PUT", body: JSON.stringify(w) });

export const deleteWord = (id: number): Promise<void> =>
  request(`/words/${id}`, { method: "DELETE" });

// ---- Reviews ----
export const getDueReviews = (): Promise<Word[]> => request("/review");

export const submitReview = (wordID: number, correct: boolean): Promise<void> =>
  request(`/review/${wordID}`, {
    method: "POST",
    body: JSON.stringify({ correct }),
  });

// ---- Quiz ----
export const getQuiz = (): Promise<QuizQuestion> =>
  request("/quiz", { method: "POST" });

// ---- AI Analysis ----
export const analyzeText = (
  text: string,
  mode: "sentence" | "grammar"
): Promise<AnalysisResult> =>
  request("/analysis", { method: "POST", body: JSON.stringify({ text, mode }) });

export const generateWord = (difficulty: 1 | 2 | 3): Promise<Word> =>
  request("/words/generate", { method: "POST", body: JSON.stringify({ difficulty }) });

// ---- Dashboard ----
export const getDashboard = (): Promise<DashboardStats> => request("/dashboard");

// ---- Analytics ----
export const getUserAnalytics = (): Promise<UserStats> => request("/analytics/user");

export const getAnalyticsTrend = (startDate?: string, endDate?: string): Promise<AnalyticsTrend> => {
  const params = new URLSearchParams();
  if (startDate) params.append("start_date", startDate);
  if (endDate) params.append("end_date", endDate);
  const query = params.toString() ? `?${params.toString()}` : "";
  return request(`/analytics/trend${query}`);
};

export const getAuditLog = (limit?: number, offset?: number): Promise<AuditLogResponse> => {
  const params = new URLSearchParams();
  if (limit) params.append("limit", limit.toString());
  if (offset) params.append("offset", offset.toString());
  const query = params.toString() ? `?${params.toString()}` : "";
  return request(`/audit-log${query}`);
};
