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

For a versioned bucket, use `PutWithVersion` to capture the version ID
from the write itself. Persist it with the object key, then pass both to
`PresignGetVersionURL`. The URL downloads that version even if a subsequent
write uses the same key. The signer needs `s3:GetObjectVersion`. Enable bucket
versioning before writing objects that need this guarantee. An empty or
`"null"` version ID cannot be used to sign a version-pinned URL.

Use `PutIfAbsent` for a create-only write that returns the version ID and
stores a full-object SHA-256. A repeated write to an existing key returns
`core.ErrAlreadyExists`. If you lose the write response, call `Head` and
compare its size and Base64 SHA-256 with the values recorded before uploading.
Use the returned version ID only after both match and the ID identifies a
distinct version. Read that version with `OpenWithOptions`. This recovery
assumes the key belongs to one attempt and stays protected from overwrites
and deletes. `Head` reports the current object and leaves SHA-256 empty when
a full-object checksum is unavailable.

The `Storage` port exposes `PresignGetURL` for downloads and `PresignPutURL`
for basic uploads. Confirmation applies to the object returned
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

Call `StartMultipartUpload(ctx, key, totalBytes, partSize)` with a known file
size and a unique key. Save the returned session on the backend for the
authorized uploader. Parts are numbered from 1. Use 5 MiB to 5 GiB per part
and at most 10,000 parts. The final part can be shorter.

1. For each part, pass its padded Base64 SHA-256 to
   `PresignPart(ctx, upload, number, digest, ttl)`. PUT the bytes with the
   signed headers and save an `UploadedPart` with the part number, digest
   and ETag from the response. Browser uploads require the bucket CORS
   configuration to expose `ETag`.
2. To resume, restore the session and call
   `PendingParts(ctx, upload, receipts)`. It returns parts missing from S3,
   stored at the wrong size, or lacking a receipt that matches the stored part.
   Resend only those byte ranges and replace any previous receipt for each part.
3. Wait for active PUTs to finish before calling
   `CompleteMultipartUpload(ctx, upload, receipts)`. If the response is lost,
   retry with the same receipts. To cancel, stop the PUTs and call
   `AbortMultipartUpload(ctx, upload)`.

For whole-file SHA-256 verification of a multipart object, hash the bytes
streamed by `Open`. `ConfirmUpload` checks the full-object SHA-256 for
single-PUT uploads.

## Behavior notes

For `Open`, the retry and middleware context only bounds opening the response. The returned stream keeps its own deadline, derived from the client timeout, and stays tied to the caller's context after that. The composite SHA-256 checksum of a multipart upload is accepted with or without the `-<parts>` suffix some endpoints append.

For asynchronous processing, keep the `VersionID` or `ETag` from
`ConfirmUpload`. Pass it to `OpenWithOptions` as `VersionID` or `IfMatch`
to read the confirmed object. `ErrObjectChanged` identifies a failed ETag
precondition. Reading a historical version requires `s3:GetObjectVersion`.

## Signed upload media type

Use `PresignUploadWithOptions` with `UploadOptions{ContentType: "application/pdf"}`
to require that exact value in the uploader's headers.
`ConfirmUploadWithMetadata` validates the checksum and length and returns
the stored type and version from the same HEAD response.

A signed Content-Type binds the header, not the file format. To identify
the actual format, read the relevant prefix with `Open` and a `ByteRange`.
Use `OpenWithOptions` with the confirmed VersionID when the bucket has
versioning enabled.

For tests, use `storagetest.Store.PutPresigned` with the fake URL, signed
headers and body. The fake checks the upload limits and retains versions.
