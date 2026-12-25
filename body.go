package isaacus

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// File is a file to upload with [WithFiles].
type File struct {
	// Field is the name of the form field.
	Field string
	// Name is the file name sent to the API.
	Name string
	// Content is the file's content.
	Content []byte
	// ContentType defaults to application/octet-stream.
	ContentType string
}

// FileFromPath reads a file to upload in the given form field.
func FileFromPath(field, path string) (File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	return File{
		Field:       field,
		Name:        filepath.Base(path),
		Content:     content,
		ContentType: mime.TypeByExtension(filepath.Ext(path)),
	}, nil
}

func mediaType(contentType string) string {
	media, _, _ := strings.Cut(contentType, ";")
	return strings.ToLower(strings.TrimSpace(media))
}

func isJSONMedia(contentType string) bool {
	media := mediaType(contentType)
	subtype := media[strings.LastIndex(media, "/")+1:]
	return subtype == "json" || subtype == "x-json" || strings.HasSuffix(subtype, "+json")
}

// encodeBody returns the bytes to send and their content type. The data is nil if
// the request has no body, which then has no content type either.
func encodeBody(method string, body any, cfg *requestConfig, contentType string) ([]byte, string, error) {
	if method == http.MethodGet {
		return nil, "", nil
	}

	var raw []byte
	switch b := body.(type) {
	case []byte:
		raw = b
		if raw == nil {
			raw = []byte{}
		}
	case io.Reader:
		// Read up front, so that a retry can send it again.
		data, err := io.ReadAll(b)
		if err != nil {
			return nil, "", err
		}
		raw = data
	}
	if raw != nil {
		if len(cfg.body) > 0 {
			return nil, "", newError("WithExtraBody cannot be used with a body of raw bytes.")
		}
		if len(cfg.files) > 0 {
			return nil, "", newError("WithFiles cannot be used with a body of raw bytes.")
		}
		return raw, contentType, nil
	}

	media := mediaType(contentType)
	switch {
	case len(cfg.files) > 0 || strings.HasPrefix(media, "multipart/"):
		fields, err := bodyFields(body, cfg.body)
		if err != nil {
			return nil, "", err
		}
		return encodeMultipart(fields, cfg.files, contentType)

	case body == nil && len(cfg.body) == 0:
		return nil, "", nil

	case media == "application/x-www-form-urlencoded":
		fields, err := bodyFields(body, cfg.body)
		if err != nil {
			return nil, "", err
		}
		form, err := formEncode(fields)
		return []byte(form), contentType, err
	}

	if len(cfg.body) == 0 {
		if text, ok := body.(string); ok && media != "" && !isJSONMedia(media) {
			return []byte(text), contentType, nil
		}
		data, err := encodeJSON(body)
		return data, contentType, err
	}
	merged := map[string]json.RawMessage{}
	if body != nil {
		data, err := encodeJSON(body)
		if err != nil {
			return nil, "", err
		}
		if err := json.Unmarshal(data, &merged); err != nil || merged == nil {
			return nil, "", newError("WithExtraBody needs a body that is a JSON object, not %T.", body)
		}
	}
	for name, value := range cfg.body {
		if value == Omit {
			delete(merged, name)
			continue
		}
		data, err := encodeJSON(value)
		if err != nil {
			return nil, "", err
		}
		merged[name] = data
	}
	data, err := encodeJSON(merged)
	return data, contentType, err
}

// bodyFields returns a body and the extra properties as one generic object.
func bodyFields(body any, extra map[string]any) (map[string]any, error) {
	fields := map[string]any{}
	decode := func(v any) error {
		data, err := encodeJSON(v)
		if err != nil {
			return err
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		if err := dec.Decode(&fields); err != nil || fields == nil {
			return newError("A form body must be a JSON object, not %T.", v)
		}
		return nil
	}
	if body != nil {
		if err := decode(body); err != nil {
			return nil, err
		}
	}
	if len(extra) > 0 {
		if err := decode(extra); err != nil {
			return nil, err
		}
	}
	maps.DeleteFunc(fields, func(_ string, v any) bool { return v == Omit })
	return fields, nil
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "%22", "\r", "%0D", "\n", "%0A")

func encodeMultipart(fields map[string]any, files []File, contentType string) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	media := "multipart/form-data"
	if strings.HasPrefix(mediaType(contentType), "multipart/") {
		media = mediaType(contentType)
		if _, params, err := mime.ParseMediaType(contentType); err == nil && params["boundary"] != "" {
			if err := w.SetBoundary(params["boundary"]); err != nil {
				return nil, "", err
			}
		}
	}

	pairs, err := flattenParams(fields, arrayBrackets)
	if err != nil {
		return nil, "", err
	}
	for _, p := range pairs {
		name, _ := url.QueryUnescape(p.name)
		value, _ := url.QueryUnescape(p.value)
		if err := w.WriteField(name, value); err != nil {
			return nil, "", err
		}
	}
	for _, f := range files {
		name, fileType := f.Name, f.ContentType
		if name == "" {
			name = "upload"
		}
		if fileType == "" {
			fileType = "application/octet-stream"
		}
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", `form-data; name="`+quoteEscaper.Replace(f.Field)+`"; filename="`+quoteEscaper.Replace(name)+`"`)
		header.Set("Content-Type", fileType)
		part, err := w.CreatePart(header)
		if err != nil {
			return nil, "", err
		}
		if _, err := part.Write(f.Content); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	_, params, _ := strings.Cut(w.FormDataContentType(), ";")
	return buf.Bytes(), media + ";" + params, nil
}
