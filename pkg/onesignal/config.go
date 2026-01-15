package onesignal

var (
	TemplateNewCollaboration   = "30fd1158-1b78-4a60-b90c-58cb224fc5f7"
	TemplateResetPassword      = "d55d5d0a-be1c-4776-b7ef-7edb96890fc4"
	TemplatePasswordChanged    = "4b8e643a-bf6a-4311-942e-6a273ce7e3f0"
	TemplateEmailConfirmed     = "52e717ca-4c13-406b-bee0-0c13642cbfad"
	TemplateConfirmEmail       = "549af8eb-ca3b-456b-9709-42554b22ee1a"
	TemplateStoriesDeactivated = "65b9f42f-2476-4697-8273-fcd83e7617e9"
	TemplateStoriesActivated   = "7d4eb949-c7aa-40ec-adf2-3bd6c317030a"
	TemplateMauWarning         = "2ed6dbb8-f37a-4422-895b-318d31b6ade1"
	TemplateMauAlert           = "b35ca604-b7c7-427c-a899-e04f3d0e9b1c"
)

type Config struct {
	AppKey string `yaml:"one_signal_app_key" json:"one_signal_app_key" env:"ONE_SIGNAL_APP_KEY"`
	AppID  string `yaml:"one_signal_app_id"  json:"one_signal_app_id"  env:"ONE_SIGNAL_APP_ID"`
}

func NewConfig() *Config {
	return &Config{}
}
