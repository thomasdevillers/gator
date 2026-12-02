package main

type command struct {
	name string
	arguments []string
}

type commands struct {
	commandMap map[string]func(*state, command) error
}

func (cmds *commands) run(s *state, cmd command) error {
	err := cmds.commandMap[cmd.name](s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (cmds *commands) register(name string, f func(*state, command) error) error {
	cmds.commandMap[name] = f
	return nil
}