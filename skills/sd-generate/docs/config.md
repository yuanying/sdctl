# 共通設定

## 接続と認証

`--config` で config.yaml を選べる。環境変数は config より優先。文字列中の `$VAR` / `${VAR}` は読み込み時に展開される。

- `SDCTL_URL`（`url`）が接続先。両方なければ手元の `http://localhost:7860`。
- 認証には `SDCTL_TOKEN`（Bearer）か `token: $SD_WEBUI_TOKEN` のような参照を使う。値を探さず、表示・ファイル保存しない。ログインへの 302（未設定）や 401（無効・期限切れ）では止まり、ユーザーに設定確認を頼む。

## 生成設定の選び方

txt2img / img2img はリポジトリに対応する `params.yaml` と `prompt_XX_Y.yaml` があれば優先して使う。全生成でユーザー指定を推奨値より優先し、既定でよいフラグは省く。

必要なら実行前に `echo "$SDCTL_PARAMS" "$SDCTL_OUTPUT_DIR" "$SDCTL_FORMAT"` で既定値を確認する。

- `--params params.yaml` > `SDCTL_PARAMS` > config の `params`。読むのは1ファイルで、指定すると既定の拡張ごと置換。`--params ''` で既定を無効にする。
- `--prompt prompt.yaml` の例は下記。位置引数は `prompt` より優先。ネガティブは `-n` > prompt ファイルの空でない値 > params。空に固定するには `-n ''`。
- CLI フラグは YAML より優先。txt2img / img2img の `--batch-size`（同時枚数）と `--batch-count`（回数）は既定各1。**共有 WebUI では両方1**（params が違えばフラグで上書き）。手元では指定や設定を尊重する。hires は1枚固定で batch フラグなし。

```yaml
prompt: "a beautiful landscape, golden hour, cinematic"
negative_prompt: "ugly, distorted"
```

## 系統の判定と切り替え

`--model` は `sdctl models list` の名前と完全一致させる。先頭で系統を判定する。

| 先頭 | 系統 | 追加モジュール |
|---|---|---|
| `anima_` | Anima | VAE と text encoder 必須 |
| `moss-image_` | MOSS-Image | FLUX.2 VAE と Qwen3.5-9B 必須 |
| `IL_` / `Pony_` | Illustrious / Pony（SDXL） | 不要 |
| `SD1_` | SD 1.5 | 不要 |

`--vae` / `--text-encoder` は `sdctl modules`（VAE と text encoder の一覧）の名前かフルパスで指定。params では `model:` / `vae:` / `text_encoder:` を直書きせず、下の例の `override_settings` を使う。

**生成後も WebUI に設定が残る**。共有先の運用ルールに従い、設定変更が許されなければ切り替えない。

- Anima ⇔ MOSS-Image は必ず両方のモジュールを指定し直す。不足や取り違えは API 500（`You do not have VAE state dict!` / `You do not have Qwen3.5 state dict!` など）の原因になる。
- SDXL / SD 1.5 は通常 `--model` のみ。前の系統のモジュールが残ると**エラーなしで真っ黒な画像になる**。空文字のフラグでは消えない。Anima / MOSS-Image の後や直前の系統が不明なら、**最初の生成から**下の SDXL 例のように `forge_additional_modules: []` を指定した params を使う。黒くなったら同じ手順で再生成する。

認証不要なら次でモデルと残留モジュールを確認する。`SDCTL_URL` が未設定なら、確認用のシェルで `SDCTL_URL` に config の `url`（なければ手元の既定 URL）を入れてから実行する。

```bash
curl -fsS "${SDCTL_URL%/}/sdapi/v1/options" | jq '{sd_model_checkpoint, forge_additional_modules}'
```

## 系統別の params.yaml 例

img2img / hires でもモデル・モジュール・shift は同じ。

- CLI 既定は `--steps 20 --cfg-scale 7 --sampler "Euler a" --seed -1`（ランダム）。`--scheduler` は任意。txt2img / img2img は `--width 512 --height 512`。Anima・SDXL は約1MP（1024×1024 相当）を推奨し、ネガティブも使う。
- sampler は `sdctl samplers list` の表示名（`ER SDE`、`er_sde` は不可）、scheduler は `sdctl schedulers list` 左列の小文字 ID（`karras`、`Karras` は不可）。
- プロンプトは英語推奨。Anima は `anima-prompt` スキルで組み立てる。

