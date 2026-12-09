# v0.5.0

Add create-only writes with version receipts and current-object metadata with
full-object SHA-256 for recovery after a lost write response.

# v0.4.0

Add version IDs from server-side writes and presigned downloads pinned to a
specific object version.

# v0.3.0

Add signed Content-Type, confirmation metadata and version-aware verified upload fakes.

# v0.2.0

Add version-pinned and ETag-conditional reads through OpenWithOptions and classify overwritten objects.

# v0.1.0

Add a neutral storage port and an implementation backed by AWS S3.

- Sign direct S3 uploads with expected size and a full-object SHA-256.
- Confirm uploads by checking S3 metadata and classify size and checksum errors.
- Stream complete S3 objects or byte ranges with Open and expose Content-Range for resumed downloads.
- Resume direct multipart uploads with presigned part URLs, S3-backed progress, and explicit completion or cancellation.
- Require signed SHA-256 per multipart part and persist PUT receipts for completion; retry a lost completion response by checking the completed object's identity and checksum.
- Expose PresignGetURL and PresignPutURL through Storage and add the Streamer port.
- Use saved PUT receipts with PendingParts so interrupted uploads can replace lost or stale receipts.
