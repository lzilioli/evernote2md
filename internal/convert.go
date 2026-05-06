package internal

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/wormi4ok/evernote2md/encoding/enex"
	"github.com/wormi4ok/evernote2md/encoding/markdown"
)

// title: "{{trim .Title}}"
const FrontMatterTemplate = `---
createdDate: '{{.CTime}}'
modifiedDate: '{{.MTime}}'
{{- if .TagList }}
tags: [ {{ .TagList }} ]
{{- end -}}
{{- with .Attributes -}}
{{- if .SourceUrl }}
url: {{ trim .SourceUrl -}}
{{- end -}}
{{- if .Latitude }}
latitude: {{ .Latitude -}}
{{- end -}}
{{- if .Longitude }}
longitude: {{ .Longitude -}}
{{- end -}}
{{- if .Altitude }}
altitude: {{ .Altitude -}}
{{- end -}}
{{- if .Source }}
source: {{ trim .Source -}}
{{- end }}
{{- end }}
---
`

// Converter holds configuration options to control conversion
type Converter struct {
	TagTemplate         string
	EnableHighlights    bool
	EnableFrontMatter   bool
	FrontMatterTemplate string

	// err holds an error during conversion
	// Every conversion step should check this field and skip execution if it is not empty
	err error
}

// NewConverter creates a Converter with valid tagTemplate
func NewConverter(tagTemplate string, enableFrontMatter bool, enableHighlights bool) (*Converter, error) {
	if tagTemplate == "" {
		tagTemplate = DefaultTagTemplate
	}

	if strings.Count(tagTemplate, tagToken) != 1 {
		return nil, errors.New("tag format should contain exactly one {{tag}} template variable")
	}

	return &Converter{TagTemplate: tagTemplate, EnableFrontMatter: enableFrontMatter, FrontMatterTemplate: FrontMatterTemplate, EnableHighlights: enableHighlights}, nil
}

// Convert an Evernote file to markdown
func (c *Converter) Convert(note *enex.Note) (*markdown.Note, error) {
	md := new(markdown.Note)
	md.Media = map[string]markdown.Resource{}

	c.mapResources(note, md)
	c.normalizeHTML(note, md, NewReplacerMedia(md.Media), &Code{}, &ExtraDiv{}, &TextFormatter{}, &EmptyAnchor{}, &NormalizeTodo{})
	c.toMarkdown(note, md)
	c.prependTags(note, md)
	c.prependTitle(note, md)
	c.trimSpaces(note, md)
	c.addDates(note, md)
	if c.EnableFrontMatter {
		c.addFrontMatter(note, md)
	}

	return md, c.err
}

func (c *Converter) mapResources(note *enex.Note, md *markdown.Note) {
	names := map[string]int{}
	r := note.Resources
	for i := range r {
		p, err := io.ReadAll(decoder(r[i].Data))
		if c.err = err; err != nil {
			return
		}

		rType := markdown.File
		if isImage(r[i].Mime) {
			rType = markdown.Image
		}
		name, ext := name(r[i])

		// Ensure the name is unique
		if cnt, exist := names[name+ext]; exist {
			names[name+ext] = cnt + 1
			name = fmt.Sprintf("%s-%d", name, cnt)
		} else {
			names[name+ext] = 1
		}

		mdr := markdown.Resource{
			Name:    name + ext,
			Type:    rType,
			Content: p,
		}

		if r[i].ID != "" {
			md.Media[r[i].ID] = mdr
		} else {
			md.Media[strconv.Itoa(i)] = mdr
		}
	}
}

