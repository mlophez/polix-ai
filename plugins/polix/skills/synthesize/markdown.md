# Markdown

Practices for text skill writes, in CommonMark and GitHub Flavored Markdown.

## Headings

- One `#` title per file, first line after frontmatter.
- Go down one level at a time: never `#` followed by `###`.
- ATX headings: marks, one space, text; no closing marks, no final punctuation.
- Each heading text unique in file.
- Heading names content in few words: never sentence nor question.

## Blocks

- One blank line before and after heading, list, code block, table or quote.
- Never two blank lines in a row; end file with one newline.
- Break: new paragraph; never two trailing spaces, backslash nor `<br>`.
- Never trailing spaces nor hard tabs.
- Use raw HTML only for what Markdown cannot express.

## Lists

- One bullet marker in whole file, `-` by default.
- Number list only when item order matters.
- Indent nested list under parent item text, same width in whole file.
- Items of one list in same form: all sentences or all fragments, same punctuation.
- Item defining something: name in bold, then colon: `- **Name**: what it is.`

## Code

- Fence code blocks with three backticks, name language: `sh`, `go`, `yaml`, `json`, `text`.
- Never indent block to make it code.
- Inline code for every path, command, flag, identifier, field name, key and literal value.
- Never prose in inline code nor code block.

## Emphasis

- Bold only term, name or field: never whole sentence nor paragraph.
- Italics sparingly: word used as word, or title.
- Write `**` for bold and `_` for italics.

## Links and images

- Link text names target: never "here", "this link" nor bare URL.
- Link file of same repository by relative path.
- Every image: alt text saying what it shows.

## Tables

- Table only to compare items across several attributes; otherwise list.
- Every table: header row; each cell few words.
- Escape `|` inside cell as `\|`.

## Escaping

- Escape characters Markdown would parse in prose: `*`, `_`, `#` at line start, `<` and `[`.
