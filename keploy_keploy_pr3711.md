# GitHub Copilot Review Comments

- Repo: `keploy/keploy`
- PR: `3711`
- Exported: `2026-02-04T09:34:12Z`

## 1. 2026-02-03T13:03:18Z

- Author: `Copilot`
- File: `pkg/agent/proxy/integrations/http/chunk.go`
- Line: `126`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966170`

```markdown
`clientConn.Read(buf)` can read more bytes than the remaining `contentLength`, which will over-consume the TCP stream (potentially reading into the next pipelined/keep-alive request) and corrupt request parsing. Limit each read to at most the remaining `contentLength` (e.g., read into `buf[:min(len(buf), contentLength)]` and only append/decrement by that amount).
```

## 2. 2026-02-03T13:03:18Z

- Author: `Copilot`
- File: `pkg/platform/yaml/testdb/db.go`
- Line: `366`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966210`

```markdown
`saveAssets` reads the entire upload into memory via `os.ReadFile` and writes files with `os.ModePerm` (0777). For potentially large binary uploads this is memory-heavy, and 0777 is overly permissive for files. Prefer streaming copy (open src + create dst + `io.Copy`) and write files with a tighter mode (e.g., 0644) while keeping directories executable (e.g., 0755).
```

## 3. 2026-02-03T13:03:18Z

- Author: `Copilot`
- File: `pkg/platform/http/agent.go`
- Line: `159`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966241`

```markdown
`fileName` comes from the multipart part header and is used to build `savePath` via `filepath.Join`. If `fileName` contains path separators or `..`, this can result in unexpected paths (potentially escaping the intended temp directory). Consider sanitizing with `filepath.Base(fileName)` (and optionally rejecting names containing path separators) before constructing the temp path.
```suggestion
					sanitizedFileName := filepath.Base(fileName)
					if sanitizedFileName == "." || sanitizedFileName == string(filepath.Separator) || sanitizedFileName == "" {
						sanitizedFileName = "testcase_blob"
					}

					savePath := filepath.Join(os.TempDir(), fmt.Sprintf("keploy_%d_%s", time.Now().UnixNano(), sanitizedFileName))
```


## 4. 2026-02-03T13:03:17Z

- Author: `Copilot`
- File: `pkg/util.go`
- Line: `265`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966012`

```markdown
`SimulateHTTP` now has significant new behavior for rebuilding `multipart/form-data` bodies from `tc.HTTPReq.Form` (including file paths and Content-Type boundary rewriting), but there are no tests covering multipart reconstruction. Since this file already has unit tests (`pkg/util_test.go`), please add coverage for at least: (1) text fields + file field(s) using `Paths`, and (2) ensuring `Content-Type` is updated to the writer’s boundary and `Content-Length` is not relied on.
```

## 5. 2026-02-03T13:03:17Z

- Author: `Copilot`
- File: `pkg/platform/http/agent.go`
- Line: `149`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966067`

```markdown
Multipart stream parsing currently emits the pending test case as soon as the first `file` part is received. Since the agent can send multiple `file` parts per test case (looping over all form.Paths), this will cause only the first file to be linked and any subsequent file parts to be treated as “file without preceding metadata” (dropped). Consider tracking file parts until a terminator (e.g., the `delimiter` part you already send) and only then sending the reconstructed test case, keeping `pendingTestCase` until that point.
```

## 6. 2026-02-03T13:03:17Z

- Author: `Copilot`
- File: `pkg/agent/routes/record.go`
- Line: `178`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758966130`

```markdown
The multipart writer is only closed at the end of the happy-path loop. Because this handler returns early on many error paths (and on client disconnect), the final boundary may never be written. Consider deferring `mw.Close()` immediately after creation (and optionally logging any close error) so the stream is always terminated cleanly when exiting the handler.
```suggestion
	mw := multipart.NewWriter(w)
	defer func() {
		if err := mw.Close(); err != nil {
			a.logger.Error("failed to close multipart writer", zap.Error(err))
		}
	}()
```


## 7. 2026-02-03T13:03:16Z

- Author: `Copilot`
- File: `pkg/models/http.go`
- Line: `37`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965864`

```markdown
`FileNames` adds a new field to `FormData` but doesn’t include a `bson` tag, while the other fields do. If testcases are persisted via BSON (e.g., Mongo), this field won’t round-trip, which can break filename-to-path matching and asset handling. Add a `bson:"file_names,omitempty"` tag (or explicitly document why it must not be persisted).
```suggestion
	FileNames []string `json:"file_names,omitempty" bson:"file_names,omitempty" yaml:"-"`
```


## 8. 2026-02-03T13:03:16Z

- Author: `Copilot`
- File: `pkg/agent/hooks/conn/util.go`
- Line: `283`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965915`

```markdown
If `io.Copy(file, part)` fails after creating the temp file, the code closes the file but leaves the partially-written temp file on disk. This can leak disk space over time (especially with retries/large uploads). Consider removing the temp file on error after closing it.
```

## 9. 2026-02-03T13:03:16Z

- Author: `Copilot`
- File: `pkg/util.go`
- Line: `252`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965962`

```markdown
The replay-side multipart reconstruction treats binary-in-`Values` as a file only when `field.Key == "file"`. If recorded multipart uploads use a different form field name, those binary values will be emitted via `WriteField` instead of `CreateFormFile`, changing the request semantics. Consider keying this behavior off the presence of `Paths`/`FileNames` (or another explicit marker) rather than a hard-coded field name.
```

## 10. 2026-02-03T13:03:15Z

- Author: `Copilot`
- File: `pkg/platform/yaml/testdb/db.go`
- Line: `351`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965771`

```markdown
`fileName` and `form.Key` originate from the recorded multipart request and are used to construct on-disk paths (`.../assets/<tcsName>/<form.Key>/<fileName>`). Without sanitization, a malicious filename (e.g., containing `..` or path separators) could write outside the intended assets directory. Use `filepath.Base(fileName)` (and consider validating `form.Key` similarly) and/or verify that the final `destPath` stays within `assetDir` before writing.
```

## 11. 2026-02-03T13:03:15Z

- Author: `Copilot`
- File: `pkg/platform/http/agent.go`
- Line: `115`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965806`

```markdown
`multipart.NewReader(res.Body, params["boundary"])` is called without validating that the parsed Content-Type included a non-empty boundary. If the boundary param is missing/empty, `NextPart()` will fail and the stream will silently stop. Handle the missing boundary explicitly (return an error or fall back to legacy JSON) before creating the multipart reader.
```

## 12. 2026-02-03T13:03:15Z

- Author: `Copilot`
- File: `pkg/platform/yaml/testdb/db.go`
- Line: `385`
- Side: `RIGHT`
- Commit: `9f42e26e1fd4aba53e95132d7e87c533ec6d5e87`
- URL: `https://github.com/keploy/keploy/pull/3711#discussion_r2758965829`

```markdown
When `srcPath` doesn’t exist, the code logs a warning but still appends `destPath` into `newPaths`. This leaves the testcase pointing at an asset path that was never created, which will later fail during replay. Only append `destPath` after a successful copy/write, or otherwise keep the original path/value and surface an error.
```

