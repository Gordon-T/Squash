package main

func main() {
	var model = modelInit()
	var view = viewInit()
	var presenter = presenterInit(view, model)

	presenter.m.detectOS()
	err := presenter.checkEnvironment()
	presenter.checkHwCodecs()

	presenter.v.makeUI(presenter)
	presenter.loadSettings(true)
	presenter.v.showDropScreen()
	if err != nil {
		presenter.v.showSetup()
	}
	presenter.v.w.ShowAndRun()
}
