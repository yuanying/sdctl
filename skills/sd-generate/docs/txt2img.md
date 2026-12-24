# txt2img

[共通設定](config.md) の系統別 params.yaml を使う例：

```bash
sdctl txt2img --params params.yaml --prompt prompt_02_1.yaml -o outputs/image_02_1.png
sdctl txt2img "mountain at sunset" --params params.yaml --hires-fix --hr-scale 1.25 -o sunset.png
```

生成と同時に拡大するときだけ `--hires-fix`（YAML: `enable_hr: true`）を使い、次を決める。

| 項目 | フラグ | YAML | 既定 |
|---|---|---|---|
| 倍率 | `--hr-scale` | `hr_scale` | 1.25 |
| [アップスケーラー](management.md#upscalers) | `--hr-upscaler` | `hr_upscaler` | Latent (nearest) |
| 2段目のステップ数 | `--hr-steps` | `hr_second_pass_steps` | 0（最初と同じ） |
| 2段目の変換強度 | `--hr-denoise` | `hr_denoise` | 0.30 |
