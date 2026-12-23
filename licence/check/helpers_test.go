//go:build unit || integration

// What the unit tests and the integration tests of the package share.

package check

const sbomMD = `# SBOM

**Table packages** - every package viewer-trace delivers

| PURL | Name | Version | Licence |
|---|---|---|---|
| pkg:apk/alpine/busybox@1.37.0-r30 | busybox | 1.37.0-r30 | GPL-2.0-only |
| pkg:apk/alpine/nginx@1.30.5-r1 | nginx | 1.30.5-r1 | unknown |
| pkg:github/treporting/viewer-trace@1.0.0 | viewer-trace | 1.0.0 | Apache-2.0 |
| pkg:golang/example.org/gpl@v1.0.0 | example.org/gpl | v1.0.0 | GPL-3.0-only |
| pkg:npm/react@18.3.1 | react | 18.3.1 | MIT |
| pkg:npm/words@1.0.0 | words | 1.0.0 | unknown |

## Open

- ` + "`pkg:apk/alpine/nginx@1.30.5-r1`" + ` - the licence is unknown

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| - | 2026-10-31 | 1.0.0 | - | sbom 249934f |
`