### Anima

幅・高さは16の倍数。30〜50 steps、CFG 4〜5。柔らかくするなら `Euler a`。

```yaml
negative_prompt: "worst quality, low quality, blurry, jpeg artifacts"
steps: 35
width: 1024
height: 1024
cfg_scale: 4.5
sampler: "ER SDE"
scheduler: "simple"
batch_count: 1
batch_size: 1
override_settings:
  sd_model_checkpoint: "anima_anima-base-v1.0"
  forge_additional_modules:
    - "qwen_image_vae.safetensors"   # VAE を先
    - "qwen_3_06b_base.safetensors"  # text encoder を後
```

### MOSS-Image

通常は SFT（Base は `moss-image_moss_image_base_bf16`）。自然文で最大4Kトークン、描かせる文字は `"MOONLIGHT COFFEE"` のように引用する。ネガティブは空。1024×1024・50 steps で1枚約30〜50秒が目安（環境による）。1456×1456 も可。

```yaml
negative_prompt: ""
steps: 50
width: 1024
height: 1024
cfg_scale: 3
distilled_cfg_scale: 5       # shift。省略すると Forge の既定 3.5 になる
sampler: "Euler"
scheduler: "simple"
batch_count: 1
batch_size: 1
override_settings:
  sd_model_checkpoint: "moss-image_moss_image_sft_bf16"
  forge_additional_modules:
    - "qwen3.5_9b_bf16.safetensors"  # text encoder
    - "flux2-vae.safetensors"        # VAE
  moss_uncond_skip_layers: "22"      # "" で無効
```

CLI では `--distilled-cfg-scale 5`。Anima・SDXL には付けない。ネガティブ側でスキップする DiT 層は前回値が残るため明示する（Forge 既定 `"22"`）。PNG の `parameters` で `CFG scale: 3.0, Shift: 5.0` と `Module 1: flux2-vae, Module 2: qwen3.5_9b_bf16` を確認する。

### SDXL

25〜35 steps、CFG 5〜7。`Euler a` も可。

```yaml
negative_prompt: "bad quality, blurry, worst quality"
steps: 30
width: 1024
height: 1024
cfg_scale: 6.0
sampler: "DPM++ 2M"
scheduler: "karras"
batch_count: 1
batch_size: 1
override_settings:
  sd_model_checkpoint: "IL_illustrij_v4"
  forge_additional_modules: []
```

## 拡張

`alwayson_scripts` は全生成で params に書いたときだけそのまま送る（CLI フラグなし）。ADetailer 導入済みの WebUI で顔を描き直す例。`args` は有効化、img2img で飛ばすか、以降1オブジェクトごとに1ユニット。

```yaml
alwayson_scripts:
  ADetailer:
    args:
      - true
      - false
      - ad_model: "face_yolov8n.pt"
        ad_denoising_strength: 0.4
        ad_inpaint_only_masked: true
```

PNG の `parameters` で `ADetailer model: face_yolov8n.pt` を確認する。

## 出力

- 形式は `--format png|jpeg`（`jpg` も可）> `-o` のファイル拡張子（.png / .jpg / .jpeg、大文字可、ディレクトリは除外）> `SDCTL_FORMAT` > config の `format` > PNG。フラグと拡張子が矛盾すると生成前にエラー。`SDCTL_FORMAT=jpeg` を生かすなら `.jpg` で命名する。
- JPEG は変換時に**生成情報が消える**。PNG Info で読み返す画像や hires の中間画像は PNG にする。JPEG 品質は `--quality`（1〜100）> `SDCTL_JPEG_QUALITY` > `jpeg_quality` > 90。
- 名前を付けるなら `-o` にファイルパスを渡す。指定ディレクトリ内に用途が分かる短い snake_case 名（`portrait_desk.png`）を付ける。シナリオでは `<dir>/prompt_XX_Y.yaml` → `<dir>/outputs/image_XX_Y.png`。バッチも `-o result.png` のように指定（`result.0001.png`、`result.0002.png` …）。
- `-o` 省略時は `SDCTL_OUTPUT_DIR` > `output_dir` > カレント。必要ならディレクトリを作り、自動命名で同秒でも上書きせず保存する。
- stdout は保存パス1行ずつ（`path=$(sdctl txt2img "...")`）。
