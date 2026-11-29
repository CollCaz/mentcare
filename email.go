package mentcare

import (
    "strings"
    "unicode"
)

func validateEmail(email string) bool {
    parts := strings.Split(email, "@")

    if len(parts) != 2 || parts[0] == "" ||
        strings.IndexFunc(email, unicode.IsSpace) >= 0 {
        return false
    }

    domain := parts[1]

    return strings.Contains(domain, ".") &&
        !strings.HasPrefix(domain, ".") &&
        !strings.HasSuffix(domain, ".")
}
