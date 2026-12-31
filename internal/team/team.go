// Package team lista os atalhos de modelo que o orq aceita.
package team

import "slices"

// Aliases são os atalhos de modelo, na ordem em que aparecem na ajuda.
var Aliases = []string{"fable", "opus", "sonnet", "haiku"}

// IsAlias diz se s é um dos atalhos de Aliases.
func IsAlias(s string) bool { return slices.Contains(Aliases, s) }
