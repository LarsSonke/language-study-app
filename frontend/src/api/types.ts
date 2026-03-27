export interface Word {
  id: number;
  user_id: number;
  german_word: string;
  translation: string;
  example_sentence: string;
  difficulty: 1 | 2 | 3;
  learned: boolean;
  created_at: string;
}

export interface ReviewWord extends Word {}

export interface DashboardStats {
  total_words: number;
  learned_words: number;
  due_reviews: number;
  quiz_success_rate: number;
}

export interface QuizQuestion {
  word_id: number;
  question: string;
  options: { A: string; B: string; C: string };
  answer: "A" | "B" | "C";
}

export interface AnalysisResult {
  input_text: string;
  mode: "sentence" | "grammar";
  result: SentenceResult | GrammarResult;
}

export interface SentenceResult {
  german_sentence: string;
  translation: string;
  word_translation: string;
  notes: string;
}

export interface GrammarResult {
  translation: string;
  explanation: string;
  breakdown: { token: string; translation: string; part_of_speech: string }[];
}

export interface UserStats {
  user_id: number;
  total_words: number;
  learned_words: number;
  due_reviews: number;
  avg_success_rate: number;
  total_quizzes: number;
  streak_days: number;
}

export interface AnalyticsSnapshot {
  id: number;
  date: string;
  total_users: number;
  active_users: number;
  total_words_added: number;
  total_reviews: number;
  avg_success_rate: number;
  total_quizzes: number;
  total_ai_requests: number;
  created_at: string;
}

export interface AnalyticsTrend {
  start_date: string;
  end_date: string;
  data: AnalyticsSnapshot[];
}

export interface AuditLogEntry {
  id: number;
  user_id: number;
  action: string;
  resource_type: string;
  resource_id: number | null;
  changes: string | null;
  ip_address: string;
  user_agent: string | null;
  status_code: number;
  created_at: string;
}

export interface AuditLogResponse {
  limit: number;
  offset: number;
  logs: AuditLogEntry[];
}