func (c *Converter) prependTitle(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	cleanTitle := note.Title
	cleanTitle = strings.Replace(cleanTitle, "_", " ", -1)
	cleanTitle = strings.Replace(cleanTitle, "\n", "", -1)
	// Strip the hyphen from the beginning if it exists
	cleanTitle = strings.TrimPrefix(cleanTitle, "-")
	cleanTitle = strings.TrimSpace(cleanTitle)

	// Construct the title as it would appear in an H1 heading in Markdown
	titleAsH1 := fmt.Sprintf("# %s\n\n", cleanTitle)

	// Convert md.Content to a string for comparison
	contentStr := strings.TrimSpace(string(md.Content))+"\n"

	// TODO check for Untitled in name, and derive from content instead
	fmt.Println("Note title:", cleanTitle)
	if len(contentStr) > 100 {
		fmt.Println("Current md.Content as a string:", contentStr[:100])
	} else {
		fmt.Println("Current md.Content as a string:", contentStr)
	}

	// Check if the title formatted as an H1 is already in md.Content
	if (strings.Contains(contentStr, titleAsH1)) {
		fmt.Println("title as header already extant, doing nothing")
		md.Content = []byte(contentStr)
	} else if !strings.Contains(contentStr, cleanTitle) {
		fmt.Println("title not a substring")
		// If the title as an H1 is not found in the content, prepend it
		md.Content = append([]byte(titleAsH1), contentStr...)
	} else {
		// Check if the content matches the title exactly
		if strings.HasPrefix(contentStr, cleanTitle+"\n") {
			fmt.Println("content starts with title (with newline)")
			// If the content matches the title exactly, make it an h1
			md.Content = append([]byte("# "), contentStr...)
		} else {
			fmt.Println("appending title cuz nothing else was true")
			md.Content = append([]byte(titleAsH1), contentStr...)
			// If the content does not match the title exactly, do nothing
			// fmt.Println("Content does not match the title exactly. No changes made.")
		}
	}
	// If the title as an H1 is found, do nothing
}


func (c *Converter) toMarkdown(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}
	var b bytes.Buffer
	err := markdown.Convert(&b, bytes.NewReader(note.Content), c.EnableHighlights)
	if c.err = err; err != nil {
		return
	}

	md.Content = b.Bytes()
}

func (c *Converter) trimSpaces(_ *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	md.Content = regexp.MustCompile(`\n{3,}`).ReplaceAllLiteral(md.Content, []byte("\n\n"))
	md.Content = append(bytes.TrimRight(md.Content, "\n"), '\n')
}

func (c *Converter) addDates(note *enex.Note, md *markdown.Note) {
	if c.err != nil {
		return
	}

	md.CTime = convertEvernoteDate(note.Created)
	md.MTime = convertEvernoteDate(note.Updated)
}

const dateFrontMatterFormat = "2006-01-02 15:04:05 -0700"

func (c *Converter) addFrontMatter(note *enex.Note, md *markdown.Note) {
	data := struct {
		CTime      string
		MTime      string
		Title      string
		Attributes enex.NoteAttributes
		TagList    string
	}{
		md.CTime.Format(dateFrontMatterFormat),
		md.MTime.Format(dateFrontMatterFormat),
		escapeDoubleQuotes(strings.TrimSpace(note.Title)),
		note.Attributes,
		c.tagList(note, "'{{tag}}'", ", ", false),
	}
	tmpl, err := template.New("frontMatter").Funcs(template.FuncMap{
		"trim": func(text string) string {
			return strings.TrimSpace(text)
		},
		"escapeDoubleQuotes": func(text string) string { // Define the function in the FuncMap
			return escapeDoubleQuotes(text)
		},
	}).Parse(c.FrontMatterTemplate)
	if err != nil {
		panic(err)
	}
	var b bytes.Buffer
	err = tmpl.Execute(&b, data)
	if err != nil {
		panic(err)
	}
	md.Content = append(b.Bytes(), md.Content...)
}

// Helper function to escape double quotes
func escapeDoubleQuotes(text string) string {
	text = strings.Replace(text, `"`, `\"`, -1)
	return text
}

const evernoteDateFormat = "20060102T150405Z"

// 20180109T173725Z -> 2018-01-09T17:37:25Z
func convertEvernoteDate(evernoteDate string) time.Time {
	converted, err := time.Parse(evernoteDateFormat, evernoteDate)
	if err != nil {
		log.Printf("[DEBUG] Could not convert time /%s: %s, using today instead", evernoteDate, err.Error())
		converted = time.Now()
	}

	return converted
}
