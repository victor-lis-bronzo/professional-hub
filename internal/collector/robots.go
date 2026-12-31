package collector

import (
	"context"
	"net/url"
	"strings"
)

// robotsName é o nome do hub em um robots.txt; o User-Agent é o nome com "-collector".
const robotsName = "professional-hub"

type robotsRule struct {
	allow   bool
	pattern string
}

type robots []robotsRule

// parseRobots devolve as regras que valem para o hub: as dos grupos com o nome dele ou,
// sem nenhum, as dos grupos "*" (RFC 9309).
func parseRobots(txt string) robots {
	var mine, any robots
	var named, forMe, forAll, inRules bool
	for line := range strings.Lines(strings.TrimPrefix(txt, "\ufeff")) {
		line, _, _ = strings.Cut(line, "#")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		switch key {
		case "user-agent":
			if inRules {
				forMe, forAll, inRules = false, false, false
			}
			switch strings.ToLower(value) {
			case robotsName, userAgent:
				forMe, named = true, true
			case "*":
				forAll = true
			}
		case "allow", "disallow":
			inRules = true
			if value == "" {
				continue
			}
			rule := robotsRule{key == "allow", unescape(value)}
			if forMe {
				mine = append(mine, rule)
			}
			if forAll {
				any = append(any, rule)
			}
		}
	}
	if named {
		return mine
	}
	return any
}

// allows: a regra mais longa que casa decide; no empate, vale o Allow. São milhares de regras
// em um robots.txt grande: com o prazo de ctx vencido, para e não libera.
func (rules robots) allows(ctx context.Context, u *url.URL) bool {
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	path = unescape(path)
	best, allowed := -1, true
	for _, r := range rules {
		if ctx.Err() != nil {
			return false
		}
		if n := len(r.pattern); (n > best || n == best && r.allow) && matches(r.pattern, path) {
			best, allowed = n, r.allow
		}
	}
	return allowed
}

// matches compara um caminho com um padrão: "*" é qualquer trecho e "$" no fim é o fim.
func matches(pattern, path string) bool {
	pattern, anchored := strings.CutSuffix(pattern, "$")
	parts := strings.Split(pattern, "*")
	rest, ok := strings.CutPrefix(path, parts[0])
	if !ok {
		return false
	}
	for i, part := range parts[1:] {
		if anchored && i == len(parts)-2 {
			return strings.HasSuffix(rest, part)
		}
		at := strings.Index(rest, part)
		if at < 0 {
			return false
		}
		rest = rest[at+len(part):]
	}
	return !anchored || rest == ""
}

// unescape deixa a regra e o caminho na mesma grafia.
func unescape(s string) string {
	if out, err := url.PathUnescape(s); err == nil {
		return out
	}
	return s
}
