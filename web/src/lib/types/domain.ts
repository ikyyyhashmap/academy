export type UserRole = 'student' | 'instructor';
export type UnitMode = 'code' | 'ctf' | 'network';
export type Difficulty = 'easy' | 'medium' | 'hard';
export type NodeStatus = 'locked' | 'available' | 'in_progress' | 'done' | 'skipped';
export type CodeLanguage = 'python' | 'cpp' | 'go' | 'bash';
export type Verdict = 'AC' | 'WA' | 'TLE' | 'MLE' | 'RE' | 'CE';

export interface ResourceLink {
  title: string;
  url: string;
  kind: 'doc' | 'rfc' | 'guide' | 'video';
}

export interface RoadmapNode {
  id: string;
  title: string;
  phase?: string;
  summary: string;
  x: number;
  y: number;
  prereqIds: string[];
  unitSlugs: string[];
  resources: ResourceLink[];
  bestPractices: string[];
}

export interface RoadmapEdge {
  id: string;
  source: string;
  target: string;
}

export interface Roadmap {
  slug: string;
  title: string;
  track: string;
  description: string;
  nodes: RoadmapNode[];
  edges: RoadmapEdge[];
}

export interface CodeTestCase {
  id: string;
  name: string;
  input: string;
  expectedOutput: string;
  isHidden?: boolean;
}

export interface CodeSpec {
  languages: CodeLanguage[];
  templates: Record<CodeLanguage, string>;
  constraints: string[];
  timeLimitMs: number;
  memoryLimitMb: number;
  sampleTests: CodeTestCase[];
  hiddenTestCount: number;
  editorialMarkdown?: string;
}

export interface ArtifactRef {
  name: string;
  size: string;
  sha256: string;
  description: string;
  mockContent: string;
}

export interface CheckpointItem {
  id: string;
  prompt: string;
  placeholder: string;
  expectedAnswer: string;
  hint: string;
}

export interface CtfSpec {
  targetHost: string;
  image: string;
  flagPrefix: string;
  expectedFlag: string;
  artifacts: ArtifactRef[];
  hints: string[];
  checkpoints: CheckpointItem[];
  initialTerminalTabs: Array<{
    id: string;
    label: string;
    deviceKind: 'linux-webshell' | 'target-ssh';
    prompt: string;
  }>;
}

export interface TopologyNode {
  id: string;
  label: string;
  kind: 'router' | 'switch' | 'server' | 'pc';
  image: string;
  mgmtIp: string;
  x: number;
  y: number;
  status: 'up' | 'degraded' | 'down';
}

export interface TopologyLink {
  id: string;
  source: string;
  target: string;
  sourceIf: string;
  targetIf: string;
  subnet: string;
  status: 'up' | 'down';
}

export interface NetworkObjective {
  id: string;
  description: string;
  weight: number;
  checkCmd: string;
}

export interface NetworkSpec {
  nodes: TopologyNode[];
  links: TopologyLink[];
  objectives: NetworkObjective[];
  hints: string[];
}

export interface Unit {
  slug: string;
  title: string;
  source: 'course' | 'practice';
  courseName?: string;
  mode: UnitMode;
  category: string;
  difficulty: Difficulty;
  points: number;
  tags: string[];
  markdown: string;
  code?: CodeSpec;
  ctf?: CtfSpec;
  network?: NetworkSpec;
}

export interface Submission {
  id: string;
  unitSlug: string;
  language: CodeLanguage;
  verdict: Verdict;
  runtimeMs: number;
  memoryMb: number;
  passedTests: number;
  totalTests: number;
  timestamp: string;
  stdout: string;
  code: string;
}

export interface LabSession {
  unitSlug: string;
  status: 'stopped' | 'booting' | 'running';
  ttlSeconds: number;
  targetIp: string;
  activeCaptures: Record<string, boolean>;
  fixedIssues: Record<string, boolean>;
  objectiveResults: Record<string, { passed: boolean; output: string }>;
  lastCheckedAt: string | null;
}

export interface ExamTask {
  unitSlug: string;
  points: number;
}

export interface Exam {
  id: string;
  title: string;
  description: string;
  commitSha: string;
  durationMinutes: number;
  remainingSeconds: number;
  started: boolean;
  submitted: boolean;
  score: number | null;
  instructionsMarkdown: string;
  tasks: ExamTask[];
  reportDraft: string;
}

export interface Assignment {
  id: string;
  title: string;
  targetType: 'unit' | 'exam';
  targetSlug: string;
  dueDate: string;
  maxPoints: number;
}

export interface GradebookEntry {
  studentId: string;
  assignmentId: string;
  status: 'graded' | 'in_progress' | 'missing';
  score: number;
  submittedAt: string | null;
  detail: string;
}

export interface StudentRecord {
  id: string;
  name: string;
  handle: string;
}

export interface Classroom {
  id: string;
  name: string;
  term: string;
  inviteCode: string;
  instructorName: string;
  students: StudentRecord[];
  assignments: Assignment[];
  grades: GradebookEntry[];
}

export interface BlogPost {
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

export interface CourseSection {
  id: string;
  title: string;
  kind: 'lesson' | 'lab' | 'checkpoint' | 'assessment';
  unitSlug?: string;
  examId?: string;
  durationMin: number;
}

export interface CourseModule {
  id: string;
  title: string;
  description: string;
  sections: CourseSection[];
}

export interface Course {
  slug: string;
  title: string;
  track: string;
  difficulty: Difficulty;
  summary: string;
  modules: CourseModule[];
}

export interface LeaderboardEntry {
  rank: number;
  id: string;
  name: string;
  handle: string;
  cohort: string;
  solvedCount: number;
  firstBloods: number;
  points: number;
  lastSolve: string;
  isTeam?: boolean;
  members?: string[];
}

export interface ActiveLabMonitorRow {
  id: string;
  studentName: string;
  studentHandle: string;
  unitSlug: string;
  unitTitle: string;
  mode: 'ctf' | 'network';
  workerNode: string;
  memoryMb: number;
  ttlSeconds: number;
  status: 'running' | 'stopped';
}

export interface SyncLogEntry {
  id: string;
  commitSha: string;
  timestamp: string;
  trigger: 'webhook' | 'cli';
  status: 'ok' | 'warning';
  summary: string;
}

export interface UserPreferences {
  editorFontSize: number;
  tabSize: 2 | 4;
  vimMode: boolean;
}
