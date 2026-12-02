# aws/storage

Construct a client with a shared AWS session. Use the Go port in business code.
Set Bucket through Config and pass middleware through Dependencies when needed.

```go
settings := storage.DefaultConfig()
client, err := storage.New(session, settings, storage.Dependencies{})
// Check err before using the client.
```

Example operation: `PutJSON(ctx, client, "order", order)`. The package `storagetest` provides an in-memory implementation.

## Direct uploads with verification

Authorize the upload in your backend and save the expected key, byte size, and
SHA-256. Encode the raw 32-byte digest with standard padded Base64.

```go
spec := storage.UploadSpec{Size: expectedSize, SHA256: expectedDigest}
signed, err := client.PresignUpload(ctx, key, spec, 5*time.Minute)
```

The uploader sends a PUT to `signed.URL` with the file body and
`signed.Headers`. Let the HTTP client set Host and Content-Length from the URL
and body. For browser uploads, configure the bucket's CORS rules for PUT and
any returned upload headers.

After the PUT, confirm using the expectations saved by the backend.

```go
confirmed, err := client.ConfirmUpload(ctx, key, spec)
```

Confirmation uses one S3 HEAD request with checksum mode enabled. It returns
size, SHA-256, ETag and version ID when available. Compare errors with
`ErrUploadSizeMismatch`, `ErrUploadChecksumMismatch` or
`ErrUploadChecksumUnavailable`. The last error covers absent or composite
checksums. The size must fit the client's configured `MaxObjectBytes`.

Use `PresignGetURL` to sign a GET. Confirmation applies to the object returned
by HEAD. Use a unique key per authorized upload if later requests must refer
to the same object.

## Streaming downloads and resume

Pass nil to download the entire object, or provide a byte range to resume at
the number of bytes already saved.

```go
download, err := client.Open(ctx, key, &storage.ByteRange{Start: bytesSaved})
if err != nil {
    return err
}
defer download.Body.Close()
_, err = io.Copy(destination, download.Body)
return err
```

Keep the caller context alive while reading. The session timeout covers the
read. `Size` counts bytes in the current response, and `ContentRange` carries
the S3 header for a ranged download. Set `End` for an inclusive upper bound.
An offset at or beyond the end of the object returns
`ErrRangeNotSatisfiable`, comparable with `errors.Is`. Resume using a key whose
contents stay fixed across requests.

## Resumable direct uploads

Use `StartMultipartUpload(ctx, key, totalBytes, partSize)` for large files
with a known size. Save the returned `MultipartUpload` on the backend and
associate it with the authorized uploader. It can be serialized to JSON and
reloaded by any backend instance configured for the same bucket.

1. Call `PendingParts(ctx, upload)` to get only missing or incorrectly sized
   parts. Each part gives the byte offset and length in the original file.
2. Compute the padded Base64 SHA-256 of the original bytes for each part.
   Call `PresignPart(ctx, upload, part.Number, digest, ttl)` and send a PUT with
   those bytes and the signed headers. Save an `UploadedPart` receipt with the
   number, ETag as returned by the PUT and the signed digest. For browsers,
   expose `ETag` in the bucket CORS configuration.
3. After an interruption, wait for in-flight requests and consult
   `PendingParts` again. Restore the saved receipts as well as the session.
   If a successful PUT's receipt was lost, resend that part to obtain a
   receipt. Use the same source file.
4. After the PUTs finish, call
   `CompleteMultipartUpload(ctx, upload, receipts)`. If the response was lost,
   repeat with the same receipts. An already completed object must match the
   session, size and composite checksum. To discard the upload, stop the PUTs
   and call `AbortMultipartUpload(ctx, upload)`.

Use a unique key per authorized upload to avoid overwriting another object.
Plan for 5 MiB to 5 GiB per part, with a possibly shorter final part and a
maximum of 10,000 parts. For whole-file SHA-256 verification, stream the
completed object through `Open` and compare the computed digest with the
expected digest. Multipart SHA-256 is composite; `ConfirmUpload` verifies
a full-object SHA-256 for single-PUT uploads.
