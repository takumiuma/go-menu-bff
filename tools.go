//go:build tools

package tools

// gqlgen を依存関係に追加するためのダミーパッケージ
import (
	_ "github.com/99designs/gqlgen"
)
