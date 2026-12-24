# img2img

変換元の画像パスは必須。原則、元画像と同じモデルを使う（[共通設定](config.md)）。
プロンプトの後に入力画像を置く。`--prompt` を使うときは画像だけが位置引数になる。

```bash
sdctl img2img "watercolor" base.png --params params.yaml --denoising 0.55 -o watercolor.png
sdctl img2img --params params.yaml --prompt prompt_02_1.yaml base.png -o outputs/image_02_1.png
```

`--denoising`（YAML: `denoising_strength`）は 0.0（原画に近い）〜1.0（大きく変換）、既定 0.75。
