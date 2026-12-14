package parsers

import (
	"bytes"
	"io"
	"mime/multipart"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMultiPartParser_SpilledFileRemainsReadableAfterParse(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("title", "upload"))
	part, err := writer.CreateFormFile("document", "large.txt")
	require.NoError(t, err)
	payload := bytes.Repeat([]byte("hello-multipart-"), 256)
	_, err = part.Write(payload)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	// Tiny MaxMemory forces multipart.Reader.ReadForm to spill the file to disk.
	parser := &MultiPartParser{
		MaxMemory:   1,
		ContentType: writer.FormDataContentType(),
	}

	var parsed map[string]interface{}
	require.NoError(t, parser.Parse(&body, &parsed))
	assert.Equal(t, "upload", parsed["title"])

	fh, ok := parsed["document"].(*multipart.FileHeader)
	require.True(t, ok, "expected *multipart.FileHeader, got %T", parsed["document"])

	f, err := fh.Open()
	require.NoError(t, err, "spilled temp file must remain openable after Parse returns")
	defer f.Close()

	got, err := io.ReadAll(f)
	require.NoError(t, err)
	assert.Equal(t, payload, got)
}

func TestMultiPartParser_ParseFormSupportsExplicitCleanup(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "a.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte("content"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	parser := &MultiPartParser{MaxMemory: 1, ContentType: writer.FormDataContentType()}
	form, err := parser.ParseForm(&body)
	require.NoError(t, err)
	defer func() { _ = form.RemoveAll() }()

	require.Len(t, form.File["file"], 1)
	f, err := form.File["file"][0].Open()
	require.NoError(t, err)
	defer f.Close()
	got, err := io.ReadAll(f)
	require.NoError(t, err)
	assert.Equal(t, "content", string(got))
}
