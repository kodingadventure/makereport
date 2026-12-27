// Where a snippet can go in a Handlebars HTML template without cutting a tag, a
// mustache or a comment in two.

// The scanners return the index after the token that starts at `start`, or -1
// when the token is never closed.

function matchEnd(doc: string, from: number, closer: RegExp): number {
  closer.lastIndex = from;
  return closer.test(doc) ? closer.lastIndex : -1;
}

// A string argument in a mustache, which may hold `}}`.
function stringEnd(doc: string, start: number): number {
  for (let i = start + 1; i < doc.length; i++) {
    if (doc[i] === "\\") i++;
    else if (doc[i] === doc[start]) return i + 1;
  }
  return -1;
}

function mustacheEnd(doc: string, start: number): number {
  // Comments are free text: a quote in one opens no string.
  const comment = /^\{\{~?!(--)?/.exec(doc.slice(start, start + 6));
  if (comment) {
    return matchEnd(doc, start + comment[0].length, comment[1] ? /--~?\}\}/g : /\}\}/g);
  }

  const closer = doc.startsWith("{{{", start) ? "}}}" : "}}";
  let i = start + closer.length;
  while (i !== -1 && i < doc.length) {
    if (doc.startsWith(closer, i)) return i + closer.length;
    i = doc[i] === '"' || doc[i] === "'" ? stringEnd(doc, i) : i + 1;
  }
  return -1;
}

function tagEnd(doc: string, start: number): number {
  let quote = "";
  let i = start + 1;
  while (i !== -1 && i < doc.length) {
    // Mustaches bring their own quotes and `>`, inside a value or not.
    if (doc.startsWith("{{", i)) {
      i = mustacheEnd(doc, i);
      continue;
    }
    const char = doc[i];
    if (quote) {
      if (char === quote) quote = "";
    } else if (char === '"' || char === "'") {
      quote = char;
    } else if (char === ">") {
      return i + 1;
    }
    i++;
  }
  return -1;
}

// Plain text is one token per character.
function tokenEnd(doc: string, start: number): number {
  if (doc.startsWith("{{", start)) return mustacheEnd(doc, start);
  if (doc.startsWith("<!--", start)) return matchEnd(doc, start + 4, /-->/g);
  // `a < b` is text.
  if (doc[start] === "<" && /[a-z/]/i.test(doc.charAt(start + 1))) return tagEnd(doc, start);
  return start + 1;
}

// Returns `pos`, or the end of the token `pos` falls inside of. A token that is
// never closed has no end, so `pos` stays.
export function insertPosition(doc: string, pos: number): number {
  let end = 0;
  while (end !== -1 && end < pos) end = tokenEnd(doc, end);
  return end === -1 ? pos : end;
}
