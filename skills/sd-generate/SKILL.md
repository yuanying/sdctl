---
name: sd-generate
description: |
  sdctl で Stable Diffusion WebUI の画像生成（txt2img）・変換（img2img）・拡大（hires）、モデル一覧・切り替え、VAE・text encoder・sampler・scheduler・upscaler の確認、YAML での生成設定を行う。Anima・MOSS-Image・SDXL（Illustrious・Pony）に対応。
---

$ARGUMENTS

sdctl（未導入なら Go 1.26.3 以上で `go install github.com/yuanying/sdctl@latest`）と AUTOMATIC1111 の `--api` 起動を確認し、不足はユーザーに案内する。

全操作でまず [共通設定](docs/config.md) を読み、次に依頼に合う文書を読む。

- テキストから生成（既定）・生成と同時に拡大 → [txt2img](docs/txt2img.md)
- 既存画像を変換 → [img2img](docs/img2img.md)
- 既存画像を latent 拡大 → [hires](docs/hires.md)
- モデルの一覧・切り替えや各種一覧 → [管理](docs/management.md)

生成前にモデル系統を判定し、依頼や文脈から分からなければユーザーに聞く。系統変更時は共通設定のモジュール切り替え手順に従う。
既知の項目は聞き直さず、必要な指定を集めて実行する。生成後は保存パスと設定の要点、管理では表示・変更した対象を報告する。
