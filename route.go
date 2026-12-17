package reactea

import (
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

type RouteUpdatedMsg struct {
	Original string
}

// Global Route object, substitute of window.location
// Feel free to use standard path package
//
// stateMu guards these and isUpdate. Reactea runs every tea.Cmd on its own
// goroutine, so a command reading the route races the event loop writing it
// unless both go through here.
var (
	stateMu         sync.RWMutex
	currentRoute    = "/"
	lastRoute       = "/"
	wasRouteChanged = false
)

func CurrentRoute() string {
	stateMu.RLock()
	defer stateMu.RUnlock()

	return currentRoute
}

func LastRoute() string {
	stateMu.RLock()
	defer stateMu.RUnlock()

	return lastRoute
}

func WasRouteChanged() bool {
	stateMu.RLock()
	defer stateMu.RUnlock()

	return wasRouteChanged
}

func SetRoute(target string) tea.Cmd {
	stateMu.Lock()
	defer stateMu.Unlock()

	if !isUpdate {
		panic("tried updating global route not in update")
	}

	if len(target) == 0 || target[0] != '/' {
		panic("can't set route to non-root path")
	}

	// lastRoute captures the route as it was at the start of this Update
	// (before the first change), so it survives multiple SetRoute calls.
	if !wasRouteChanged {
		lastRoute = currentRoute
	}

	currentRoute = target

	// Derive the change flag from the net result rather than latching on the
	// first change, so a change-then-revert within one Update (e.g.
	// SetRoute("/a") then SetRoute("/")) does not trigger a spurious re-route.
	wasRouteChanged = currentRoute != lastRoute
	return nil
}

func beginUpdate() {
	stateMu.Lock()
	defer stateMu.Unlock()

	wasRouteChanged = false
	isUpdate = true
}

// endUpdate closes the update stage and reports the route as it was before the
// stage, plus whether it ended up changed.
func endUpdate() (string, bool) {
	stateMu.Lock()
	defer stateMu.Unlock()

	isUpdate = false

	return lastRoute, wasRouteChanged
}

func resetRouteState() {
	stateMu.Lock()
	defer stateMu.Unlock()

	isUpdate = false
	currentRoute = "/"
	lastRoute = "/"
	wasRouteChanged = false
}

func Navigate(target string) tea.Cmd {
	var currentRouteLevels []string

	if len(target) == 0 {
		// Just don't navigate if no target was given
		return nil
	}

	// Check whether target is absolute
	if target[0] == '/' {
		currentRouteLevels = []string{}
	} else {
		// Strip the leading empty element (from the leading '/') and any
		// trailing empty element. Guard the slice so a malformed currentRoute
		// (e.g. one without a leading '/') can't trigger an out-of-range panic.
		levels := strings.Split(CurrentRoute(), "/")
		if len(levels) >= 2 {
			currentRouteLevels = levels[1 : len(levels)-1]
		} else {
			currentRouteLevels = []string{}
		}
	}

	for _, targetLevel := range strings.Split(target, "/") {
		switch targetLevel {
		case ".", "":
		case "..":
			if len(currentRouteLevels) > 0 {
				currentRouteLevels = currentRouteLevels[:len(currentRouteLevels)-1]
			}
		default:
			currentRouteLevels = append(currentRouteLevels, targetLevel)
		}
	}

	return SetRoute("/" + strings.Join(currentRouteLevels, "/"))
}

// Checks whether route (e.g. /teams/123/12) matches
// placeholder (e.g /teams/:teamId/:playerId)
// Returns map of found params and if it matches
// Params have to follow regex ^:.*$
// ^ being beginning of current path level (/^level/)
// $ being end of current path level (/level$/)
//
// Note: Entire matched route can be accessed with key "$"
// Note: Placeholders can be optional => /foo/?:/?: will match foo/bar and foo and /foo/bar/baz
// Optional placeholders may appear anywhere and backtrack when the rest of the
// pattern requires the segment => /foo/?:/bar matches /foo/bar and /foo/x/bar
// Note: A catch-all placeholder is recursive and must be the final placeholder => /foo/+?: will match /foo/bar and foo and /foo/bar/baz
// Note: It allows for defining wildcards with /foo/:/bar
// Note: Duplicate params will result in overwrite of first param
func RouteMatchesPlaceholder(route string, placeholder string) (map[string]string, bool) {
	var (
		routeLevels       = strings.Split(route, "/")
		placeholderLevels = strings.Split(placeholder, "/")
	)

	if len(route) > 0 && route[0] == '/' {
		routeLevels = routeLevels[1:]
	} else {
		// Checking against non-root route is forbidden
		return nil, false
	}

	if len(placeholder) > 0 && placeholder[0] == '/' {
		placeholderLevels = placeholderLevels[1:]
	} else {
		// Checking against non-root placeholder is forbidden
		return nil, false
	}

	for i, placeholderLevel := range placeholderLevels {
		if strings.HasPrefix(placeholderLevel, "+?:") && i != len(placeholderLevels)-1 {
			// A catch-all consumes all remaining route levels, so trailing
			// pattern segments could never be enforced.
			return nil, false
		}
	}

	params := make(map[string]string, len(placeholderLevels)+1)
	params["$"] = route

	return matchRoutePlaceholder(routeLevels, placeholderLevels, 0, 0, params)
}

func matchRoutePlaceholder(routeLevels, placeholderLevels []string, routeIndex, placeholderIndex int, params map[string]string) (map[string]string, bool) {
	if placeholderIndex == len(placeholderLevels) {
		if routeIndex == len(routeLevels) {
			return params, true
		}

		return nil, false
	}

	placeholderLevel := placeholderLevels[placeholderIndex]

	switch {
	case strings.HasPrefix(placeholderLevel, "+?:"):
		if placeholderLevel != "+?:" {
			params[placeholderLevel[3:]] = strings.Join(routeLevels[routeIndex:], "/")
		}
		return params, true
	case strings.HasPrefix(placeholderLevel, "?:"):
		if routeIndex < len(routeLevels) {
			consumed := cloneParams(params)
			if placeholderLevel != "?:" {
				consumed[placeholderLevel[2:]] = routeLevels[routeIndex]
			}
			if matched, ok := matchRoutePlaceholder(routeLevels, placeholderLevels, routeIndex+1, placeholderIndex+1, consumed); ok {
				return matched, true
			}
		}

		skipped := cloneParams(params)
		if placeholderLevel != "?:" {
			skipped[placeholderLevel[2:]] = ""
		}
		return matchRoutePlaceholder(routeLevels, placeholderLevels, routeIndex, placeholderIndex+1, skipped)
	case strings.HasPrefix(placeholderLevel, ":"):
		if routeIndex >= len(routeLevels) {
			return nil, false
		}

		next := cloneParams(params)
		if placeholderLevel != ":" {
			next[placeholderLevel[1:]] = routeLevels[routeIndex]
		}
		return matchRoutePlaceholder(routeLevels, placeholderLevels, routeIndex+1, placeholderIndex+1, next)
	default:
		if routeIndex >= len(routeLevels) || routeLevels[routeIndex] != placeholderLevel {
			return nil, false
		}
		return matchRoutePlaceholder(routeLevels, placeholderLevels, routeIndex+1, placeholderIndex+1, params)
	}
}

func cloneParams(params map[string]string) map[string]string {
	cloned := make(map[string]string, len(params))
	for key, value := range params {
		cloned[key] = value
	}
	return cloned
}

// It might be important to do so in some scenarios.
// Basically causes rerender so ALL components are
// aware of changed routes
func updatedRoute(original string) tea.Cmd {
	return func() tea.Msg {
		return RouteUpdatedMsg{original}
	}
}
