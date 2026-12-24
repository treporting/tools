# Object code report

Each function of the source code of each build output of the subsystem: whether it is in
the output and the hash of its code there. The columns of the coverage hold -, as no coverage
is measured on the object code; that of the source code is in coverage.md. It is written by
the tool objectcode (TOOL_35) and not edited by hand.

## Build

- Label: T052.2
- Commit: 0c4803d
- Date: 2026-12-24

## annotationcheck

- Binary: annotationcheck (annotation/cmd/annotationcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| annotation/check/check.go@Check | github.com/treporting/tools/annotation/check.Check | yes | 3fef4166 | - | - |
| annotation/check/check.go@Find | github.com/treporting/tools/annotation/check.Find | yes | 1b830a85 | - | - |
| annotation/check/check.go@Finding.String | github.com/treporting/tools/annotation/check.Finding.String | yes | ab3d8b52 | - | - |
| annotation/check/check.go@Kinds.kindOf | github.com/treporting/tools/annotation/check.Kinds.kindOf | yes | 5a8f325c | - | - |
| annotation/check/check.go@ReadKinds | github.com/treporting/tools/annotation/check.ReadKinds | yes | 82847ceb | - | - |
| annotation/check/check.go@Refines | github.com/treporting/tools/annotation/check.Refines | yes | 3e6e021c | - | - |
| annotation/check/check.go@Unversioned | github.com/treporting/tools/annotation/check.Unversioned | yes | c80ac058 | - | - |
| annotation/check/check.go@fileOf | github.com/treporting/tools/annotation/check.fileOf | yes | 27c79e27 | - | - |
| annotation/check/check.go@isData | github.com/treporting/tools/annotation/check.isData | yes | a935bfb1 | - | - |
| annotation/check/check.go@named | github.com/treporting/tools/annotation/check.named | yes | eff29ad7 | - | - |
| annotation/check/check.go@objectIn | github.com/treporting/tools/annotation/check.objectIn | yes | 22a8cdf4 | - | - |
| annotation/check/check.go@sameKey | github.com/treporting/tools/annotation/check.sameKey | yes | 8b76abff | - | - |
| annotation/check/check.go@splitKey | github.com/treporting/tools/annotation/check.splitKey | yes | b9b9ed78 | - | - |
| annotation/check/check.go@status | github.com/treporting/tools/annotation/check.status | yes | 64834faa | - | - |
| annotation/cmd/annotationcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| annotation/cmd/annotationcheck/main.go@main | main.main | yes | 2c909519 | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | - | no | - | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | github.com/treporting/tools/review.ExecGit.Renames | yes | 899f0bb7 | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | github.com/treporting/tools/review.ExecGit.Show | yes | 1d0edba8 | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | github.com/treporting/tools/review.(*Index).FileFrom | yes | c1764129 | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | github.com/treporting/tools/review.(*Index).Keys | yes | 9012554f | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | github.com/treporting/tools/review.commonFolders | yes | d06ac4c1 | - | - |

## licencecheck

- Binary: licencecheck (licence/cmd/licencecheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| licence/check/check.go@Check | github.com/treporting/tools/licence/check.Check | yes | 956b0ed2 | - | - |
| licence/check/check.go@Failure.String | github.com/treporting/tools/licence/check.Failure.String | yes | 0e7dae41 | - | - |
| licence/check/check.go@Fits | github.com/treporting/tools/licence/check.Fits | yes | 49652093 | - | - |
| licence/check/check.go@Packages | github.com/treporting/tools/licence/check.Packages | yes | 6e48e5bf | - | - |
| licence/check/check.go@ReadAssessed | github.com/treporting/tools/licence/check.ReadAssessed | yes | eb69d723 | - | - |
| licence/check/check.go@kind | github.com/treporting/tools/licence/check.kind | yes | 2f48fe05 | - | - |
| licence/check/check.go@parser.and | github.com/treporting/tools/licence/check.(*parser).and | yes | 1bb15649 | - | - |
| licence/check/check.go@parser.next | - | no | - | - | - |
| licence/check/check.go@parser.or | github.com/treporting/tools/licence/check.(*parser).or | yes | 5a1a10ba | - | - |
| licence/check/check.go@parser.term | github.com/treporting/tools/licence/check.(*parser).term | yes | 5b94d860 | - | - |
| licence/cmd/licencecheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| licence/cmd/licencecheck/main.go@main | main.main | yes | 1e9f01c8 | - | - |

## linkcheck

- Binary: linkcheck (link/cmd/linkcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| annotation/check/check.go@Check | - | no | - | - | - |
| annotation/check/check.go@Find | github.com/treporting/tools/annotation/check.Find | yes | 1b830a85 | - | - |
| annotation/check/check.go@Finding.String | - | no | - | - | - |
| annotation/check/check.go@Kinds.kindOf | github.com/treporting/tools/annotation/check.Kinds.kindOf | yes | 5a8f325c | - | - |
| annotation/check/check.go@ReadKinds | github.com/treporting/tools/annotation/check.ReadKinds | yes | 82847ceb | - | - |
| annotation/check/check.go@Refines | github.com/treporting/tools/annotation/check.Refines | yes | 3e6e021c | - | - |
| annotation/check/check.go@Unversioned | - | no | - | - | - |
| annotation/check/check.go@fileOf | - | no | - | - | - |
| annotation/check/check.go@isData | github.com/treporting/tools/annotation/check.isData | yes | a935bfb1 | - | - |
| annotation/check/check.go@named | github.com/treporting/tools/annotation/check.named | yes | eff29ad7 | - | - |
| annotation/check/check.go@objectIn | - | no | - | - | - |
| annotation/check/check.go@sameKey | - | no | - | - | - |
| annotation/check/check.go@splitKey | - | no | - | - | - |
| annotation/check/check.go@status | - | no | - | - | - |
| link/check/check.go@Annotations | - | no | - | - | - |
| link/check/check.go@AnnotationsWithAbove | github.com/treporting/tools/link/check.AnnotationsWithAbove | yes | 56e16b5d | - | - |
| link/check/check.go@Finding.String | github.com/treporting/tools/link/check.Finding.String | yes | 0a98e934 | - | - |
| link/check/check.go@Links | - | no | - | - | - |
| link/check/check.go@LinksWithAbove | github.com/treporting/tools/link/check.LinksWithAbove | yes | 9211dbdb | - | - |
| link/check/check.go@newVersions | github.com/treporting/tools/link/check.newVersions | yes | c7deac96 | - | - |
| link/check/check.go@object.links | - | no | - | - | - |
| link/check/check.go@objects | github.com/treporting/tools/link/check.objects | yes | 0850682a | - | - |
| link/check/check.go@versions.find | github.com/treporting/tools/link/check.(*versions).find | yes | 9434e92f | - | - |
| link/check/check.go@versions.load | github.com/treporting/tools/link/check.(*versions).load | yes | 86be36ec | - | - |
| link/check/check.go@versions.obsolete | - | no | - | - | - |
| link/check/check.go@versions.suspect | github.com/treporting/tools/link/check.(*versions).suspect | yes | 4c452a07 | - | - |
| link/check/check.go@x | github.com/treporting/tools/link/check.x | yes | e748fca1 | - | - |
| link/cmd/linkcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| link/cmd/linkcheck/main.go@main | main.main | yes | 90b151d4 | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | - | no | - | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | - | no | - | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | github.com/treporting/tools/review.(*Index).FileFrom | yes | c1764129 | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | github.com/treporting/tools/review.RepoAt | yes | 77d2e32a | - | - |
| review/objects.go@commonFolders | github.com/treporting/tools/review.commonFolders | yes | d06ac4c1 | - | - |

## objectcode

- Binary: objectcode (objectcode/cmd/objectcode)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| annotation/check/check.go@Check | - | no | - | - | - |
| annotation/check/check.go@Find | - | no | - | - | - |
| annotation/check/check.go@Finding.String | - | no | - | - | - |
| annotation/check/check.go@Kinds.kindOf | - | no | - | - | - |
| annotation/check/check.go@ReadKinds | - | no | - | - | - |
| annotation/check/check.go@Refines | - | no | - | - | - |
| annotation/check/check.go@Unversioned | - | no | - | - | - |
| annotation/check/check.go@fileOf | - | no | - | - | - |
| annotation/check/check.go@isData | - | no | - | - | - |
| annotation/check/check.go@named | - | no | - | - | - |
| annotation/check/check.go@objectIn | - | no | - | - | - |
| annotation/check/check.go@sameKey | - | no | - | - | - |
| annotation/check/check.go@splitKey | - | no | - | - | - |
| annotation/check/check.go@status | - | no | - | - | - |
| objectcode/cmd/objectcode/main.go@exists | - | no | - | - | - |
| objectcode/cmd/objectcode/main.go@fail | main.fail | yes | 9e70a734 | - | - |
| objectcode/cmd/objectcode/main.go@goBinary | main.goBinary | yes | 70ce145c | - | - |
| objectcode/cmd/objectcode/main.go@goCoverage | main.goCoverage | yes | 6347ca5d | - | - |
| objectcode/cmd/objectcode/main.go@head | main.head | yes | bc438f57 | - | - |
| objectcode/cmd/objectcode/main.go@jsBundle | main.jsBundle | yes | 153855a8 | - | - |
| objectcode/cmd/objectcode/main.go@jsCoverage | main.jsCoverage | yes | 7189e5ca | - | - |
| objectcode/cmd/objectcode/main.go@list.Set | main.(*list).Set | yes | 582b006e | - | - |
| objectcode/cmd/objectcode/main.go@list.String | main.(*list).String | yes | bbac04ab | - | - |
| objectcode/cmd/objectcode/main.go@main | main.main | yes | c7f4dae6 | - | - |
| objectcode/cmd/objectcode/main.go@ofSubsystem | main.ofSubsystem | yes | 7e0409b4 | - | - |
| objectcode/cmd/objectcode/main.go@row | main.row | yes | ada09c15 | - | - |
| objectcode/cmd/objectcode/main.go@version | main.version | yes | 4c6ad5eb | - | - |
| objectcode/cmd/objectcode/main.go@writeDocument | main.writeDocument | yes | a9bf301e | - | - |
| objectcode/write/bundle.go@Code.Find | github.com/treporting/tools/objectcode/write.(*Code).Find | yes | fddce620 | - | - |
| objectcode/write/bundle.go@Code.functionOf | github.com/treporting/tools/objectcode/write.(*Code).functionOf | yes | 607d1458 | - | - |
| objectcode/write/bundle.go@Code.index | github.com/treporting/tools/objectcode/write.(*Code).index | yes | 686fc8b9 | - | - |
| objectcode/write/bundle.go@Code.normalized | github.com/treporting/tools/objectcode/write.(*Code).normalized | yes | 7dbd8cd0 | - | - |
| objectcode/write/bundle.go@Code.source | github.com/treporting/tools/objectcode/write.(*Code).source | yes | 6069177a | - | - |
| objectcode/write/bundle.go@ConfigurationHash | github.com/treporting/tools/objectcode/write.ConfigurationHash | yes | a40f969d | - | - |
| objectcode/write/bundle.go@Istanbul.Coverage | github.com/treporting/tools/objectcode/write.(*Istanbul).Coverage | yes | f6c09234 | - | - |
| objectcode/write/bundle.go@Istanbul.Functions | - | no | - | - | - |
| objectcode/write/bundle.go@ReadBundle | github.com/treporting/tools/objectcode/write.ReadBundle | yes | ddb3ab72 | - | - |
| objectcode/write/bundle.go@ReadIstanbul | github.com/treporting/tools/objectcode/write.ReadIstanbul | yes | 4621968e | - | - |
| objectcode/write/bundle.go@ReadTools | github.com/treporting/tools/objectcode/write.ReadTools | yes | 8620af2a | - | - |
| objectcode/write/bundle.go@anchorOf | github.com/treporting/tools/objectcode/write.anchorOf | yes | 26ed8a19 | - | - |
| objectcode/write/bundle.go@columnOf | - | no | - | - | - |
| objectcode/write/bundle.go@position.before | - | no | - | - | - |
| objectcode/write/bundle.go@sourceFile | github.com/treporting/tools/objectcode/write.sourceFile | yes | 47d68b4c | - | - |
| objectcode/write/bundle.go@span.from | - | no | - | - | - |
| objectcode/write/bundle.go@span.to | - | no | - | - | - |
| objectcode/write/class.go@Classes | github.com/treporting/tools/objectcode/write.Classes | yes | 5f83a2fd | - | - |
| objectcode/write/cover.go@Profile.Coverage | github.com/treporting/tools/objectcode/write.(*Profile).Coverage | yes | f9e00fe1 | - | - |
| objectcode/write/cover.go@ReadProfile | github.com/treporting/tools/objectcode/write.ReadProfile | yes | 8c3c4577 | - | - |
| objectcode/write/coverage.go@CoverageMarkdown | github.com/treporting/tools/objectcode/write.CoverageMarkdown | yes | a57b0bf1 | - | - |
| objectcode/write/coverage.go@CoverageSection | github.com/treporting/tools/objectcode/write.CoverageSection | yes | 315b062b | - | - |
| objectcode/write/coverage.go@writeBody | github.com/treporting/tools/objectcode/write.writeBody | yes | ee175da0 | - | - |
| objectcode/write/disassemble.go@Disassembly.Find | github.com/treporting/tools/objectcode/write.Disassembly.Find | yes | dfbc8e5c | - | - |
| objectcode/write/disassemble.go@Disassembly.Hash | github.com/treporting/tools/objectcode/write.Disassembly.Hash | yes | ed9ce75b | - | - |
| objectcode/write/disassemble.go@Normalize | github.com/treporting/tools/objectcode/write.Normalize | yes | 68a1aa39 | - | - |
| objectcode/write/disassemble.go@Objdump | github.com/treporting/tools/objectcode/write.Objdump | yes | 93a571a2 | - | - |
| objectcode/write/disassemble.go@ReadObjdump | github.com/treporting/tools/objectcode/write.ReadObjdump | yes | 8242424b | - | - |
| objectcode/write/disassemble.go@unnamed | - | no | - | - | - |
| objectcode/write/document.go@Markdown | github.com/treporting/tools/objectcode/write.Markdown | yes | c4f3f748 | - | - |
| objectcode/write/section.go@Binary.Kind | github.com/treporting/tools/objectcode/write.Binary.Kind | yes | 9b4d408d | - | - |
| objectcode/write/section.go@Binary.Lines | github.com/treporting/tools/objectcode/write.Binary.Lines | yes | dfe5065c | - | - |
| objectcode/write/section.go@Binary.Title | github.com/treporting/tools/objectcode/write.Binary.Title | yes | b2863530 | - | - |
| objectcode/write/section.go@Bundle.Kind | github.com/treporting/tools/objectcode/write.Bundle.Kind | yes | 9b4d408d | - | - |
| objectcode/write/section.go@Bundle.Lines | github.com/treporting/tools/objectcode/write.Bundle.Lines | yes | d0d6d318 | - | - |
| objectcode/write/section.go@Bundle.Title | github.com/treporting/tools/objectcode/write.Bundle.Title | yes | b2863530 | - | - |
| objectcode/write/section.go@Note | github.com/treporting/tools/objectcode/write.Note | yes | 0fba92eb | - | - |
| objectcode/write/section.go@ReadBinary | github.com/treporting/tools/objectcode/write.ReadBinary | yes | 500315ad | - | - |
| objectcode/write/section.go@Rows | github.com/treporting/tools/objectcode/write.Rows | yes | 7d125d60 | - | - |
| objectcode/write/section.go@Section | github.com/treporting/tools/objectcode/write.Section | yes | a83202db | - | - |
| objectcode/write/source.go@Functions | github.com/treporting/tools/objectcode/write.Functions | yes | dfee67c7 | - | - |
| objectcode/write/source.go@ListAll | github.com/treporting/tools/objectcode/write.ListAll | yes | 8110e46e | - | - |
| objectcode/write/source.go@ListPackages | github.com/treporting/tools/objectcode/write.ListPackages | yes | c1acd933 | - | - |
| objectcode/write/source.go@nameOf | - | no | - | - | - |
| objectcode/write/source.go@readPackages | github.com/treporting/tools/objectcode/write.readPackages | yes | 46508f0c | - | - |
| objectcode/write/source.go@receiverOf | github.com/treporting/tools/objectcode/write.receiverOf | yes | 475e9184 | - | - |
| objectcode/write/source.go@symbolOf | github.com/treporting/tools/objectcode/write.symbolOf | yes | 65865d8a | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | - | no | - | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | - | no | - | - | - |
| review/git.go@ExecGit.run | - | no | - | - | - |
| review/objects.go@Index.FileFrom | - | no | - | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | - | no | - | - | - |
| review/objects.go@NewIndex | - | no | - | - | - |
| review/objects.go@ObjectIn | - | no | - | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | - | no | - | - | - |
| sbom/create/create.go@Differ | - | no | - | - | - |
| sbom/create/create.go@History | - | no | - | - | - |
| sbom/create/create.go@Label | - | no | - | - | - |
| sbom/create/create.go@Markdown | - | no | - | - | - |
| sbom/create/create.go@Once | - | no | - | - | - |
| sbom/create/create.go@Own | - | no | - | - | - |
| sbom/create/create.go@Row | - | no | - | - | - |
| sbom/create/create.go@Table | - | no | - | - | - |
| sbom/create/create.go@cell | - | no | - | - | - |
| sbom/create/create.go@cells | - | no | - | - | - |
| sbom/create/documents.go@Entry | - | no | - | - | - |
| sbom/create/documents.go@EntryOf | github.com/treporting/tools/sbom/create.EntryOf | yes | 270bae0b | - | - |
| sbom/create/documents.go@Hash | github.com/treporting/tools/sbom/create.Hash | yes | f7be713f | - | - |
| sbom/create/documents.go@Next | github.com/treporting/tools/sbom/create.Next | yes | 17f99770 | - | - |
| sbom/create/documents.go@Version | - | no | - | - | - |
| sbom/create/documents.go@VersionOf | github.com/treporting/tools/sbom/create.VersionOf | yes | a616821d | - | - |
| sbom/create/documents.go@entry | github.com/treporting/tools/sbom/create.entry | yes | bad71e16 | - | - |
| sbom/create/licence.go@Given | - | no | - | - | - |
| sbom/create/licence.go@Licence | - | no | - | - | - |
| sbom/create/licence.go@holdsAll | - | no | - | - | - |
| sbom/create/licence.go@holdsAny | - | no | - | - | - |
| sbom/create/licence.go@identifier | - | no | - | - | - |
| sbom/create/licence.go@spdxForm | - | no | - | - | - |
| sbom/create/originals.go@ApkOriginal | - | no | - | - | - |
| sbom/create/originals.go@GoListOriginal | - | no | - | - | - |
| sbom/create/originals.go@LockOriginal | - | no | - | - | - |
| sbom/create/originals.go@OriginalYAML | - | no | - | - | - |
| sbom/create/originals.go@Store | - | no | - | - | - |
| sbom/create/originals.go@dashes | - | no | - | - | - |
| sbom/create/originals.go@in | - | no | - | - | - |
| sbom/create/originals.go@slug | - | no | - | - | - |
| sbom/create/sources.go@ApkInstalled | - | no | - | - | - |
| sbom/create/sources.go@ApkPackages | - | no | - | - | - |
| sbom/create/sources.go@DirsWith | - | no | - | - | - |
| sbom/create/sources.go@GoEnv | - | no | - | - | - |
| sbom/create/sources.go@GoList | - | no | - | - | - |
| sbom/create/sources.go@GoModules | - | no | - | - | - |
| sbom/create/sources.go@LicenceIn | - | no | - | - | - |
| sbom/create/sources.go@NpmPackages | - | no | - | - | - |
| sbom/create/sources.go@Stdlib | - | no | - | - | - |
| sbom/create/sources.go@licenceFile | - | no | - | - | - |
| sbom/create/sources.go@run | - | no | - | - | - |
| testreport/write/read.go@ModuleOf | - | no | - | - | - |
| testreport/write/read.go@ReadJUnit | - | no | - | - | - |
| testreport/write/read.go@ReadLevel | - | no | - | - | - |
| testreport/write/read.go@ReadProcedures | - | no | - | - | - |
| testreport/write/read.go@ReadTestcases | - | no | - | - | - |
| testreport/write/read.go@inFile | - | no | - | - | - |
| testreport/write/read.go@matched | - | no | - | - | - |
| testreport/write/read.go@moduleIn | - | no | - | - | - |
| testreport/write/read.go@suite | - | no | - | - | - |
| testreport/write/report.go@Flags | - | no | - | - | - |
| testreport/write/report.go@History | github.com/treporting/tools/testreport/write.History | yes | 46bb0129 | - | - |
| testreport/write/report.go@Markdown | - | no | - | - | - |
| testreport/write/report.go@RanWith | - | no | - | - | - |
| testreport/write/report.go@Row | github.com/treporting/tools/testreport/write.Row | yes | 359ffecf | - | - |
| testreport/write/report.go@cell | - | no | - | - | - |
| testreport/write/report.go@deviations | - | no | - | - | - |
| testreport/write/report.go@environment | - | no | - | - | - |
| testreport/write/report.go@execution | - | no | - | - | - |
| testreport/write/report.go@holds | - | no | - | - | - |
| testreport/write/report.go@implementation | - | no | - | - | - |
| testreport/write/report.go@oneLine | - | no | - | - | - |
| testreport/write/report.go@open | - | no | - | - | - |
| testreport/write/report.go@originals | - | no | - | - | - |
| testreport/write/report.go@rows | - | no | - | - | - |
| testreport/write/report.go@same | - | no | - | - | - |
| testreport/write/report.go@specification | - | no | - | - | - |
| testreport/write/report.go@testcaseKey | - | no | - | - | - |
| testreport/write/report.go@verdicts | - | no | - | - | - |
| testreport/write/report.go@worse | - | no | - | - | - |

## pdf

- Binary: pdf (pdf/cmd/pdf)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| pdf/cmd/pdf/main.go@build | main.build | yes | a47974ca | - | - |
| pdf/cmd/pdf/main.go@fail | main.fail | yes | 0491b040 | - | - |
| pdf/cmd/pdf/main.go@main | main.main | yes | 68cd3737 | - | - |
| pdf/export/export.go@Documents | github.com/treporting/tools/pdf/export.Documents | yes | d288d9c7 | - | - |
| pdf/export/export.go@Footer | - | no | - | - | - |
| pdf/export/export.go@FooterTemplate | github.com/treporting/tools/pdf/export.FooterTemplate | yes | 497587f3 | - | - |
| pdf/export/export.go@HeaderTemplate | github.com/treporting/tools/pdf/export.HeaderTemplate | yes | b0767333 | - | - |
| pdf/export/export.go@Index | github.com/treporting/tools/pdf/export.Index | yes | 83affe21 | - | - |
| pdf/export/export.go@PDFName | - | no | - | - | - |
| pdf/export/export.go@Title | github.com/treporting/tools/pdf/export.Title | yes | c0b14251 | - | - |
| pdf/export/export.go@Zip | github.com/treporting/tools/pdf/export.Zip | yes | b327e659 | - | - |
| pdf/export/export.go@ZipName | - | no | - | - | - |
| pdf/export/page.go@Page | github.com/treporting/tools/pdf/export.Page | yes | 895d1896 | - | - |
| pdf/export/page.go@Wrap | - | no | - | - | - |
| pdf/export/page.go@addresses.Transform | github.com/treporting/tools/pdf/export.addresses.Transform | yes | dd647102 | - | - |
| pdf/export/page.go@letter | - | no | - | - | - |
| pdf/export/sources.go@Git.Commit | github.com/treporting/tools/pdf/export.Git.Commit | yes | 2152645a | - | - |
| pdf/export/sources.go@Git.Date | github.com/treporting/tools/pdf/export.Git.Date | yes | 114c2efa | - | - |
| pdf/export/sources.go@Git.Revision | github.com/treporting/tools/pdf/export.Git.Revision | yes | a81b28e9 | - | - |
| pdf/export/sources.go@Git.Show | - | no | - | - | - |
| pdf/export/sources.go@NewPrinter | github.com/treporting/tools/pdf/export.NewPrinter | yes | f1fe5909 | - | - |
| pdf/export/sources.go@Printer.Close | github.com/treporting/tools/pdf/export.(*Printer).Close | yes | 0beed62f | - | - |
| pdf/export/sources.go@Printer.Print | github.com/treporting/tools/pdf/export.(*Printer).Print | yes | 427fda8b | - | - |
| pdf/export/sources.go@git | github.com/treporting/tools/pdf/export.git | yes | 77e3ee40 | - | - |

## reportcheck

- Binary: reportcheck (reportcheck/cmd/reportcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| reportcheck/check/check.go@Check | github.com/treporting/tools/reportcheck/check.Check | yes | 5b10194d | - | - |
| reportcheck/check/check.go@Output.Name | - | no | - | - | - |
| reportcheck/check/check.go@Output.Path | github.com/treporting/tools/reportcheck/check.Output.Path | yes | 7c5e5f9c | - | - |
| reportcheck/check/check.go@ReadOutputs | github.com/treporting/tools/reportcheck/check.ReadOutputs | yes | 9bcbdb17 | - | - |
| reportcheck/check/check.go@SubsystemOf | github.com/treporting/tools/reportcheck/check.SubsystemOf | yes | 5c893540 | - | - |
| reportcheck/check/check.go@Subsystems | github.com/treporting/tools/reportcheck/check.Subsystems | yes | e82c6ba0 | - | - |
| reportcheck/check/check.go@headings | github.com/treporting/tools/reportcheck/check.headings | yes | 1cbd4c0a | - | - |
| reportcheck/check/check.go@inOriginals | - | no | - | - | - |
| reportcheck/check/check.go@moduleOf | github.com/treporting/tools/reportcheck/check.moduleOf | yes | 687563f2 | - | - |
| reportcheck/check/check.go@ofSubsystem | github.com/treporting/tools/reportcheck/check.ofSubsystem | yes | 0b5de303 | - | - |
| reportcheck/check/check.go@skipped | github.com/treporting/tools/reportcheck/check.skipped | yes | 0a1a48e5 | - | - |
| reportcheck/check/check.go@sourceOf | github.com/treporting/tools/reportcheck/check.sourceOf | yes | 944ed2ea | - | - |
| reportcheck/cmd/reportcheck/main.go@fail | main.fail | yes | 11ba7c5b | - | - |
| reportcheck/cmd/reportcheck/main.go@main | main.main | yes | c4b969ac | - | - |
| sbom/create/create.go@Differ | - | no | - | - | - |
| sbom/create/create.go@History | - | no | - | - | - |
| sbom/create/create.go@Label | - | no | - | - | - |
| sbom/create/create.go@Markdown | - | no | - | - | - |
| sbom/create/create.go@Once | - | no | - | - | - |
| sbom/create/create.go@Own | - | no | - | - | - |
| sbom/create/create.go@Row | - | no | - | - | - |
| sbom/create/create.go@Table | - | no | - | - | - |
| sbom/create/create.go@cell | - | no | - | - | - |
| sbom/create/create.go@cells | - | no | - | - | - |
| sbom/create/documents.go@Entry | - | no | - | - | - |
| sbom/create/documents.go@EntryOf | - | no | - | - | - |
| sbom/create/documents.go@Hash | - | no | - | - | - |
| sbom/create/documents.go@Next | - | no | - | - | - |
| sbom/create/documents.go@Version | - | no | - | - | - |
| sbom/create/documents.go@VersionOf | - | no | - | - | - |
| sbom/create/documents.go@entry | - | no | - | - | - |
| sbom/create/licence.go@Given | - | no | - | - | - |
| sbom/create/licence.go@Licence | - | no | - | - | - |
| sbom/create/licence.go@holdsAll | - | no | - | - | - |
| sbom/create/licence.go@holdsAny | - | no | - | - | - |
| sbom/create/licence.go@identifier | - | no | - | - | - |
| sbom/create/licence.go@spdxForm | - | no | - | - | - |
| sbom/create/originals.go@ApkOriginal | - | no | - | - | - |
| sbom/create/originals.go@GoListOriginal | github.com/treporting/tools/sbom/create.GoListOriginal | yes | be92e41b | - | - |
| sbom/create/originals.go@LockOriginal | github.com/treporting/tools/sbom/create.LockOriginal | yes | d0cc7a55 | - | - |
| sbom/create/originals.go@OriginalYAML | - | no | - | - | - |
| sbom/create/originals.go@Store | - | no | - | - | - |
| sbom/create/originals.go@dashes | github.com/treporting/tools/sbom/create.dashes | yes | 9c1611b1 | - | - |
| sbom/create/originals.go@in | github.com/treporting/tools/sbom/create.in | yes | 5f3e8e07 | - | - |
| sbom/create/originals.go@slug | github.com/treporting/tools/sbom/create.slug | yes | 3465d3f0 | - | - |
| sbom/create/sources.go@ApkInstalled | - | no | - | - | - |
| sbom/create/sources.go@ApkPackages | - | no | - | - | - |
| sbom/create/sources.go@DirsWith | - | no | - | - | - |
| sbom/create/sources.go@GoEnv | - | no | - | - | - |
| sbom/create/sources.go@GoList | - | no | - | - | - |
| sbom/create/sources.go@GoModules | - | no | - | - | - |
| sbom/create/sources.go@LicenceIn | - | no | - | - | - |
| sbom/create/sources.go@NpmPackages | - | no | - | - | - |
| sbom/create/sources.go@Stdlib | - | no | - | - | - |
| sbom/create/sources.go@licenceFile | - | no | - | - | - |
| sbom/create/sources.go@run | - | no | - | - | - |

## approvalcheck

- Binary: approvalcheck (review/cmd/approvalcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| review/approval/approval.go@Check | - | no | - | - | - |
| review/approval/approval.go@CheckWithAbove | github.com/treporting/tools/review/approval.CheckWithAbove | yes | e500f294 | - | - |
| review/approval/approval.go@Finding.String | github.com/treporting/tools/review/approval.Finding.String | yes | 6395c9bd | - | - |
| review/approval/approval.go@approvedDocuments | github.com/treporting/tools/review/approval.approvedDocuments | yes | a7a784f0 | - | - |
| review/approval/approval.go@approvedRequirements | github.com/treporting/tools/review/approval.approvedRequirements | yes | eff53782 | - | - |
| review/approval/approval.go@attributesForX | github.com/treporting/tools/review/approval.attributesForX | yes | 18a34584 | - | - |
| review/approval/approval.go@blobHash | github.com/treporting/tools/review/approval.blobHash | yes | df6b7ddf | - | - |
| review/approval/approval.go@changedDocuments | github.com/treporting/tools/review/approval.changedDocuments | yes | d13f13e9 | - | - |
| review/approval/approval.go@checkReview | github.com/treporting/tools/review/approval.checkReview | yes | dada783d | - | - |
| review/approval/approval.go@checkVersions | github.com/treporting/tools/review/approval.checkVersions | yes | f3943d42 | - | - |
| review/approval/approval.go@checked | - | no | - | - | - |
| review/approval/approval.go@criteriaFile | - | no | - | - | - |
| review/approval/approval.go@documentEntries | github.com/treporting/tools/review/approval.documentEntries | yes | 201ca8a2 | - | - |
| review/approval/approval.go@findX | github.com/treporting/tools/review/approval.findX | yes | 1456f17c | - | - |
| review/approval/approval.go@firstApprovals | github.com/treporting/tools/review/approval.firstApprovals | yes | ef8b37c5 | - | - |
| review/approval/approval.go@heldAt | - | no | - | - | - |
| review/approval/approval.go@inFiles | - | no | - | - | - |
| review/approval/approval.go@itemsOf | github.com/treporting/tools/review/approval.itemsOf | yes | 1b15b4b4 | - | - |
| review/approval/approval.go@keep | github.com/treporting/tools/review/approval.keep | yes | 7337a8c5 | - | - |
| review/approval/approval.go@lastReviews | github.com/treporting/tools/review/approval.lastReviews | yes | 57afa4ba | - | - |
| review/approval/approval.go@object.attributes | github.com/treporting/tools/review/approval.object.attributes | yes | 6e545349 | - | - |
| review/approval/approval.go@reviews.of | github.com/treporting/tools/review/approval.reviews.of | yes | 5c8c6102 | - | - |
| review/approval/approval.go@scoped | github.com/treporting/tools/review/approval.scoped | yes | 4534d42b | - | - |
| review/approval/approval.go@xOf | github.com/treporting/tools/review/approval.xOf | yes | 4ec0ba1a | - | - |
| review/cmd/approvalcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| review/cmd/approvalcheck/main.go@main | main.main | yes | 9f2ae8f9 | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | github.com/treporting/tools/review.ExecGit.Changed | yes | e9ea21b5 | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | github.com/treporting/tools/review.ExecGit.FileCommits | yes | 6f94c02c | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | github.com/treporting/tools/review.ExecGit.Renames | yes | 899f0bb7 | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | github.com/treporting/tools/review.ExecGit.Show | yes | 1d0edba8 | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | - | no | - | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | github.com/treporting/tools/review.(*Index).Files | yes | 613afdae | - | - |
| review/objects.go@Index.FilesOf | github.com/treporting/tools/review.(*Index).FilesOf | yes | ce6d9684 | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | - | no | - | - | - |

## reviewcheck

- Binary: reviewcheck (review/cmd/reviewcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| review/check/check.go@Check | github.com/treporting/tools/review/check.Check | yes | 7730cc59 | - | - |
| review/check/check.go@Finding.String | github.com/treporting/tools/review/check.Finding.String | yes | dc8d8602 | - | - |
| review/check/check.go@Judgement.UnmarshalYAML | github.com/treporting/tools/review/check.(*Judgement).UnmarshalYAML | yes | 77f3e879 | - | - |
| review/check/check.go@Results | github.com/treporting/tools/review/check.Results | yes | 2b9e9e3d | - | - |
| review/check/check.go@Review.fileOf | - | no | - | - | - |
| review/check/check.go@authorsOf | github.com/treporting/tools/review/check.authorsOf | yes | 2641d981 | - | - |
| review/check/check.go@checkAuthors | github.com/treporting/tools/review/check.checkAuthors | yes | 7de24d7a | - | - |
| review/check/check.go@checkCompleted | github.com/treporting/tools/review/check.checkCompleted | yes | 81dd4a4c | - | - |
| review/check/check.go@checkCriteria | github.com/treporting/tools/review/check.checkCriteria | yes | 2851395c | - | - |
| review/check/check.go@checkFile | github.com/treporting/tools/review/check.checkFile | yes | c5464d20 | - | - |
| review/check/check.go@checkJudgement | github.com/treporting/tools/review/check.checkJudgement | yes | e540ac4c | - | - |
| review/check/check.go@checkResult | github.com/treporting/tools/review/check.checkResult | yes | 219753d2 | - | - |
| review/check/check.go@checkVerdict | - | no | - | - | - |
| review/check/check.go@criteriaKeys | github.com/treporting/tools/review/check.criteriaKeys | yes | d3595140 | - | - |
| review/check/check.go@objectAt | github.com/treporting/tools/review/check.objectAt | yes | 5bee92ce | - | - |
| review/cmd/reviewcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| review/cmd/reviewcheck/main.go@main | main.main | yes | 2ba5753d | - | - |
| review/git.go@ExecGit.Authors | github.com/treporting/tools/review.ExecGit.Authors | yes | 5aeddb12 | - | - |
| review/git.go@ExecGit.Changed | github.com/treporting/tools/review.ExecGit.Changed | yes | e9ea21b5 | - | - |
| review/git.go@ExecGit.CommitExists | github.com/treporting/tools/review.ExecGit.CommitExists | yes | 48c622ee | - | - |
| review/git.go@ExecGit.FileCommits | github.com/treporting/tools/review.ExecGit.FileCommits | yes | 6f94c02c | - | - |
| review/git.go@ExecGit.IsMerge | github.com/treporting/tools/review.ExecGit.IsMerge | yes | 76b555ab | - | - |
| review/git.go@ExecGit.Parent | github.com/treporting/tools/review.ExecGit.Parent | yes | 09dcc0ed | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | github.com/treporting/tools/review.ExecGit.Show | yes | 1d0edba8 | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | - | no | - | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | - | no | - | - | - |

## reviewskeleton

- Binary: reviewskeleton (review/cmd/reviewskeleton)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| review/cmd/reviewskeleton/main.go@main | main.main | yes | 4e8d8893 | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | github.com/treporting/tools/review.ExecGit.FileCommits | yes | 6f94c02c | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | github.com/treporting/tools/review.ExecGit.Short | yes | 5de74606 | - | - |
| review/git.go@ExecGit.Show | github.com/treporting/tools/review.ExecGit.Show | yes | 1d0edba8 | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | - | no | - | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | - | no | - | - | - |
| review/skeleton/skeleton.go@Make | github.com/treporting/tools/review/skeleton.Make | yes | d9f7f806 | - | - |
| review/skeleton/skeleton.go@criteriaOf | github.com/treporting/tools/review/skeleton.criteriaOf | yes | e1b56820 | - | - |
| review/skeleton/skeleton.go@fileNeeded | - | no | - | - | - |
| review/skeleton/skeleton.go@fileOf | github.com/treporting/tools/review/skeleton.fileOf | yes | 76f32b32 | - | - |
| review/skeleton/skeleton.go@levelOf | github.com/treporting/tools/review/skeleton.levelOf | yes | 6bdc313a | - | - |

## rulesetcheck

- Binary: rulesetcheck (ruleset/cmd/rulesetcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| ruleset/check/check.go@Check | github.com/treporting/tools/ruleset/check.Check | yes | 048af0b2 | - | - |
| ruleset/check/check.go@Client.get | github.com/treporting/tools/ruleset/check.Client.get | yes | 061a25cf | - | - |
| ruleset/check/check.go@Finding.String | github.com/treporting/tools/ruleset/check.Finding.String | yes | 7ac37a39 | - | - |
| ruleset/check/check.go@compact | - | no | - | - | - |
| ruleset/check/check.go@compareRules | github.com/treporting/tools/ruleset/check.compareRules | yes | 64106ff9 | - | - |
| ruleset/cmd/rulesetcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| ruleset/cmd/rulesetcheck/main.go@main | main.main | yes | 0d99b780 | - | - |

## sbom

- Binary: sbom (sbom/cmd/sbom)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| sbom/cmd/sbom/main.go@apkPackages | main.apkPackages | yes | 25d1264f | - | - |
| sbom/cmd/sbom/main.go@checkSbom | main.checkSbom | yes | 50ce35c4 | - | - |
| sbom/cmd/sbom/main.go@commit | main.commit | yes | d56d8638 | - | - |
| sbom/cmd/sbom/main.go@delivered | main.delivered | yes | d58bcc79 | - | - |
| sbom/cmd/sbom/main.go@fail | main.fail | yes | 0491b040 | - | - |
| sbom/cmd/sbom/main.go@goPackages | main.goPackages | yes | a9b5b49e | - | - |
| sbom/cmd/sbom/main.go@images.Set | main.(*images).Set | yes | 472c57e6 | - | - |
| sbom/cmd/sbom/main.go@images.String | main.(*images).String | yes | e9932216 | - | - |
| sbom/cmd/sbom/main.go@main | main.main | yes | 143b393e | - | - |
| sbom/cmd/sbom/main.go@npmPackages | main.npmPackages | yes | 1c48add1 | - | - |
| sbom/cmd/sbom/main.go@stdlib | main.stdlib | yes | f047ef81 | - | - |
| sbom/cmd/sbom/main.go@storeOriginals | main.storeOriginals | yes | e2ce96cb | - | - |
| sbom/cmd/sbom/main.go@version | main.version | yes | 4c6ad5eb | - | - |
| sbom/create/create.go@Differ | github.com/treporting/tools/sbom/create.Differ | yes | b3f7ead9 | - | - |
| sbom/create/create.go@History | github.com/treporting/tools/sbom/create.History | yes | 22006cc1 | - | - |
| sbom/create/create.go@Label | github.com/treporting/tools/sbom/create.Label | yes | 9ebfe912 | - | - |
| sbom/create/create.go@Markdown | github.com/treporting/tools/sbom/create.Markdown | yes | d260a5d5 | - | - |
| sbom/create/create.go@Once | - | no | - | - | - |
| sbom/create/create.go@Own | - | no | - | - | - |
| sbom/create/create.go@Row | github.com/treporting/tools/sbom/create.Row | yes | 6021e396 | - | - |
| sbom/create/create.go@Table | github.com/treporting/tools/sbom/create.Table | yes | 70a6ae21 | - | - |
| sbom/create/create.go@cell | - | no | - | - | - |
| sbom/create/create.go@cells | github.com/treporting/tools/sbom/create.cells | yes | 6c39c755 | - | - |
| sbom/create/documents.go@Entry | - | no | - | - | - |
| sbom/create/documents.go@EntryOf | github.com/treporting/tools/sbom/create.EntryOf | yes | 270bae0b | - | - |
| sbom/create/documents.go@Hash | github.com/treporting/tools/sbom/create.Hash | yes | f7be713f | - | - |
| sbom/create/documents.go@Next | github.com/treporting/tools/sbom/create.Next | yes | 17f99770 | - | - |
| sbom/create/documents.go@Version | - | no | - | - | - |
| sbom/create/documents.go@VersionOf | github.com/treporting/tools/sbom/create.VersionOf | yes | a616821d | - | - |
| sbom/create/documents.go@entry | github.com/treporting/tools/sbom/create.entry | yes | bad71e16 | - | - |
| sbom/create/licence.go@Given | github.com/treporting/tools/sbom/create.Given | yes | daa8c4c3 | - | - |
| sbom/create/licence.go@Licence | github.com/treporting/tools/sbom/create.Licence | yes | ce31e5bd | - | - |
| sbom/create/licence.go@holdsAll | github.com/treporting/tools/sbom/create.holdsAll | yes | b4bf39d8 | - | - |
| sbom/create/licence.go@holdsAny | github.com/treporting/tools/sbom/create.holdsAny | yes | c556eee5 | - | - |
| sbom/create/licence.go@identifier | github.com/treporting/tools/sbom/create.identifier | yes | 23040a8c | - | - |
| sbom/create/licence.go@spdxForm | github.com/treporting/tools/sbom/create.spdxForm | yes | ec0fdb3e | - | - |
| sbom/create/originals.go@ApkOriginal | - | no | - | - | - |
| sbom/create/originals.go@GoListOriginal | github.com/treporting/tools/sbom/create.GoListOriginal | yes | be92e41b | - | - |
| sbom/create/originals.go@LockOriginal | github.com/treporting/tools/sbom/create.LockOriginal | yes | d0cc7a55 | - | - |
| sbom/create/originals.go@OriginalYAML | github.com/treporting/tools/sbom/create.OriginalYAML | yes | 92435c99 | - | - |
| sbom/create/originals.go@Store | github.com/treporting/tools/sbom/create.Store | yes | ee378c91 | - | - |
| sbom/create/originals.go@dashes | github.com/treporting/tools/sbom/create.dashes | yes | 9c1611b1 | - | - |
| sbom/create/originals.go@in | github.com/treporting/tools/sbom/create.in | yes | 5f3e8e07 | - | - |
| sbom/create/originals.go@slug | github.com/treporting/tools/sbom/create.slug | yes | 3465d3f0 | - | - |
| sbom/create/sources.go@ApkInstalled | - | no | - | - | - |
| sbom/create/sources.go@ApkPackages | github.com/treporting/tools/sbom/create.ApkPackages | yes | 26f36ff1 | - | - |
| sbom/create/sources.go@DirsWith | github.com/treporting/tools/sbom/create.DirsWith | yes | ac068e26 | - | - |
| sbom/create/sources.go@GoEnv | github.com/treporting/tools/sbom/create.GoEnv | yes | c9631fae | - | - |
| sbom/create/sources.go@GoList | github.com/treporting/tools/sbom/create.GoList | yes | 789d3343 | - | - |
| sbom/create/sources.go@GoModules | github.com/treporting/tools/sbom/create.GoModules | yes | b2d42a65 | - | - |
| sbom/create/sources.go@LicenceIn | github.com/treporting/tools/sbom/create.LicenceIn | yes | 9adb50ba | - | - |
| sbom/create/sources.go@NpmPackages | github.com/treporting/tools/sbom/create.NpmPackages | yes | 098ba498 | - | - |
| sbom/create/sources.go@Stdlib | - | no | - | - | - |
| sbom/create/sources.go@licenceFile | - | no | - | - | - |
| sbom/create/sources.go@run | github.com/treporting/tools/sbom/create.run | yes | 912522ff | - | - |

## schemacheck

- Binary: schemacheck (schema/cmd/schemacheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| schema/check/check.go@Check | - | no | - | - | - |
| schema/check/check.go@CheckWithAbove | github.com/treporting/tools/schema/check.CheckWithAbove | yes | 467e4d67 | - | - |
| schema/check/check.go@Files | github.com/treporting/tools/schema/check.Files | yes | 4b29bba6 | - | - |
| schema/check/check.go@Finding.String | github.com/treporting/tools/schema/check.Finding.String | yes | e13a56d2 | - | - |
| schema/check/check.go@bothFindings | github.com/treporting/tools/schema/check.bothFindings | yes | eb68e8e5 | - | - |
| schema/check/check.go@compile | github.com/treporting/tools/schema/check.compile | yes | 785c3424 | - | - |
| schema/check/check.go@sortedKeys | - | no | - | - | - |
| schema/cmd/schemacheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| schema/cmd/schemacheck/main.go@main | main.main | yes | 79c63cd9 | - | - |

## testreport

- Binary: testreport (testreport/cmd/testreport)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| annotation/check/check.go@Check | - | no | - | - | - |
| annotation/check/check.go@Find | github.com/treporting/tools/annotation/check.Find | yes | 1b830a85 | - | - |
| annotation/check/check.go@Finding.String | - | no | - | - | - |
| annotation/check/check.go@Kinds.kindOf | github.com/treporting/tools/annotation/check.Kinds.kindOf | yes | 5a8f325c | - | - |
| annotation/check/check.go@ReadKinds | - | no | - | - | - |
| annotation/check/check.go@Refines | - | no | - | - | - |
| annotation/check/check.go@Unversioned | - | no | - | - | - |
| annotation/check/check.go@fileOf | - | no | - | - | - |
| annotation/check/check.go@isData | github.com/treporting/tools/annotation/check.isData | yes | a935bfb1 | - | - |
| annotation/check/check.go@named | github.com/treporting/tools/annotation/check.named | yes | eff29ad7 | - | - |
| annotation/check/check.go@objectIn | - | no | - | - | - |
| annotation/check/check.go@sameKey | - | no | - | - | - |
| annotation/check/check.go@splitKey | - | no | - | - | - |
| annotation/check/check.go@status | - | no | - | - | - |
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | - | no | - | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | - | no | - | - | - |
| review/git.go@ExecGit.run | - | no | - | - | - |
| review/objects.go@Index.FileFrom | - | no | - | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | - | no | - | - | - |
| review/objects.go@NewIndex | - | no | - | - | - |
| review/objects.go@ObjectIn | - | no | - | - | - |
| review/objects.go@RepoAt | - | no | - | - | - |
| review/objects.go@commonFolders | - | no | - | - | - |
| sbom/create/create.go@Differ | - | no | - | - | - |
| sbom/create/create.go@History | - | no | - | - | - |
| sbom/create/create.go@Label | - | no | - | - | - |
| sbom/create/create.go@Markdown | - | no | - | - | - |
| sbom/create/create.go@Once | - | no | - | - | - |
| sbom/create/create.go@Own | - | no | - | - | - |
| sbom/create/create.go@Row | - | no | - | - | - |
| sbom/create/create.go@Table | - | no | - | - | - |
| sbom/create/create.go@cell | - | no | - | - | - |
| sbom/create/create.go@cells | - | no | - | - | - |
| sbom/create/documents.go@Entry | - | no | - | - | - |
| sbom/create/documents.go@EntryOf | github.com/treporting/tools/sbom/create.EntryOf | yes | 270bae0b | - | - |
| sbom/create/documents.go@Hash | github.com/treporting/tools/sbom/create.Hash | yes | f7be713f | - | - |
| sbom/create/documents.go@Next | github.com/treporting/tools/sbom/create.Next | yes | 17f99770 | - | - |
| sbom/create/documents.go@Version | - | no | - | - | - |
| sbom/create/documents.go@VersionOf | github.com/treporting/tools/sbom/create.VersionOf | yes | a616821d | - | - |
| sbom/create/documents.go@entry | github.com/treporting/tools/sbom/create.entry | yes | bad71e16 | - | - |
| sbom/create/licence.go@Given | - | no | - | - | - |
| sbom/create/licence.go@Licence | - | no | - | - | - |
| sbom/create/licence.go@holdsAll | - | no | - | - | - |
| sbom/create/licence.go@holdsAny | - | no | - | - | - |
| sbom/create/licence.go@identifier | - | no | - | - | - |
| sbom/create/licence.go@spdxForm | - | no | - | - | - |
| sbom/create/originals.go@ApkOriginal | - | no | - | - | - |
| sbom/create/originals.go@GoListOriginal | - | no | - | - | - |
| sbom/create/originals.go@LockOriginal | - | no | - | - | - |
| sbom/create/originals.go@OriginalYAML | github.com/treporting/tools/sbom/create.OriginalYAML | yes | 92435c99 | - | - |
| sbom/create/originals.go@Store | github.com/treporting/tools/sbom/create.Store | yes | ee378c91 | - | - |
| sbom/create/originals.go@dashes | - | no | - | - | - |
| sbom/create/originals.go@in | - | no | - | - | - |
| sbom/create/originals.go@slug | - | no | - | - | - |
| sbom/create/sources.go@ApkInstalled | - | no | - | - | - |
| sbom/create/sources.go@ApkPackages | - | no | - | - | - |
| sbom/create/sources.go@DirsWith | - | no | - | - | - |
| sbom/create/sources.go@GoEnv | - | no | - | - | - |
| sbom/create/sources.go@GoList | - | no | - | - | - |
| sbom/create/sources.go@GoModules | - | no | - | - | - |
| sbom/create/sources.go@LicenceIn | - | no | - | - | - |
| sbom/create/sources.go@NpmPackages | - | no | - | - | - |
| sbom/create/sources.go@Stdlib | - | no | - | - | - |
| sbom/create/sources.go@licenceFile | - | no | - | - | - |
| sbom/create/sources.go@run | - | no | - | - | - |
| testreport/cmd/testreport/main.go@commit | main.commit | yes | d56d8638 | - | - |
| testreport/cmd/testreport/main.go@fail | main.fail | yes | 0491b040 | - | - |
| testreport/cmd/testreport/main.go@gitFiles | main.gitFiles | yes | eb187a1b | - | - |
| testreport/cmd/testreport/main.go@lines | main.lines | yes | d9eafbf8 | - | - |
| testreport/cmd/testreport/main.go@list.Set | main.(*list).Set | yes | 582b006e | - | - |
| testreport/cmd/testreport/main.go@list.String | main.(*list).String | yes | bbac04ab | - | - |
| testreport/cmd/testreport/main.go@main | main.main | yes | abc317ff | - | - |
| testreport/cmd/testreport/main.go@reported | - | no | - | - | - |
| testreport/cmd/testreport/main.go@runner | - | no | - | - | - |
| testreport/cmd/testreport/main.go@storeJUnits | main.storeJUnits | yes | fbe65eb4 | - | - |
| testreport/cmd/testreport/main.go@version | main.version | yes | 4c6ad5eb | - | - |
| testreport/write/read.go@ModuleOf | github.com/treporting/tools/testreport/write.ModuleOf | yes | 853161da | - | - |
| testreport/write/read.go@ReadJUnit | github.com/treporting/tools/testreport/write.ReadJUnit | yes | 3029cf72 | - | - |
| testreport/write/read.go@ReadLevel | github.com/treporting/tools/testreport/write.ReadLevel | yes | bd97e9e9 | - | - |
| testreport/write/read.go@ReadProcedures | github.com/treporting/tools/testreport/write.ReadProcedures | yes | 327289b3 | - | - |
| testreport/write/read.go@ReadTestcases | github.com/treporting/tools/testreport/write.ReadTestcases | yes | 29a3ba17 | - | - |
| testreport/write/read.go@inFile | github.com/treporting/tools/testreport/write.inFile | yes | 5e79ea3a | - | - |
| testreport/write/read.go@matched | github.com/treporting/tools/testreport/write.matched | yes | 8a494332 | - | - |
| testreport/write/read.go@moduleIn | github.com/treporting/tools/testreport/write.moduleIn | yes | fc7a7ea0 | - | - |
| testreport/write/read.go@suite | github.com/treporting/tools/testreport/write.suite | yes | 99138f8e | - | - |
| testreport/write/report.go@Flags | - | no | - | - | - |
| testreport/write/report.go@History | github.com/treporting/tools/testreport/write.History | yes | 46bb0129 | - | - |
| testreport/write/report.go@Markdown | github.com/treporting/tools/testreport/write.Markdown | yes | 00d1ec11 | - | - |
| testreport/write/report.go@RanWith | github.com/treporting/tools/testreport/write.RanWith | yes | 5641d7e2 | - | - |
| testreport/write/report.go@Row | github.com/treporting/tools/testreport/write.Row | yes | 359ffecf | - | - |
| testreport/write/report.go@cell | - | no | - | - | - |
| testreport/write/report.go@deviations | github.com/treporting/tools/testreport/write.deviations | yes | 9172f356 | - | - |
| testreport/write/report.go@environment | github.com/treporting/tools/testreport/write.environment | yes | 9c8e89b6 | - | - |
| testreport/write/report.go@execution | github.com/treporting/tools/testreport/write.execution | yes | 1847491e | - | - |
| testreport/write/report.go@holds | - | no | - | - | - |
| testreport/write/report.go@implementation | github.com/treporting/tools/testreport/write.implementation | yes | 015b5b29 | - | - |
| testreport/write/report.go@oneLine | github.com/treporting/tools/testreport/write.oneLine | yes | 1d26c5ad | - | - |
| testreport/write/report.go@open | github.com/treporting/tools/testreport/write.open | yes | b29a813c | - | - |
| testreport/write/report.go@originals | github.com/treporting/tools/testreport/write.originals | yes | ba598236 | - | - |
| testreport/write/report.go@rows | github.com/treporting/tools/testreport/write.rows | yes | f97d110b | - | - |
| testreport/write/report.go@same | github.com/treporting/tools/testreport/write.same | yes | 9ba74ec0 | - | - |
| testreport/write/report.go@specification | github.com/treporting/tools/testreport/write.specification | yes | fab535d2 | - | - |
| testreport/write/report.go@testcaseKey | github.com/treporting/tools/testreport/write.testcaseKey | yes | c141be90 | - | - |
| testreport/write/report.go@verdicts | github.com/treporting/tools/testreport/write.verdicts | yes | 2566795a | - | - |
| testreport/write/report.go@worse | - | no | - | - | - |

## testscope

- Binary: testscope (testscope/cmd/testscope)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| testscope/cmd/testscope/main.go@main | main.main | yes | 689ad48d | - | - |
| testscope/scope/scope.go@Find | github.com/treporting/tools/testscope/scope.Find | yes | bbd739f5 | - | - |
| testscope/scope/scope.go@changedFiles | github.com/treporting/tools/testscope/scope.changedFiles | yes | 34394090 | - | - |
| testscope/scope/scope.go@dependsOn | - | no | - | - | - |
| testscope/scope/scope.go@dotted | - | no | - | - | - |
| testscope/scope/scope.go@hasGo | github.com/treporting/tools/testscope/scope.hasGo | yes | 2dac9184 | - | - |
| testscope/scope/scope.go@importers | github.com/treporting/tools/testscope/scope.importers | yes | 801d5deb | - | - |
| testscope/scope/scope.go@innermost | github.com/treporting/tools/testscope/scope.innermost | yes | d90bb978 | - | - |
| testscope/scope/scope.go@layout | github.com/treporting/tools/testscope/scope.layout | yes | b02942a4 | - | - |
| testscope/scope/scope.go@lines | github.com/treporting/tools/testscope/scope.lines | yes | 7a0b9025 | - | - |
| testscope/scope/scope.go@list | github.com/treporting/tools/testscope/scope.list | yes | 745d75b7 | - | - |
| testscope/scope/scope.go@touched | github.com/treporting/tools/testscope/scope.touched | yes | 99c13ccf | - | - |
| testscope/scope/scope.go@within | - | no | - | - | - |

## testtagcheck

- Binary: testtagcheck (testtag/cmd/testtagcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| testtag/check/check.go@Check | github.com/treporting/tools/testtag/check.Check | yes | bd3eba61 | - | - |
| testtag/check/check.go@names | github.com/treporting/tools/testtag/check.names | yes | 2947b19e | - | - |
| testtag/check/check.go@namesALevel | github.com/treporting/tools/testtag/check.namesALevel | yes | 48805776 | - | - |
| testtag/cmd/testtagcheck/main.go@main | main.main | yes | f8a4b26c | - | - |

## uplinkcheck

- Binary: uplinkcheck (uplink/cmd/uplinkcheck)
- Go go1.25.0, linux/amd64, commit 0c4803d

| Function | Symbol | In binary | Hash | Called by tests | Statements |
|---|---|---|---|---|---|
| review/git.go@ExecGit.Authors | - | no | - | - | - |
| review/git.go@ExecGit.Changed | - | no | - | - | - |
| review/git.go@ExecGit.CommitExists | - | no | - | - | - |
| review/git.go@ExecGit.FileCommits | - | no | - | - | - |
| review/git.go@ExecGit.IsMerge | - | no | - | - | - |
| review/git.go@ExecGit.Parent | - | no | - | - | - |
| review/git.go@ExecGit.Renames | - | no | - | - | - |
| review/git.go@ExecGit.Short | - | no | - | - | - |
| review/git.go@ExecGit.Show | - | no | - | - | - |
| review/git.go@ExecGit.run | github.com/treporting/tools/review.ExecGit.run | yes | 4ffc7119 | - | - |
| review/objects.go@Index.FileFrom | github.com/treporting/tools/review.(*Index).FileFrom | yes | c1764129 | - | - |
| review/objects.go@Index.FileOf | - | no | - | - | - |
| review/objects.go@Index.Files | - | no | - | - | - |
| review/objects.go@Index.FilesOf | - | no | - | - | - |
| review/objects.go@Index.Keys | - | no | - | - | - |
| review/objects.go@IndexAt | github.com/treporting/tools/review.IndexAt | yes | e5d8640d | - | - |
| review/objects.go@NewIndex | github.com/treporting/tools/review.NewIndex | yes | d65a25b3 | - | - |
| review/objects.go@ObjectIn | github.com/treporting/tools/review.ObjectIn | yes | 2cbf94f7 | - | - |
| review/objects.go@RepoAt | github.com/treporting/tools/review.RepoAt | yes | 77d2e32a | - | - |
| review/objects.go@commonFolders | github.com/treporting/tools/review.commonFolders | yes | d06ac4c1 | - | - |
| uplink/check/check.go@Check | - | no | - | - | - |
| uplink/check/check.go@CheckWithAbove | github.com/treporting/tools/uplink/check.CheckWithAbove | yes | 667b53dd | - | - |
| uplink/check/check.go@Finding.String | github.com/treporting/tools/uplink/check.Finding.String | yes | 11eecd84 | - | - |
| uplink/check/check.go@loader | - | no | - | - | - |
| uplink/check/check.go@objects | github.com/treporting/tools/uplink/check.objects | yes | aace180d | - | - |
| uplink/check/check.go@status | github.com/treporting/tools/uplink/check.status | yes | e526017a | - | - |
| uplink/check/parts.go@Parts | github.com/treporting/tools/uplink/check.Parts | yes | 5d40fce6 | - | - |
| uplink/check/parts.go@name | github.com/treporting/tools/uplink/check.name | yes | f9f762ff | - | - |
| uplink/cmd/uplinkcheck/main.go@fail | main.fail | yes | 0491b040 | - | - |
| uplink/cmd/uplinkcheck/main.go@main | main.main | yes | 6cf45306 | - | - |

## Change history

| Version | Date | Change | Reason | By |
|---|---|---|---|---|
| 1.1.1 | 2026-11-20 | - | #37 | objectcode 2b5bcb5 |
| 2.1.1 | 2026-11-24 | T048.0 | #65 | objectcode 34ce1b3 |
| 3.1.1 | 2026-11-30 | T049.0 | #78 | objectcode 829eab6 |
| 4.1.1 | 2026-12-15 | T051.0 | #87 | objectcode 3a3ae3a |
| 5.1.1 | 2026-12-15 | T051.1 | #101 | objectcode 62f96d3 |
| 6.1.1 | 2026-12-15 | T051.2 | #106 | objectcode ebd1959 |
| 7.1.1 | 2026-12-16 | T051.3 | #111 | objectcode 562e7f7 |
| 8.1.1 | 2026-12-16 | T051.4 | #115 | objectcode e16559f |
| 9.1.1 | 2026-12-19 | T051.5 | #124 | objectcode e6bb6a2 |
| 10.1.1 | 2026-12-21 | T052.0 | #131 | objectcode ef40ded |
| 11.1.1 | 2026-12-23 | T052.1 | #157 | objectcode 8761fea |
| 12.1.1 | 2026-12-24 | T052.2 | #170 | objectcode 0c4803d |
