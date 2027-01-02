# 0018. 画像生成の --prompt で文と YAML ファイルの両方を受け付ける

- Date: 2027-01-02
- Status: Accepted

## Context

画像生成では位置引数にプロンプトの文を渡せるが、同じ文を `--prompt` に渡すとファイル名として扱われ、読み込みに失敗していた。一方、既存の呼び出しでは拡張子にかかわらず `--prompt` で YAML ファイルを指定できる。ファイルの読み込み失敗をすべて文として扱うと、設定を適用せずファイル名を WebUI に送ってしまう。

## Decision

`txt2img`・`img2img`・`hires` で、生成パラメーターと既定のネガティブプロンプトは `--params` の YAML ファイルで指定できる。`--prompt` はプロンプトの文または単一の YAML ファイルを受け付ける。

既存のファイルを優先し、読めない場合や YAML が壊れている場合は生成しない。`.yaml`・`.yml` で終わる値もファイル指定とし、存在しなければエラーにする。それ以外でファイルがなければ、値をそのまま文として使う。

位置引数の文は `--prompt` より優先する。ネガティブプロンプトは `--negative`、プロンプトファイルの空でない値、パラメーターファイルの順で優先する。

### 本 ADR で決定しないこと

- 生成設定の各項目と既定値（委譲先: README の「Config file format」）

## Consequences

文を渡すときにフラグを外す必要がなくなり、既存ファイルも引き続き使える。一方、拡張子のないファイル名の誤記は文として送られる。ファイル名と同じ文を確実に指定するには位置引数を使う必要がある。

## Related ADRs

- Supersedes: [ADR-0011 画像生成パラメーターと プロンプトをYAMLファイルで指定できるようにする](0011-generation-config-file.md)

## References

- 変更前の `--prompt` の扱い（`3eb23ca` の `cmd/txt2img.go` の `runTxt2Img`、`cmd/img2img.go` の `runImg2Img`、`cmd/hires.go` の `runHires`、`internal/genconfig/genconfig.go` の `LoadPromptConfig`、2027-01-02 確認）
- [README「Config file format」](../../README.md#config-file-format)（2027-01-02 確認）
