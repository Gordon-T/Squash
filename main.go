package main

func main() {
	var model = modelInit()
	var view = viewInit()
	var presenter = presenterInit(view, model)

	presenter.m.detectOS()
	// TODO: Check if handbrake is present before checking codecs
	presenter.checkHwCodecs()
	presenter.v.makeUI(presenter)
	presenter.v.w.SetContent(presenter.v.dropScreen)
	presenter.v.w.ShowAndRun()
}
