package appui

import s "github.com/egoist/mygo/style"

const (
	fontSizeTitle      = 17
	fontSizeSubheading = 14
	fontSizeBody       = 13
	fontSizeSmall      = 12
	fontSizeTiny       = 11

	space1 = 4
	space2 = 8
	space3 = 12
	space4 = 16

	radiusSm = 6
	radiusMd = 8
	radiusLg = 10

	controlHeight = 28
	rowHeight     = 36
)

var (
	purple             = s.Palette.Accent
	cyan               = s.LightDark(s.Hex("#0891b2"), s.Hex("#22d3ee"))
	accentStrong       = s.Palette.Accent
	accentTint         = s.Palette.Accent.Alpha(0.14)
	accentBorder       = s.Palette.Accent.Alpha(0.38)
	accentHover        = s.Palette.AccentHover
	bodyTextColor      = s.LightDark(s.Hex("#111827"), s.Hex("#f3f4f6"))
	secondaryTextColor = s.LightDark(s.Hex("#52525b"), s.Hex("#b4b4bb"))
	settingsIconColor  = s.LightDark(s.Hex("#334155"), s.Hex("#cbd5e1"))

	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Surface),
	)
	innerPanelStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.Overflow(s.Clip),
	)

	sidebarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(14, 12, 10, 12),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)

	titleBarBrandMarkStyle = s.Of(
		s.Width(18), s.Height(18), s.Radius(5),
		s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	titleBarBrandNameStyle = s.Of(s.FontSize(12), s.FontWeight(s.Semibold))
	titleBarBrandRowStyle  = s.Of(s.Align(s.Center), s.Gap(6), s.Padding(0, 8))

	sidebarTabsRowStyle     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(4))
	sidebarTabsStyle        = s.Of(s.Grow(1), s.NoShrink(false), s.Gap(2))
	importButtonStyle       = s.Of(densityPadding(3, 9, 3, 9), densityHeight(controlHeight), fontSize(fontSizeSmall), s.NoShrink(true))
	searchRowStyle          = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
	searchStyle             = s.Of(s.Width(s.Fill), densityHeight(controlHeight), fontSize(fontSizeSmall))
	sidebarClearButtonStyle = s.Of(
		s.Width(26), densityHeight(controlHeight), s.Padding(0), s.Radius(radiusSm),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	sidebarNewButtonStyle = s.Of(
		s.Width(28), densityHeight(controlHeight), s.Padding(0), s.Radius(radiusSm),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(accentTint), s.BorderWidth(0), s.TextColor(accentStrong),
		s.Hover(s.Background(accentBorder)),
	)

	sidebarPanelStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))

	treeStyle        = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0), s.MinHeight(0))
	treeRowNameStyle = s.Of(fontSize(fontSizeBody))

	envRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(10, 0, 2, 0),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		s.Align(s.Center), s.Gap(8),
	)
	envLabelStyle  = s.Of(fontSize(fontSizeSmall), s.FontWeight(s.Semibold), s.TextColor(secondaryTextColor))
	envSelectStyle = s.Of(
		s.Grow(1), s.NoShrink(false), s.MinWidth(0), s.Width(0),
		densityPadding(3, 8, 3, 8), densityHeight(controlHeight), fontSize(fontSizeSmall),
		s.Radius(radiusSm), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)

	workbenchStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	topBarStyle = s.Of(
		s.Width(s.Fill), s.Height(48), s.Padding(0, 12), s.Align(s.Center), s.Gap(10),
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	topTabsRegionStyle = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center))
	tabStripStyle      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(6), s.MinWidth(0))
	tabListStyle       = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(s.Fill), s.Gap(4),
		s.NoShrink(false), s.Shrink(1), s.MinWidth(0),
		s.Overflow(s.ScrollX),
	)
	tabItemStyle = s.Of(
		s.Height(32), s.Padding(0, 10), s.Gap(6), s.Radius(radiusSm),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(
			s.Background(s.Palette.Accent.Alpha(0.08)),
			s.BorderColor(s.Palette.Accent),
			s.TextColor(s.Palette.Text),
			s.FontWeight(s.Semibold),
		),
		s.NoShrink(true),
	)
	tabTextStyle        = s.Of(fontSize(fontSizeBody), s.SingleLine(true), s.MaxWidth(220))
	tabCloseButtonStyle = s.Of(
		s.Width(18), s.Height(18), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(s.Transparent),
		s.GroupHover(s.Background(s.Palette.Border.Alpha(0.5)), s.TextColor(s.Palette.Danger)),
		s.Focused(s.Background(accentTint), s.TextColor(s.Palette.Danger)),
	)
	tabCloseGlyphStyle  = s.Of(fontSize(15), s.LineHeight(1))
	settingsButtonStyle = s.Of(
		s.Width(28), s.Height(28), s.Padding(0), s.NoShrink(true), s.Radius(7),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.TextColor(settingsIconColor),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Focused(s.Background(s.Palette.SurfaceHover)),
	)
	settingsGlyphStyle       = s.Of(fontSize(16), s.LineHeight(1), s.TextColor(settingsIconColor))
	windowControlButtonStyle = s.Of(
		s.Width(40), s.Height(32), s.Padding(0), s.NoShrink(true), s.Radius(0),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Focused(s.Background(s.Palette.SurfaceHover)),
	)
	windowCloseButtonStyle = s.Of(
		windowControlButtonStyle,
		s.Hover(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff"))),
		s.Focused(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff"))),
	)
	newTabButtonStyle = s.Of(
		s.Width(32), s.Height(32), s.Padding(0), s.NoShrink(true),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(radiusSm),
		s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)

	workbenchContentStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))

	requestBarStyle    = s.Of(s.Width(s.Fill), s.Padding(12, 16, 10, 16), s.Align(s.Center), s.Gap(8))
	requestMethodStyle = s.Of(
		s.Width(96), s.MinWidth(88), s.MaxWidth(s.Fill), s.NoShrink(true),
		s.Radius(radiusSm), s.FontWeight(s.Semibold), fontSize(fontSizeSmall),
	)
	grpcSecurityStyle = s.Of(
		s.Width(112), s.MinWidth(112), s.MaxWidth(s.Fill), s.Height(32), s.NoShrink(true),
		s.Radius(radiusSm), s.FontWeight(s.Semibold), fontSize(fontSizeSmall),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	requestURLStyle                 = s.Of(s.Grow(1), s.MinWidth(0))
	requestSendStyle                = s.Of(s.Height(32), s.Padding(6, 16), s.NoShrink(true))
	requestURLPreviewStyle          = s.Of(s.Width(s.Fill), s.Padding(0, 16, 8, 16), s.Align(s.Center), s.Gap(0))
	requestURLPreviewArrowStyle     = s.Of(fontSize(fontSizeSmall), s.TextColor(accentStrong), s.NoShrink(true))
	requestURLPreviewTextStyle      = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor))
	requestURLPreviewUndefinedStyle = s.Of(requestURLPreviewTextStyle, s.TextColor(s.Palette.Danger))
	requestURLPreviewSecretStyle    = s.Of(requestURLPreviewTextStyle, s.TextColor(accentStrong), s.FontWeight(s.Bold))
	requestURLPreviewCopyStyle      = s.Of(
		s.Width(22), s.Height(22), s.Padding(0), s.Radius(4), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Focused(s.Background(s.Palette.SurfaceHover)),
	)

	optionTabsRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(0, 16), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	requestContentStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(12, 16))
	panelFillStyle      = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	paramsTypeStyle     = s.Of(densityHeight(controlHeight), s.NoShrink(true))
	paramsHintStyle     = s.Of(fontSize(fontSizeTiny), s.TextColor(secondaryTextColor))
	countBadgeStyle     = s.Of(
		s.Height(16), s.Padding(0, 5), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(secondaryTextColor), fontSize(11), s.NoShrink(true),
	)

	kvTableStyle = s.Of(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		s.Overflow(s.Clip),
	)
	kvHeaderStyle = s.Of(
		s.Width(s.Fill), s.Height(34), s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	kvRowStyle = s.Of(
		s.Width(s.Fill), densityHeight(rowHeight), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.Surface)),
	)
	kvScrollStyle    = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	kvFieldCellStyle = s.Of(s.Grow(1), s.MinWidth(0), s.Padding(0, 4))
	kvInputStyle     = s.Of(
		densityHeight(controlHeight), s.MinHeight(28), s.MinWidth(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(5), s.Padding(2, 8),
		s.TextColor(bodyTextColor),
		s.Focused(s.BorderColor(accentStrong), s.Background(accentTint)),
	)
	kvHeaderTextStyle = s.Of(fontSize(fontSizeSmall), s.FontWeight(s.Semibold), s.TextColor(secondaryTextColor), s.NoWrap(true))
	kvDotCellStyle    = s.Of(s.Width(12), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	kvCheckCellStyle  = s.Of(s.Width(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	kvActiveDotStyle  = s.Of(
		s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
		s.Background(s.Transparent),
		s.GroupFocusWithin(s.Background(accentStrong)),
	)
	kvActionCellStyle   = s.Of(s.Width(76), s.NoShrink(true), s.Align(s.Center), s.Justify(s.End), s.Padding(0, 6, 0, 0))
	kvDeleteButtonStyle = s.Of(
		s.Width(28), densityHeight(controlHeight), s.Padding(0), s.Radius(radiusSm),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.TextColor(secondaryTextColor),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.10)), s.TextColor(s.Palette.Danger)),
		s.Focused(s.Background(s.Palette.Danger.Alpha(0.10)), s.TextColor(s.Palette.Danger)),
	)
	kvAddButtonStyle = s.Of(
		s.Padding(2, 8), s.Height(24), s.Radius(radiusSm), fontSize(fontSizeSmall), s.NoShrink(true),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(accentStrong),
		s.Hover(s.Background(accentTint), s.BorderColor(accentBorder)),
	)

	bodyToolbarStyle    = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	bodyModeLabelStyle  = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor))
	bodyTypeSelectStyle = s.Of(s.Width(112), s.MinWidth(0), s.NoShrink(true))

	multipartToolbarStyle = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	multipartListStyle    = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	multipartRowStyle     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	multipartCardStyle    = s.Of(
		s.Width(s.Fill), s.Gap(6), s.Padding(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
	)
	multipartKindStyle        = s.Of(s.Width(88), s.MinWidth(0), s.NoShrink(true))
	multipartContentTypeStyle = s.Of(s.Width(160), s.MinWidth(0), s.MaxWidth(s.Fill), s.NoShrink(true))
	editorFrameStyle          = s.Of(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		s.Overflow(s.Clip),
	)
	grpcInfoCardStyle = s.Of(
		s.Width(s.Fill), s.Padding(12, 14), s.Gap(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
	)
	grpcInfoChipStyle = s.Of(
		s.Padding(3, 9), s.Radius(4), fontSize(fontSizeSmall),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
	)
	gqlEditorFrameStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		s.Overflow(s.Clip),
	)
	authRowStyle    = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	authTypeStyle   = s.Of(s.Width(150), s.MinWidth(0), s.MaxWidth(s.Fill), s.NoShrink(true))
	fieldStackStyle = s.Of(s.Width(s.Fill), s.Gap(6))
	fieldLabelStyle = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor))
	fieldErrorStyle = s.Of(fontSize(fontSizeTiny), s.TextColor(s.Palette.Danger))
	tokenInputStyle = s.Of(s.Width(400), s.MaxWidth(s.Fill))

	responseStyle          = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	responseStatusBarStyle = s.Of(
		s.Width(s.Fill), s.Padding(10, 16), s.Align(s.Center), s.Gap(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.BorderStrong),
	)
	statusTextStyle         = s.Of(fontSize(fontSizeSubheading), s.FontWeight(s.Semibold))
	responseMetaStyle       = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor), s.SingleLine(true), s.MinWidth(0))
	responseLiveButtonStyle = s.Of(
		s.Height(26), s.Padding(2, 9), s.Radius(radiusSm), fontSize(fontSizeSmall), s.NoShrink(true),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Disabled(s.Opacity(0.45)),
	)
	responseTabsRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(0, 16), s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	responseContentStyle   = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(12, 16))
	responseBodyFrameStyle = s.Of(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		s.Overflow(s.Clip),
	)
	responseBodyBannerStyle = s.Of(
		s.Width(s.Fill), s.Padding(7, 10),
		s.Background(s.Palette.Warning.Alpha(0.12)),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	responseBodyBannerTextStyle = s.Of(fontSize(fontSizeSmall), s.TextColor(s.Palette.Warning))
	responseBinaryStyle         = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(14), s.Gap(8))
	responseBinaryTitleStyle    = s.Of(fontSize(15), s.FontWeight(s.Semibold))
	responseBinaryMetaStyle     = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor))
	responseBinaryHintStyle     = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor))
	responseHexStyle            = s.Of(s.Font("monospace"), fontSize(fontSizeSmall), s.LineHeight(1.4))
	responseHeadersStyle        = s.Of(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		s.Overflow(s.Clip),
	)
	headerRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(8, 10), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	headerKeyStyle   = s.Of(s.Width(180), fontSize(fontSizeSmall), s.NoShrink(true), s.TextColor(secondaryTextColor), s.SingleLine(true))
	headerValueStyle = s.Of(s.Grow(1), s.MinWidth(0), fontSize(fontSizeSmall), s.Font("monospace"), s.SingleLine(true))

	sectionHeaderStyle     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	sectionTitleStyle      = s.Of(fontSize(15), s.FontWeight(s.Semibold))
	sectionMetaStyle       = s.Of(fontSize(fontSizeTiny), s.TextColor(secondaryTextColor))
	variantMenuButtonStyle = s.Of(
		s.Width(26), s.Height(26), s.Padding(0), s.Radius(radiusSm),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.TextColor(secondaryTextColor),
		s.Hover(s.Background(accentTint), s.BorderColor(accentBorder), s.TextColor(accentStrong)),
		s.Focused(s.Background(accentTint), s.BorderColor(accentBorder), s.TextColor(accentStrong)),
		s.NoShrink(true),
	)
	variantMenuGlyphStyle = s.Of(fontSize(15), s.LineHeight(1))

	historyListStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(6))
	historyCardStyle = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start),
		s.Gap(5), s.Padding(9), s.Radius(8),
		s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	historyTopStyle  = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(7))
	historyNameStyle = s.Of(fontSize(fontSizeBody), s.FontWeight(s.Semibold), s.SingleLine(true))
	historyURLStyle  = s.Of(fontSize(fontSizeTiny), s.TextColor(secondaryTextColor), s.SingleLine(true))
	historyMetaStyle = s.Of(fontSize(fontSizeTiny), s.TextColor(secondaryTextColor))

	wsPageStyle          = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	wsConnectionBarStyle = s.Of(
		s.Width(s.Fill), s.Padding(12, 16, 10, 16), s.Align(s.Center), s.Gap(8),
	)
	wsURLStyle      = s.Of(s.Grow(1), s.MinWidth(0))
	wsConnectStyle  = s.Of(s.Height(32), s.Padding(6, 16), s.NoShrink(true))
	wsStatusStyle   = s.Of(fontSize(fontSizeTiny), s.SingleLine(true), s.NoShrink(true))
	wsErrorBarStyle = s.Of(
		s.Width(s.Fill), s.Padding(8, 16),
		s.Background(s.Palette.Danger.Alpha(0.1)),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	wsErrorTextStyle      = s.Of(fontSize(fontSizeSmall), s.TextColor(s.Palette.Danger))
	wsSectionContentStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(14, 16))
	wsMessagesStyle       = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	wsMessageStyle        = s.Of(
		s.Width(s.Fill), s.Padding(10), s.Radius(8), s.Gap(6),
		s.Background(s.Palette.Surface),
	)
	wsMessageMetaStyle = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	wsMessageCodeStyle = s.Of(
		s.Width(s.Fill), s.Background(s.Palette.Background), s.Padding(8, 10), s.Radius(radiusSm),
		s.Font("monospace"), fontSize(fontSizeSmall), s.LineHeight(1.45),
	)
	wsComposerStyle = s.Of(
		s.Width(s.Fill), s.Padding(12, 16), s.Gap(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	)
	wsComposerToolbarStyle = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	wsComposeTypeStyle     = s.Of(s.Width(108), s.MinWidth(0), s.NoShrink(true))
	wsComposeStyle         = s.Of(
		s.Width(s.Fill), s.Height(78), s.MinHeight(78),
		s.Font("monospace"), fontSize(fontSizeSmall),
	)
	wsComposePathStyle = s.Of(s.Width(s.Fill), s.Height(32))
	wsComposeHintStyle = s.Of(fontSize(fontSizeTiny), s.TextColor(secondaryTextColor))
	wsHeaderPanelStyle = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(10))

	importDialogStyle   = s.Of(s.Width(s.Fill), s.Gap(10))
	importDropZoneStyle = s.Of(
		s.Width(s.Fill), s.Padding(10), s.Radius(8),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	importDropZoneHotStyle = s.Of(
		importDropZoneStyle, s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
	)
	importSummaryStyle     = s.Of(fontSize(fontSizeSmall), s.TextColor(s.Palette.Text))
	importWarningListStyle = s.Of(
		s.Width(s.Fill), s.Height(140), s.Padding(8), s.Radius(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	envManagerStyle       = s.Of(s.Width(s.Fill), s.Height(520), s.Gap(10))
	envManagerHeaderStyle = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	envManagerTitleStyle  = s.Of(fontSize(15), s.FontWeight(s.Bold))
	envManagerSelectStyle = s.Of(s.Grow(1), s.MinWidth(0))
	envManagerBodyStyle   = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	envVariableListStyle  = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	envVariableCardStyle  = s.Of(
		s.Width(s.Fill), s.Gap(6), s.Padding(8),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
	)
	envVariableRowStyle     = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	envVariableToolbarStyle = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
	envSecretStyle          = s.Of(s.NoShrink(true))
	envEmptyStackStyle      = s.Of(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
	)
	envEmptyTitleStyle = s.Of(fontSize(fontSizeBody), s.FontWeight(s.Semibold))

	emptyBoxStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(8), s.Padding(24),
	)
	emptyGlyphBoxStyle = s.Of(
		s.Width(46), s.Height(46), s.Radius(12),
		s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center),
	)
	emptyGlyphStyle = s.Of(fontSize(21), s.TextColor(secondaryTextColor))
	emptyTitleStyle = s.Of(fontSize(15), s.FontWeight(s.Semibold))
	emptyTextStyle  = s.Of(fontSize(fontSizeSmall), s.TextColor(secondaryTextColor), s.MaxWidth(420), s.TextAlign(s.Center))
)
