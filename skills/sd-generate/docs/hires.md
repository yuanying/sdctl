# hires

入力画像は必須。絵柄を保つには元と同じモデル・プロンプトを使う（[共通設定](config.md)）。
プロンプト、入力画像の順。ファイルなら `sdctl hires --params params.yaml --prompt prompt.yaml base.png -o hires1.png`。

- `--scale`（既定 1.25）を入力の幅・高さに掛ける。`--width` / `--height` は使わない。
- `--steps` は既定 20、`--upscaler` は既定 `Latent (nearest)`（[候補](management.md#upscalers)）。
- `--denoise`（YAML: `denoising_strength`）は既定 0.30。Anima・SDXL では 0.30〜0.35 が目安。高いほど構図が変わる。

構図を保って細部を足すには小倍率で段階的に拡大する。

```bash
sdctl hires "watercolor" base.png --params params.yaml --scale 1.25 --steps 35 --denoise 0.32 -o hires1.png
sdctl hires "watercolor" hires1.png --params params.yaml --scale 1.15 --steps 30 --denoise 0.34 -o final.png
```
