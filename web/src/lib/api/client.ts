export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json'
    },
    body: body !== undefined ? JSON.stringify(body) : undefined
  });

  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }

  if (!res.ok) {
    const msg =
      typeof data === 'object' && data !== null && 'error' in data
        ? String((data as { error: unknown }).error)
        : `HTTP ${res.status}`;
    throw new ApiError(res.status, msg);
  }

  return data as T;
}

export function apiGet<T>(path: string): Promise<T> {
  return request<T>('GET', path);
}

export function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return request<T>('POST', path, body);
}

export function apiPut<T>(path: string, body?: unknown): Promise<T> {
  return request<T>('PUT', path, body);
}

export interface ApiUser {
  id: string;
  handle: string;
  email: string;
  displayName: string;
  role: 'student' | 'instructor' | 'admin';
}

export interface ApiRoadmap {
  slug: string;
  title: string;
  track: string;
  description: string;
  commitSha: string;
  spec: {
    nodes?: Array<{
      id: string;
      title: string;
      phase?: string;
      summary?: string;
      prereq_ids?: string[];
      prereqIds?: string[];
      unit_slugs?: string[];
      unitSlugs?: string[];
      best_practices?: string[];
      bestPractices?: string[];
      resources?: Array<{ title: string; url: string; kind?: string }>;
    }>;
  };
}

export interface ApiUnit {
  slug: string;
  title: string;
  source: 'course' | 'practice';
  courseName: string;
  mode: 'code' | 'ctf' | 'network';
  category: string;
  difficulty: 'easy' | 'medium' | 'hard';
  points: number;
  tags: string[];
  markdown: string;
  spec?: {
    timeLimitMs?: number;
    memoryLimitMb?: number;
    hiddenTestCount?: number;
    templates?: Record<string, string>;
    tests?: Array<{ name?: string; input: string; expectedOutput: string; isHidden?: boolean }>;
  };
  commitSha: string;
}

export interface ApiExam {
  id: string;
  title: string;
  description: string;
  durationMinutes: number;
  pinCommitSha: boolean;
  instructionsMarkdown: string;
  tasks: Array<{ unit_slug?: string; unitSlug?: string; points: number }>;
  commitSha: string;
}

export interface ApiBlogPost {
  slug: string;
  title: string;
  kind: 'article' | 'guide' | 'writeup';
  author: string;
  publishedAt: string;
  readMinutes: number;
  tags: string[];
  linkedUnitSlug?: string;
  summary: string;
  markdown: string;
}

export interface ApiClassroomSummary {
  id: string;
  name: string;
  term: string;
  inviteCode: string;
  instructorId: string;
}

export interface ApiClassroomDetails {
  id: string;
  name: string;
  term: string;
  inviteCode: string;
  instructorId: string;
  students: Array<{ id: string; name: string; handle: string }>;
  assignments: Array<{
    id: string;
    title: string;
    targetType: 'unit' | 'exam';
    targetSlug: string;
    dueDate: string;
    maxPoints: number;
  }>;
  grades: Array<{
    studentId: string;
    assignmentId: string;
    status: 'graded' | 'in_progress' | 'missing';
    score: number;
    submittedAt: string | null;
    detail: string;
  }>;
}

export interface ApiSyncRun {
  id: number;
  commitSha: string;
  trigger: 'webhook' | 'cli';
  status: 'ok' | 'warning';
  summary: string;
  timestamp: string;
}

export interface ApiSolve {
  unitSlug: string;
  pointsEarned: number;
  detail: string;
  solvedAt: string;
}
