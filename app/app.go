package app			
	
import "monthly/internal/config"

type App struct {
	Config config.Config
}

func NewApp(config config.Config) *App {
	return &App{
		Config: config,
	}
}

func (a *App) Run() error {
	return nil
}
