import { marked } from 'marked';
import katex from 'katex';

const ALLOWED_ELEMENTS = [
  'p',
  'div',
  'span',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'ul',
  'ol',
  'li',
  'blockquote',
  'pre',
  'code',
  'strong',
  'em',
  'b',
  'i',
  'a',
  'table',
  'thead',
  'tbody',
  'tr',
  'th',
  'td',
  'hr',
  'br',
  'kbd',
  'details',
  'summary',
  'math',
  'semantics',
  'mrow',
  'mi',
  'mn',
  'mo',
  'ms',
  'mspace',
  'msup',
  'msub',
  'msubsup',
  'mfrac',
  'msqrt',
  'mroot',
  'mover',
  'munder',
  'munderover',
  'mtable',
  'mtr',
  'mtd',
  'mtext',
  'annotation'
];

const ALLOWED_ATTRIBUTES = [
  'class',
  'href',
  'title',
  'target',
  'rel',
  'xmlns',
  'display',
  'mathvariant',
  'encoding',
  'open'
];

let domPurifyPromise: Promise<typeof import('dompurify').default> | null = null;

function loadDOMPurify() {
  domPurifyPromise ??= import('dompurify').then((mod) => mod.default);
  return domPurifyPromise;
}

/**
 * Safely insert untrusted HTML using native Element.prototype.setHTML where available,
 * with a code-split DOMPurify fallback matching native Sanitizer behavior.
 */
