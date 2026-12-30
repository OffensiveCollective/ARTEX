package server

import "github.com/Autumn-27/norma/llm"

// installLLMFixture publishes a mock provider exactly like production does: under
// cfgMu. Background goroutines reach the process-wide provider through
// globalProvider (server/task_llm.go), which reads llmOn / llmProv / llmCfg
// holding the same mutex. A test that assigns those fields directly therefore
// races with any goroutine still running (the credential worker pool is one), and
// the CI race detector fails the whole run:
//
//	WARNING: DATA RACE
//	Read at task_llm.go (globalProvider)
//	Previous write at credentials_test.go
//
// Always install test providers through this helper.
func (s *Server) installLLMFixture(prov llm.Provider, model string) {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	s.llmOn = true
	s.llmProv = prov
	s.llmCfg.Model = model
}
