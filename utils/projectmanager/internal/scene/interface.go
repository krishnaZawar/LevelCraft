package scene

// SceneManager interface allows for the management of scenes in a project
type SceneManager interface {
	// create new scene
	Create() (*GameScene, error)
	// load existing gamescene
	Load() (*GameScene, error)
	// save the updated gamescene
	Save(updatedScene *GameScene) error

	// validates the scene arrangement structure in the project
	Validate() error
}
