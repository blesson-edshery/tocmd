package app

func toggleAutoDelete(settings *Settings) {
	(*settings).autoDelete = !(*settings).autoDelete 
}

func toggleTaskFocus(settings *Settings) {
	(*settings).taskFocus = !(*settings).taskFocus 
}

func updateColours(settings *Settings, newColours CLIcolours) {
	
}

func updateCommands(settings *Settings, newCmds Commands)