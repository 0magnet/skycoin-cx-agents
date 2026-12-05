package agentserver

import (
	"slices"
	"testing"
)

// TestAgentsLoadToolNamesWithDigits checks that the tool scan lists tool
// names that hold digits, such as the I2C tools of zclaw.
func TestAgentsLoadToolNamesWithDigits(t *testing.T) {
	s, _ := serverTest(t, cxFake(t))
	tools := s.agents["zclaw"].Tools
	for _, tool := range []string{"i2c_scan", "i2c_write", "i2c_read", "i2c_write_read"} {
		if !slices.Contains(tools, tool) {
			t.Errorf("zclaw tools %v lack %s", tools, tool)
		}
	}
}
