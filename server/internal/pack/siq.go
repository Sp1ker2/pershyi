package pack

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// ReadSIQ takes the questions out of a SIGame pack (.siq). Only questions made of
// text are taken: pictures and sounds would need the original files on every screen.
func ReadSIQ(file []byte) (Pack, error) {
	z, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return Pack{}, errors.New("це не пакет .siq")
	}
	f, err := z.Open("content.xml")
	if err != nil {
		return Pack{}, errors.New("у пакеті немає content.xml")
	}
	defer f.Close()
	type item struct {
		Type string `xml:"type,attr"`
		Text string `xml:",chardata"`
	}
	var doc struct {
		Rounds []struct {
			Type   string `xml:"type,attr"`
			Themes []struct {
				Name      string `xml:"name,attr"`
				Questions []struct {
					Atoms []item `xml:"scenario>atom"` // version 4
					Param []struct {
						Name  string `xml:"name,attr"`
						Items []item `xml:"item"`
					} `xml:"params>param"` // version 5
					Right []string `xml:"right>answer"`
				} `xml:"questions>question"`
			} `xml:"themes>theme"`
		} `xml:"rounds>round"`
	}
	if err := xml.NewDecoder(io.LimitReader(f, 20<<20)).Decode(&doc); err != nil {
		return Pack{}, errors.New("не вдалося прочитати пакет")
	}
	var p Pack
	for _, round := range doc.Rounds {
		for _, t := range round.Themes {
			theme := Theme{Name: cut(strings.TrimSpace(t.Name), 40)}
			for _, q := range t.Questions {
				items := q.Atoms
				for _, param := range q.Param {
					if param.Name == "question" {
						items = param.Items
					}
				}
				text, ok := []string{}, len(items) > 0 && len(q.Right) > 0
				for _, i := range items {
					if i.Type == "marker" {
						break
					}
					ok = ok && (i.Type == "" || i.Type == "text")
					text = append(text, strings.TrimSpace(i.Text))
				}
				if all := strings.Join(text, " "); ok && strings.TrimSpace(all) != "" && strings.TrimSpace(q.Right[0]) != "" {
					theme.Questions = append(theme.Questions, Question{Text: cut(all, 300), Answers: q.Right})
				}
			}
			switch {
			case round.Type == "final" && len(theme.Questions) > 0:
				theme.Questions = theme.Questions[:1]
				p.Finals = append(p.Finals, theme)
			case len(theme.Questions) >= Rows:
				theme.Questions = theme.Questions[:Rows]
				p.Themes = append(p.Themes, theme)
			case len(theme.Questions) == Rows-1: // packs usually have five prices
				p.Themes = append(p.Themes, theme)
			}
		}
	}
	if len(p.Themes) == 0 {
		return p, errors.New("у пакеті не знайшлося тем із текстовими питаннями")
	}
	return p, nil
}
