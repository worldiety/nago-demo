package flowchart

import (
	_ "embed"
	"fmt"

	"go.wdy.de/nago/presentation/core"
	"go.wdy.de/nago/presentation/ui"
	"go.wdy.de/nago/presentation/ui/colorpicker"
	"go.wdy.de/nago/presentation/ui/flowchart"
)

//go:embed joe_schmoe_green.svg
var JoeSchmoeGreen core.SVG

//go:embed joe_schmoe_red.svg
var JoeSchmoeRed core.SVG

func Content(wnd core.Window) core.View {
	nodes := make([]flowchart.Node, 0)
	contents := make([]flowchart.CustomContent, 0)

	colorState := core.StateOf[ui.Color](wnd, "colorState")
	actionState := core.StateOf[flowchart.FlowChartActionData](wnd, "actionState")

	nodes = append(nodes, flowchart.Node{
		ID:       "default",
		Type:     flowchart.NodeTypeDefault,
		Position: flowchart.Point{X: -100, Y: -25},
		Label:    "Standard-Knoten",
		Style:    flowchart.NodeStyleDefault,
	})

	jbusseNode, jbusseContent := personNode("jochen-busse", "Jochen Busse", "Geschäftsführer", JoeSchmoeGreen, flowchart.Point{
		X: 100,
		Y: -50,
	}, flowchart.NodeTypeStart)
	nodes = append(nodes, jbusseNode)
	contents = append(contents, jbusseContent)

	gkoesterNode, gkoesterContent := personNode("gabi-koester", "Gabi Köster", "Projektmanager", JoeSchmoeGreen, flowchart.Point{
		X: -100,
		Y: 100,
	}, flowchart.NodeTypeDefault)
	nodes = append(nodes, gkoesterNode)
	contents = append(contents, gkoesterContent)

	kpohlNode, kpohlContent := personNode("kalle-pohl", "Kalle Pohl", "Projektmanager", JoeSchmoeGreen, flowchart.Point{
		X: 300,
		Y: 100,
	}, flowchart.NodeTypeDefault)
	nodes = append(nodes, kpohlNode)
	contents = append(contents, kpohlContent)

	gcantzNode, gcantzContent := personNode("guido-cantz", "Guido Cantz", "Projektmanager", JoeSchmoeGreen, flowchart.Point{
		X: 100,
		Y: 100,
	}, flowchart.NodeTypeDefault)
	nodes = append(nodes, gcantzNode)
	contents = append(contents, gcantzContent)

	bstelterNode, bstelterContent := personNode("bernd-stelter", "Bernd Stelter", "Softwareentwickler", JoeSchmoeRed, flowchart.Point{
		X: -100,
		Y: 250,
	}, flowchart.NodeTypeEnd)
	nodes = append(nodes, bstelterNode)
	contents = append(contents, bstelterContent)

	gcantznichtNode, gcantznichtContent := personNode("guido-cantz-nicht", "Guido Cantz Nicht", "Praktikant", JoeSchmoeGreen, flowchart.Point{
		X: 100,
		Y: 250,
	}, flowchart.NodeTypeEnd)
	nodes = append(nodes, gcantznichtNode)
	contents = append(contents, gcantznichtContent)

	colorNode, colorContent := colorNode(colorState, "color", flowchart.Point{
		X: 300,
		Y: 250,
	}, flowchart.NodeTypeDefault)
	nodes = append(nodes, colorNode)
	contents = append(contents, colorContent)

	edges := []flowchart.Edge{
		{
			ID:           "jbusse-gkoester",
			SourceNodeID: "jochen-busse",
			TargetNodeID: "gabi-koester",
			Animated:     true,
		},
		{
			ID:           "jbusse-kpohl",
			SourceNodeID: "jochen-busse",
			TargetNodeID: "kalle-pohl",
			Animated:     true,
		},
		{
			ID:           "jbusse-gcantz",
			SourceNodeID: "jochen-busse",
			TargetNodeID: "guido-cantz",
			Animated:     true,
		},
		{
			ID:           "gkoester-bstelter",
			SourceNodeID: "gabi-koester",
			TargetNodeID: "bernd-stelter",
			Label:        "hat entlassen",
			Width:        2,
			Style:        flowchart.EdgeStyleDashed,
			Color:        ui.ColorError,
			MarkerEnd:    flowchart.EdgeMarkerArrow,
		},
		{
			ID:             "gcantz-gcantznicht",
			SourceNodeID:   "guido-cantz",
			TargetNodeID:   "guido-cantz-nicht",
			Label:          "mag gerne",
			LabelBgColor:   ui.ColorSemanticGood,
			LabelTextColor: ui.ColorWhite,
		},
		{
			ID:           "kpohl-color",
			SourceNodeID: "kalle-pohl",
			TargetNodeID: "color",
			Style:        flowchart.EdgeStyleDotted,
			Color:        ui.ColorSemanticGood,
		},
	}

	state := core.AutoState[flowchart.Model](wnd).Init(func() flowchart.Model {
		return flowchart.Model{
			Nodes: nodes,
			Edges: edges,
		}
	})

	return ui.VStack(
		flowchart.FlowChart(state.Get()).
			InputValue(state).
			ActionValue(actionState).
			NodesDraggable(true).
			NodesConnectable(true).
			ElementsSelectable(true).
			Background(flowchart.Background{
				Color:   ui.M2.WithTransparency(65),
				GridGap: 20,
			}).
			Frame(ui.Frame{}.FullWidth().FullHeight()).
			Layout(flowchart.FlowChartLayoutVertical).
			CustomContents(contents).
			MaxZoom(1.5).
			Toolbar(flowchart.Toolbar{
				Actions: []flowchart.FlowChartToolbarAction{
					flowchart.FlowChartToolbarActionAutoLayout,
					flowchart.FlowChartToolbarActionFitView,
					flowchart.FlowChartToolbarActionZoomIn,
					flowchart.FlowChartToolbarActionZoomOut,
				},
			}),
		lastAction(actionState),
	).
		Gap(ui.L8).
		Frame(ui.Frame{Height: ui.L560}.FullWidth()).
		Border(ui.Border{}.Radius(ui.L14))
}

