# SDK Integration Tests

The internal SDK includes integration tests that make actual calls to the Mandiant ASM API.

## Environment Variables

Set this environment variable to run integration tests:

```bash
export MANDIANT_ASM_API_KEY="your-api-key-here"
```

## Running Tests

Run all SDK tests via Makefile:
```bash
make test
```

Run only SDK tests:
```bash
go test -v ./internal/sdk/...
```

Run only unit tests (skip integration tests):
```bash
go test -v -short ./internal/sdk/...
```

## Test Coverage

The tests cover:
- Client initialization and configuration
- Integration tests with live API calls to `https://www.virustotal.com/api/v3/asm`
- Response parsing and validation
- Error handling for missing credentials

Integration tests will be skipped if `MANDIANT_ASM_API_KEY` environment variable is not set.
