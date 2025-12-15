package domain

// GPTMessage представляет сообщение для GPT
type GPTMessage struct {
	Role    string `json:"role"` // system, user, assistant, function
	Content string `json:"content"`
	Name    string `json:"name,omitempty"` // для function calls
}

// GPTFunction представляет функцию для GPT
type GPTFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// GPTRequest представляет запрос к GPT
type GPTRequest struct {
	Model       string        `json:"model"`
	Messages    []GPTMessage  `json:"messages"`
	Functions   []GPTFunction `json:"functions,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

// GPTResponse представляет ответ от GPT
type GPTResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Role         string                 `json:"role"`
			Content      string                 `json:"content"`
			FunctionCall *FunctionCallResponse  `json:"function_call,omitempty"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// FunctionCallResponse представляет вызов функции в ответе GPT
type FunctionCallResponse struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

