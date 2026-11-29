package mentcare

import "testing"

func TestValidateEmail(t *testing.T) {
    tests := []struct {
        email    string
        expected bool
    }{
        {"user@example.com", true},
        {"user.example.com", false},
        {"user@@example.com", false},
        {"@example.com", false},
        {"user@", false},
        {"user@example", false},
        {"user@.com", false},
        {"user@example.", false},
        {"user name@example.com", false},
    }

    for _, test := range tests {
        actual := validateEmail(test.email)

        if actual != test.expected {
            t.Errorf("validateEmail(%q) = %v, expected %v", test.email, actual, test.expected)
        }
    }
}
