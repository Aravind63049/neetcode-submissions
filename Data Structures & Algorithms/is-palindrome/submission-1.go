

func isPalindrome(s string) bool {
    chars := []rune(s)

    l := 0
    r := len(chars) - 1

    for l < r {
        if !unicode.IsLetter(chars[l]) && !unicode.IsDigit(chars[l]) {
            l++
        } else if !unicode.IsLetter(chars[r]) && !unicode.IsDigit(chars[r]) {
            r--
        } else {
            if unicode.ToLower(chars[l]) != unicode.ToLower(chars[r]) {
                return false
            }
            l++
            r--
        }
    }

    return true
}