package mentcare

import (
    "strings"
    "unicode"
)

func validateEmail(email string) bool {
    if strings.IndexFunc(email, unicode.IsSpace) >= 0 {
        return false
    }

    parts := strings.Split(email, "@")

    if len(parts) != 2 {
        return false
    }

    if parts[0] == "" {
        return false
    }

    domain := parts[1]

    if !strings.Contains(domain, ".") {
        return false
    }

    if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
        return false
    }

    return true
}
