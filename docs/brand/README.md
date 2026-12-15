# WireReq 品牌资源

`wirereq-mark.svg` 是图标的唯一真源。`resources/icon.png` 是 MyGo 的构建输入，默认会被转换为各平台安装包所需的图标，不需要在 `mygo.json` 中额外配置图标路径。

`alternatives/` 保存三个备选方案，仅作为决策记录，不参与构建。

## 重新生成图标

需要 Python 3 和 Pillow：

```sh
python -m pip install -r docs/brand/requirements.txt
python docs/brand/make_icons.py
```

生成的文件位于 `docs/brand/out/`，该目录已加入 `.gitignore`。将 `out/icon.png` 覆盖到 `resources/icon.png` 即可完成图标更新。

## 设计约束

- 1024×1024 RGBA
- 圆角方底：`(64, 64)` 到 `(960, 960)`，圆角半径 200
- 配色：底色 `#131A24`、蓝色 `#5B9CFF`、绿色 `#34D399`
- 不放文字，不用渐变、3D 或插画风格，避开橙色
- 16px 下以绿色箭头作为主要识别元素
