# 📦 Archived fork — lzilioli/evernote2md

> **Note:** This is an archived personal fork of [wormi4ok/evernote2md](https://github.com/wormi4ok/evernote2md). The customizations on the `lzilioli-tweaks` branch were never proposed upstream because they're tailored to my personal Obsidian vault conventions, not general improvements. The fork is preserved here as a backup snapshot of the modified version that produced my Evernote → Obsidian import.

## Why this fork exists

I used `evernote2md` to migrate my notes from Evernote into my Obsidian vault around 2023. Out of the box the tool produced markdown that didn't match my vault's conventions, so I made a handful of targeted edits to make the output drop straight into my vault without post-processing.

**Branch:** `lzilioli-tweaks` (forked from upstream `master` at commit `2fd3e572`, December 2023).

### The tweaks (7 commits on top of upstream)

| Commit | Change | Why |
|---|---|---|
| `16ffd3b` | cleaner title handling in `prependTitle` + `uniqueName` | Strip newlines and a leading hyphen from titles before constructing the H1 heading and the on-disk filename. Improved detection of "title already an H1 in content" so we don't re-prepend it. |
| `bd160eb` | escape title with quotes | Notes whose title contains `"` or `[]` broke the YAML frontmatter; added an `escapeDoubleQuotes()` helper. |
| `8eeec7c` | rename `created`/`updated_at` → `createdDate`/`modifiedDate` | Match my Obsidian vault's frontmatter convention exactly so notes don't need any post-processing on import. |
| `02d7d48` | fix title escape | Stop escaping `[` and `]` in titles — they were rendering as literal `\[` `\]`. |
| `388ccdf` | drop underscores in final file name | Replace `_` with space in the final filename so notes look natural in the Obsidian file tree. |
| `afd626c` | remove extra space | Trivial whitespace cleanup. |
| `fc35e62` | smarter title prepending for the comedy notebook | Skip prepending `# Title` when the note already starts with the title text. |

## When and why archived

**Archived: 2026-05-06.**

The migration is done — I'm no longer doing fresh Evernote → Markdown imports, so I don't need to maintain this fork. Archiving it freezes the snapshot, marks it read-only on GitHub, and keeps it out of my active project rotation. The branch is preserved indefinitely; if I ever need to do another import I can unarchive, rebase on upstream, and run again.

---

# Evernote to Markdown converter

[![Build Status](https://github.com/wormi4ok/evernote2md/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/wormi4ok/evernote2md/actions/workflows/ci.yml)
[![Docker Image Size](https://img.shields.io/docker/image-size/wormi4ok/evernote2md)](https://hub.docker.com/r/wormi4ok/evernote2md/)
[![Homebrew](https://repology.org/badge/version-for-repo/homebrew/evernote2md.svg?header=Homebrew)](https://repology.org/project/evernote2md/versions)
[![codecov](https://codecov.io/gh/wormi4ok/evernote2md/branch/master/graph/badge.svg)](https://codecov.io/gh/wormi4ok/evernote2md)
[![Go Report Card](https://goreportcard.com/badge/github.com/wormi4ok/evernote2md)](https://goreportcard.com/report/github.com/wormi4ok/evernote2md)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/wormi4ok/evernote2md)](https://pkg.go.dev/github.com/wormi4ok/evernote2md)

Evernote2md is a CLI tool to convert Evernote notes exported in *.enex format to a directory with markdown files.

Key features:

* Zero dependencies - download and run
* Creates one markdown file per note ( with optional frontmatter e.g. for [Jekyll](https://jekyllrb.com/docs/front-matter/) )
* Converts attachments to files ( two directories will be created: `image` for images and `file` for other attachments
  e.g. pdf files )
* Retains correct links to attachments
* Inserts Evernote tags in notes as text entries with customizable formatting
* Shows highlighted Evernote text
* Sets file created and modified date equal to the note attributes

### Installation

Using [Homebrew](https://brew.sh) package manager:

```
brew install evernote2md
```

Manually:

[Download the latest release](https://github.com/wormi4ok/evernote2md/releases/latest) for your OS.

> ##### Note for macOS users!
> Please, check this [wiki](https://github.com/wormi4ok/evernote2md/wiki/macOS-FAQ) page if you have problems running the tool.

### How to use

```
evernote2md (flags) [input] [outputDir]
```

`input` can be a file, a directory with exported files, or a glob pattern (like `exports/My*.enex`, for example).

If `outputDir` is not specified, `./notes` is used.

An option `--tagTemplate` allows to change the way tags are formatted.
See [wiki article](https://github.com/wormi4ok/evernote2md/wiki/Custom-tag-template) for more information.

Flag `--help` shows all available options.

To put exported notes in folders or structure in another custom way I recommend trying [mdmv](https://github.com/wormi4ok/mdmv) - Move Markdown files tool.

#### With Docker

```
docker run -t --rm -v "$PWD":/tmp -w /tmp wormi4ok/evernote2md:latest (flags) [input] [outputDir]
```

### How to export notes from Evernote

Here is a link to an article in Evernote Help Center:

[How to back up (export) and restore (import) notes and notebooks](https://help.evernote.com/hc/en-us/articles/209005557-Export-notes)

Newer versions of the Evernote App do not allow selecting more than 50 notes at a time.
Consider [exporting entire Notebook](https://github.com/wormi4ok/evernote2md/wiki/Export-a-notebook) instead.

-----
Made with ❤ using IDE from JetBrains.

[![JetBrains](.github/powered_by.svg)](https://www.jetbrains.com/?from=evernote2md)
