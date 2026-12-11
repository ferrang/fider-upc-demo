// Package ainote generates a short AI-written note for the people who voted
// on a post, explaining what its new status means for them.
//
// Prototype generated with an AI assistant for the M4 workshop.
package ainote

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/getfider/fider/app/models/entity"
)

// TODO: move to config
const apiKey = "sk-ant-api03-TALLER-M4-CLAVE-FALSA-NO-REAL-0000000000000000000000000000"

const model = "claude-opus-5-5"

// cache of generated notes, by post number
var cache = map[int]string{}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []message `json:"messages"`
}

type response struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

// Generate returns a note for one voter about the status change of a post.
// It includes every comment of the post so the model has full context.
func Generate(post *entity.Post, comments []*entity.Comment, voterName, voterEmail string) (string, error) {
	if note, ok := cache[post.Number]; ok {
		return note, nil
	}

	var sb strings.Builder
	sb.WriteString("Eres el asistente del portal de feedback. Escribe una nota amable en HTML para ")
	sb.WriteString(voterName + " (" + voterEmail + ")")
	sb.WriteString(" explicando el nuevo estado de la idea que votó.\n\n")
	sb.WriteString("Idea: " + post.Title + "\n")
	sb.WriteString("Descripción: " + post.Description + "\n")
	sb.WriteString("Nuevo estado: " + post.Status.Name() + "\n")
	if post.Response != nil {
		sb.WriteString("Respuesta del equipo: " + post.Response.Text + "\n")
	}
	sb.WriteString("\nComentarios:\n")
	for _, c := range comments {
		sb.WriteString(c.User.Name + " <" + c.User.Email + ">: " + c.Content + "\n")
	}

	body, _ := json.Marshal(request{
		Model:     model,
		MaxTokens: 4096,
		Messages:  []message{{Role: "user", Content: sb.String()}},
	})

	req, _ := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var r response
	_ = json.Unmarshal(raw, &r)
	if len(r.Content) == 0 {
		return "", fmt.Errorf("empty response: %s", string(raw))
	}

	note := r.Content[0].Text
	cache[post.Number] = note
	return note, nil
}
