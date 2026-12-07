package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/worldiety/nago-demo/pages/content"
	"github.com/worldiety/nago-demo/pages/content/hero"
	"github.com/worldiety/nago-demo/pages/home"
	"github.com/worldiety/nago-demo/pages/input"
	"github.com/worldiety/nago-demo/pages/interaction"
	"github.com/worldiety/nago-demo/pages/typography"
	"github.com/worldiety/nago-demo/util"
	"github.com/worldiety/option"
	"go.wdy.de/nago/application"
	cfginspector "go.wdy.de/nago/application/inspector/cfg"
	cfgmigration "go.wdy.de/nago/application/migration/cfg"
	cfgrebac "go.wdy.de/nago/application/rebac/cfg"
	cfgusercircle "go.wdy.de/nago/application/usercircle/cfg"
	"go.wdy.de/nago/presentation/core"
	flowbiteOutline "go.wdy.de/nago/presentation/icons/flowbite/outline"
	heroOutline "go.wdy.de/nago/presentation/icons/hero/outline"
	"go.wdy.de/nago/presentation/ui"
	"go.wdy.de/nago/presentation/ui/alert"
	"go.wdy.de/nago/web/vuejs"
)

//go:embed static/nago_logo.svg
var appIcon application.StaticBytes

//go:embed static/hero_bg.jpg
var heroBg application.StaticBytes

func create() *application.Application {
	return application.Configure(func(cfg *application.Configurator) {
		cfg.SetApplicationID("de.worldiety.nago_test")
		cfg.SetName("NAGO Demo-App")
		cfg.Serve(vuejs.Dist())

		option.Must(cfgusercircle.Enable(cfg))
		option.Must(cfg.Authentication())
		option.MustZero(cfg.StandardSystems())
		option.Must(cfgmigration.Enable(cfg))
		option.Must(cfgrebac.Enable(cfg))
		option.Must(cfginspector.Enable(cfg))

		cfg.SetDecorator(
			cfg.NewScaffold().
				Login(true).
				Logo(ui.Image().Embed(appIcon).Frame(ui.Frame{Height: ui.L48})).
				Footer(
					ui.HStack(
						ui.Stack(
							ui.Image().Embed(appIcon).Frame(ui.Frame{Height: ui.L48}),
							versionsView(),
						).
							NoClip(true).
							Gap(ui.L32).
							Alignment(ui.Leading).
							Padding(ui.Padding{}.Horizontal(ui.L16)).
							Frame(ui.Frame{Width: ui.Full, MaxWidth: ui.L1600}),
					).
						Alignment(ui.Center).
						FullWidth().
						Padding(ui.Padding{}.Vertical(ui.L32)).
						Border(ui.Border{TopWidth: ui.L1, TopColor: ui.M5}),
				).
				MenuEntry().Custom(themeSwitcherMenuEntry()).OneOfRole().
				MenuEntry().Title("Eingabe").Icon(flowbiteOutline.Keyboard).Forward("input").OneOfRole().
				MenuEntry().Title("Inhalt").Icon(flowbiteOutline.Image).Forward("content").OneOfRole().
				MenuEntry().Title("Interaktion").Icon(heroOutline.CursorArrowRays).Forward("interaction").OneOfRole().
				MenuEntry().Title("Typografie").Icon(flowbiteOutline.TextSize).Forward("typography").OneOfRole().
				Decorator(),
		)

		heroBgUrl := cfg.Resource(heroBg)

		cfg.RootViewWithDecoration(".", func(wnd core.Window) core.View {
			return home.Page(wnd, heroBgUrl)
		})
		cfg.RootViewWithDecoration("input", func(wnd core.Window) core.View {
			return input.Page(wnd)
		})
		cfg.RootViewWithDecoration("content", func(wnd core.Window) core.View {
			return content.Page(wnd, content.ContentContext{
				Hero: hero.ContentHeroContext{BgURI: heroBgUrl},
			})
		})
		cfg.RootViewWithDecoration("interaction", func(wnd core.Window) core.View {
			return interaction.Page(wnd)
		})
		cfg.RootViewWithDecoration("typography", func(wnd core.Window) core.View {
			return typography.Page(wnd)
		})
	})
}

func themeSwitcherMenuEntry() core.View {
	return ui.HStack().Responsive(func(wnd core.Window, stack ui.TStack) ui.TStack {
		if wnd.Info().SizeClass >= core.SizeClassMedium {
			return stack.Append(
				ui.ThemeSwitcher(ui.SecondaryButton(nil).Title("Farbschema wechseln")),
			).WithPadding(ui.Padding{Right: ui.L32})
		}

		return stack
	})
}

func versionsView() core.View {
	demoAppVersionText := fmt.Sprintf("Demo-App: %s", util.Version())
	nagoVersionText := fmt.Sprintf("NAGO: %s", util.DependencyVersion("go.wdy.de/nago"))

	return ui.VStack(
		ui.HStack(
			ui.Text("Versionen:").
				Font(ui.LabelSmall).
				Color(ui.ColorText.WithTransparency(50)).
				Padding(ui.Padding{Left: ui.L4}),
		).Position(ui.Position{Type: ui.PositionAbsolute, Left: ui.L0, Bottom: ui.Full}),
		ui.Text(demoAppVersionText).Font(ui.MonoMedium),
		ui.Text(nagoVersionText).Font(ui.MonoMedium),
	).
		NoClip(true).
		Alignment(ui.Leading).
		Position(ui.Position{Type: ui.PositionRelative}).
		Responsive(func(wnd core.Window, stack ui.TStack) ui.TStack {
			copyVersionsState := core.StateOf[bool](wnd, "copyVersionsState")

			stack = stack.Append(
				ui.If(copyVersionsState.Get(),
					ui.HStack(
						ui.Text("Kopiert!").
							Font(ui.LabelSmall).
							Color(ui.ColorText.WithTransparency(50)).Padding(ui.Padding{Left: ui.L4}),
					).Position(ui.Position{Type: ui.PositionAbsolute, Right: ui.L0, Bottom: ui.Full}),
				),
			)

			return stack.Action(func() {
				text := fmt.Sprintf("%s\n%s", demoAppVersionText, nagoVersionText)
				if err := wnd.Clipboard().SetText(text); err != nil {
					alert.ShowBannerError(wnd, err)
					copyVersionsState.Set(false)
					return
				}

				if !copyVersionsState.Get() {
					copyVersionsState.Set(true)
					go func() {
						time.Sleep(2 * time.Second)
						copyVersionsState.Set(false)
					}()
				}
			})
		}).HoveredBackgroundColor(ui.ColorText.WithTransparency(85)).Padding(ui.Padding{}.Vertical(ui.L2).Horizontal(ui.L4))
}

// the main function of the program, which is like the java public static void main.
func main() {
	create().Run()
}