export async function safeSetHTML(el: HTMLElement, html: string): Promise<void> {
  const withSanitizer = el as HTMLElement & {
    setHTML?: (
      input: string,
      options?: { sanitizer?: { elements: string[]; attributes: string[] } }
    ) => void;
  };

  if ('setHTML' in Element.prototype && typeof withSanitizer.setHTML === 'function') {
    withSanitizer.setHTML(html, {
      sanitizer: {
        elements: ALLOWED_ELEMENTS,
        attributes: ALLOWED_ATTRIBUTES
      }
    });
    return;
  }

  const DOMPurify = await loadDOMPurify();
  el.innerHTML = DOMPurify.sanitize(html, {
    ALLOWED_TAGS: [...ALLOWED_ELEMENTS, '#text'],
    ALLOWED_ATTR: ALLOWED_ATTRIBUTES,
    ALLOW_ARIA_ATTR: false,
    ALLOW_DATA_ATTR: false,
    KEEP_CONTENT: false
  });
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function mapShikiColorToClass(color?: string): string {
  if (!color) return 'tok-op';
  switch (color.toUpperCase()) {
    case '#FF7B72':
    case '#F97583':
      return 'tok-kw';
    case '#A5D6FF':
    case '#9ECBFF':
      return 'tok-str';
    case '#79C0FF':
      return 'tok-num';
    case '#8B949E':
    case '#6A737D':
      return 'tok-com';
    case '#D2A8FF':
    case '#B392F0':
      return 'tok-fn';
    case '#FFA657':
    case '#FFAB70':
      return 'tok-typ';
    default:
      return 'tok-op';
  }
}

let highlighterPromise: Promise<import('shiki/core').HighlighterCore> | null = null;

async function getShikiHighlighter() {
  highlighterPromise ??= (async () => {
    const [{ createHighlighterCore }, { createJavaScriptRegexEngine }, githubDark] = await Promise.all([
      import('shiki/core'),
      import('shiki/engine/javascript'),
      import('@shikijs/themes/github-dark')
    ]);
    return createHighlighterCore({
      themes: [githubDark.default],
      langs: [],
      engine: createJavaScriptRegexEngine()
    });
  })();
  return highlighterPromise;
}

const LANG_LOADERS: Record<string, () => Promise<unknown>> = {
  python: () => import('@shikijs/langs/python'),
  py: () => import('@shikijs/langs/python'),
  bash: () => import('@shikijs/langs/bash'),
  sh: () => import('@shikijs/langs/bash'),
  shell: () => import('@shikijs/langs/bash'),
  cpp: () => import('@shikijs/langs/cpp'),
  'c++': () => import('@shikijs/langs/cpp'),
  c: () => import('@shikijs/langs/cpp'),
  go: () => import('@shikijs/langs/go'),
  yaml: () => import('@shikijs/langs/yaml'),
  yml: () => import('@shikijs/langs/yaml'),
  json: () => import('@shikijs/langs/json'),
  sql: () => import('@shikijs/langs/sql')
};

const CANONICAL_LANG: Record<string, string> = {
  py: 'python',
  sh: 'bash',
  shell: 'bash',
  'c++': 'cpp',
  c: 'cpp',
  yml: 'yaml'
};

async function highlightCodeBlock(code: string, lang: string): Promise<string> {
  const cleanLang = lang.trim().toLowerCase();
  const loader = LANG_LOADERS[cleanLang];
  if (!cleanLang || !loader) {
    return `<pre class="shiki-code"><code>${escapeHtml(code)}</code></pre>`;
  }

  try {
    const hl = await getShikiHighlighter();
    const canonical = CANONICAL_LANG[cleanLang] ?? cleanLang;
    if (!hl.getLoadedLanguages().includes(canonical)) {
      const mod = (await loader()) as { default: Parameters<typeof hl.loadLanguage>[0] };
      await hl.loadLanguage(mod.default);
    }
    const result = hl.codeToTokens(code, {
      lang: canonical,
      theme: 'github-dark'
    });
    const lines = result.tokens
      .map((line) =>
        line
          .map((tok) => {
            const cls = mapShikiColorToClass(tok.color);
            return `<span class="${cls}">${escapeHtml(tok.content)}</span>`;
          })
          .join('')
      )
      .join('\n');
    return `<pre class="shiki-code"><code>${lines}</code></pre>`;
  } catch {
    return `<pre class="shiki-code"><code>${escapeHtml(code)}</code></pre>`;
  }
}

function renderMathExpressions(md: string): string {
  // Replace display math $$...$$ first, then inline $...$
  const withDisplay = md.replace(/\$\$([\s\S]+?)\$\$/g, (_, expr: string) => {
    try {
      return katex.renderToString(expr.trim(), {
        displayMode: true,
        output: 'mathml',
        throwOnError: false
      });
    } catch {
      return escapeHtml(expr);
    }
  });

  return withDisplay.replace(/(?<!\$)\$(?!\$)([^$\n]+?)\$(?!\$)/g, (_, expr: string) => {
    try {
      return katex.renderToString(expr.trim(), {
        displayMode: false,
        output: 'mathml',
        throwOnError: false
      });
    } catch {
      return escapeHtml(expr);
    }
  });
}

/**
 * Render Markdown + MathML + lazy Shiki syntax classes (no inline styles) for safeSetHTML.
 */
export async function renderLessonMarkdown(markdown: string): Promise<string> {
  const codePlaceholders = new Map<string, string>();
  let idx = 0;

  // Extract fenced blocks before KaTeX so `$var` inside bash/python is never treated as math.
  const withoutCode = markdown.replace(/```([a-zA-Z0-9+-]*)\n([\s\S]*?)```/g, (_, lang: string, body: string) => {
    const key = `@@CODE_BLOCK_${idx++}@@`;
    codePlaceholders.set(key, JSON.stringify({ lang: lang || 'text', body: body.replace(/\n$/, '') }));
    return key;
  });

  const withMath = renderMathExpressions(withoutCode);
  let html = await marked.parse(withMath, { gfm: true, breaks: false });

  for (const [key, payload] of codePlaceholders.entries()) {
    const { lang, body } = JSON.parse(payload) as { lang: string; body: string };
    const highlighted = await highlightCodeBlock(body, lang);
    html = html.replace(`<p>${key}</p>`, highlighted).replace(key, highlighted);
  }

  return html;
}
