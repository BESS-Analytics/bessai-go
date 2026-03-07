package bessai

// ProviderConfig contains all provider configurations.
type ProviderConfig struct {
	STT       map[string]interface{} `json:"stt"`
	LLM       map[string]interface{} `json:"llm"`
	TTS       map[string]interface{} `json:"tts"`
	Realtime  map[string]interface{} `json:"realtime"`
	Analytics map[string]interface{} `json:"analytics"`
	Languages []interface{}          `json:"languages"`
	Defaults  map[string]interface{} `json:"defaults"`
}

// DefaultsConfig holds default model/provider settings.
type DefaultsConfig struct {
	STTProvider   string `json:"stt_provider,omitempty"`
	STTModel      string `json:"stt_model,omitempty"`
	LLMProvider   string `json:"llm_provider,omitempty"`
	LLMModel      string `json:"llm_model,omitempty"`
	VoiceProvider string `json:"voice_provider,omitempty"`
	VoiceID       string `json:"voice_id,omitempty"`
}

// LanguageEntry represents a supported language.
type LanguageEntry struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	NativeName string `json:"native_name,omitempty"`
}
