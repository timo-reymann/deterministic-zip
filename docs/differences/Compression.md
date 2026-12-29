Compression
===

zip gives you great flexibility about the level of compression.

The compression method can be set via `-Z`/`--compression-method` (`store` or `deflate`).

For deflate you can additionally tune the compression level via `--compression-level`:

- `0` no compression
- `1` fastest compression (default, trades compression ratio for speed)
- ...
- `9` best compression

The default is `1` because this tool is intended for builds where time is more important than
the highest possible compression. If the compression method is `store`, the level has no effect.

Entries with the same level always produce byte-identical archives.
