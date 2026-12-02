package typography

import (
	"github.com/worldiety/nago-demo/layout"

	"go.wdy.de/nago/presentation/core"
	"go.wdy.de/nago/presentation/ui"
)

func Page(wnd core.Window) core.View {
	return layout.Page(wnd,
		false,
		"",
		"",
		page(wnd),
	)
}

func page(wnd core.Window) core.View {
	return ui.VStack(
		titlesStack(),
		typoStack(ui.DefaultFontName, gridDefault(wnd)),
		typoStack(ui.MonoFontName, gridMono(wnd)),
	).Gap(ui.L48).Alignment(ui.Leading)
}

func titlesStack() core.View {
	return ui.VStack(
		ui.H1("Überschrift Level 1"),
		ui.H2("Überschrift Level 2"),
		ui.H3("Überschrift Level 3"),
		ui.H4("Überschrift Level 4"),
		ui.H5("Überschrift Level 5"),
		ui.H6("Überschrift Level 6"),
	).Alignment(ui.Leading)
}

func typoStack(fontName ui.FontName, content core.View) ui.TStack {
	return ui.VStack(
		ui.H1(string(fontName)),
		content,
	).Alignment(ui.Leading)
}

func gridDefault(wnd core.Window) core.View {
	return typoGrid(wnd,
		ui.GridCell(
			ui.VStack(
				ui.Text("Display Large").Font(ui.DisplayLarge),
				ui.Text("Display Medium").Font(ui.DisplayMedium),
				ui.Text("Display Small").Font(ui.DisplaySmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Headline Large").Font(ui.HeadlineLarge),
				ui.Text("Headline Medium").Font(ui.HeadlineMedium),
				ui.Text("Headline Small").Font(ui.HeadlineSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Title Large").Font(ui.TitleLarge),
				ui.Text("Title Medium").Font(ui.TitleMedium),
				ui.Text("Title Small").Font(ui.TitleSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Label Large").Font(ui.LabelLarge),
				ui.Text("Label Medium").Font(ui.LabelMedium),
				ui.Text("Label Small").Font(ui.LabelSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Body Large: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.BodyLarge),
				ui.Text("Body Medium: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.BodyMedium),
				ui.Text("Body Small: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.BodySmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
	)
}

func gridMono(wnd core.Window) core.View {
	return typoGrid(wnd,
		ui.GridCell(
			ui.VStack(
				ui.Text("Mono Large: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoLarge),
				ui.Text("Mono Medium: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoMedium),
				ui.Text("Mono Small: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Mono Bold Large: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoBoldLarge),
				ui.Text("Mono Bold Medium: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoBoldMedium),
				ui.Text("Mono Bold Small: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoBoldSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
		ui.GridCell(
			ui.VStack(
				ui.Text("Mono Italic Large: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoItalicLarge),
				ui.Text("Mono Italic Medium: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoItalicMedium),
				ui.Text("Mono Italic Small: Lorem ipsum dolor sit amet, consetetur sadipscing elitr, sed diam nonumy eirmod tempor invidunt ut labore et dolore magna aliquyam erat, sed diam voluptua.").Font(ui.MonoItalicSmall),
			).Gap(ui.L8).Alignment(ui.TopLeading),
		),
	)
}

func typoGrid(wnd core.Window, cells ...ui.TGridCell) ui.TGrid {
	cols := 2
	if wnd.Info().SizeClass < core.SizeClassLarge {
		cols = 1
	}

	return ui.Grid(cells...).Columns(cols).Gap(ui.L64).Heights("auto").FullWidth()
}
