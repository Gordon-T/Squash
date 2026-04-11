package main

func main() {
	var model = modelInit()
	var view = viewInit()
	var presenter = presenterInit(view, model)

	presenter.m.detectOS()
	presenter.checkEnvironment()
	presenter.checkHwCodecs()

	presenter.v.makeUI(presenter)
	presenter.v.w.SetContent(presenter.v.dropScreen)
	presenter.v.w.ShowAndRun()
}
