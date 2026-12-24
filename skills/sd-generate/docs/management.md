# 管理

- `sdctl models list` は [共通設定](config.md) の系統別にまとめて示す。
- `sdctl models set <model_name>` は WebUI のモデルを永続的に切り替える。共有 WebUI では `models set` を使わない。生成には `--model` を使う。

## upscalers

`sdctl upscalers` は ESRGAN など非 latent のみ。txt2img の `--hr-upscaler` と hires の `--upscaler` には一覧外の次の名前も使える。

`Latent`、`Latent (antialiased)`、`Latent (bicubic)`、`Latent (bicubic antialiased)`、`Latent (nearest)`、`Latent (nearest-exact)`。