func personNode(id, name, title string, icon core.SVG, position flowchart.Point, nodeType flowchart.NodeType) (flowchart.Node, flowchart.CustomContent) {
	return flowchart.Node{
			ID:       id,
			Position: position,
			Label:    name,
			Type:     nodeType,
		},
		flowchart.CustomContent{
			NodeID: id,
			Content: ui.VStack(
				ui.ImageIcon(icon),
				ui.VStack(
					ui.Text(name).Font(ui.TitleLarge),
					ui.Text(title).Font(ui.TitleSmall),
				),
			).Gap(ui.L4).Padding(ui.Padding{}.All(ui.L8)),
		}
}

func colorNode(state *core.State[ui.Color], id string, position flowchart.Point, nodeType flowchart.NodeType) (flowchart.Node, flowchart.CustomContent) {
	return flowchart.Node{
			ID:       id,
			Position: position,
			Type:     nodeType,
			Style:    flowchart.NodeStyleNone,
		},
		flowchart.CustomContent{
			NodeID: id,
			Content: ui.VStack(
				colorpicker.PalettePicker("Farbe", colorpicker.DefaultPalette).Value(state.Get()).State(state),
			).Gap(ui.L4).BackgroundColor(state.Get().WithTransparency(50)).Padding(ui.Padding{}.All(ui.L8)).Border(ui.Border{}.Radius(ui.L8)),
		}
}

func lastAction(state *core.State[flowchart.FlowChartActionData]) core.View {
	actionData := state.Get()

	return ui.Stack(
		ui.Grid(
			ui.GridCell(ui.Text("Node:")),
			ui.GridCell(ui.IfElse(len(actionData.Node.ID) > 0, ui.Text(fmt.Sprintf("%+v", actionData.Node)), ui.Text("-"))),
			ui.GridCell(ui.Text("Edge:")),
			ui.GridCell(ui.IfElse(len(actionData.Edge.ID) > 0, ui.Text(fmt.Sprintf("%+v", actionData.Edge)), ui.Text("-"))),
			ui.GridCell(ui.Text("Pane Point:")),
			ui.GridCell(ui.Text(fmt.Sprintf("%d %d", int(actionData.PaneX), int(actionData.PaneY)))),
			ui.GridCell(ui.Text("View Point:")),
			ui.GridCell(ui.Text(fmt.Sprintf("%d %d", int(actionData.ViewX), int(actionData.ViewY)))),
			ui.GridCell(ui.Text("Selected nodes:")),
			ui.GridCell(ui.Text(fmt.Sprintf("%+v", actionData.SelectedNodes))),
			ui.GridCell(ui.Text("Selected edges:")),
			ui.GridCell(ui.Text(fmt.Sprintf("%+v", actionData.SelectedEdges))),
		).
			Columns(2).
			RowGap(ui.L2).
			ColGap(ui.L8).
			Widths("auto", "auto"),
	).
		Position(ui.Position{
			Type:   ui.PositionFixed,
			Left:   ui.L0,
			Bottom: ui.L0,
		}).
		BackgroundColor(ui.ColorBackground.WithTransparency(10)).
		Font(ui.MonoSmall).
		Padding(ui.Padding{}.All(ui.L8))
}
