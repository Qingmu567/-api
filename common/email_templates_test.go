package common

import (
	"strings"
	"testing"
)

func TestBuildVerificationEmail(t *testing.T) {
	content := BuildVerificationEmail("123456", 10)
	for _, expected := range []string{"邮箱验证码", "123456", "10 分钟", "验证码", "NEW API"} {
		if !strings.Contains(content, expected) {
			t.Fatalf("verification email missing %q", expected)
		}
	}
}

func TestBuildPasswordResetEmailEscapesLink(t *testing.T) {
	content := BuildPasswordResetEmail(`https://muchen-ai.top/user/reset?email=a@example.com&token=abc`, 10)
	if !strings.Contains(content, "&amp;") {
		t.Fatal("password reset link should be HTML escaped")
	}
	if !strings.Contains(content, "重置密码") {
		t.Fatal("password reset email missing CTA")
	}
}
