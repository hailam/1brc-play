# 1BRC - One Billion Row Challenge in Go

Processes 1 billion temperature readings in ~1.3s on Apple Silicon.
Only apple silicon optimized.

## Quick Start

```bash
make build              # compile
make generate           # create 1B rows (~12GB)
make bench              # run benchmark
```

## Performance

| Metric     | Value          |
| ---------- | -------------- |
| 1B rows    | ~1.35s         |
| Throughput | ~740M rows/sec |

Tested on M4 Max.

## Build with PGO

```bash
make pgo
```

## How it works

- Memory-mapped file (zero-copy)
- Parallel chunk processing (all cores)
- Custom hash map (no GC pressure)
- Inlined hot loop with `unsafe.Pointer`
- Fast hash using first 8 bytes as uint64

## Why not SIMD?

Tested NEON SIMD for delimiter scanning - **pure Go was 15% faster**.

| Version | Time  |
| ------- | ----- |
| Pure Go | 1.35s |
| SIMD    | 1.55s |

Reasons:

- Heck if I know

SIMD assembly kept in `simd_arm64.s` for reference.
