package scanner

import (
	"slices"
	"testing"
)

func TestDependencyIdentityIncludesEcosystem(t *testing.T) {
	for _, tc := range []struct {
		name, file, body string
		want             []string
	}{
		{"npm names", "package.json", `{"dependencies":{"django":"1","pytest":"1","React":"1","pg":"1","@prisma/client":"1","playwright":"1"}}`,
			[]string{"database/postgresql/npm", "orm/prisma/npm", "test_tool/playwright/npm"}},
		{"Python distributions", "requirements.txt", "react\njest\nmysql2\nDjAnGo\nPSYCOPG2__binary\ncx.Oracle\nplaywright\n",
			[]string{"database/oracle/python", "database/postgresql/python", "framework/django/python", "test_tool/playwright/python"}},
		{"Go module paths", "go.mod", "module example.test/app\nrequire (\npytest v1\ngithub.com/gin-gonic/Gin v1\ngithub.com/labstack/echo/extra v1\ngithub.com/jackc/pgx/tools/v2 v2\ngithub.com/lib/pq v1\ngithub.com/labstack/echo/v4 v4\ngithub.com/jackc/pgx/v5 v5\n)\n",
			[]string{"database/postgresql/go", "database/postgresql/go", "framework/echo/go"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := project(t, map[string]string{tc.file: tc.body})
			p, err := Scan(t.Context(), dir, DefaultOptions())
			if err != nil || p.Coverage.Status != "complete" {
				t.Fatalf("scan: %v, coverage=%s", err, p.Coverage.Status)
			}
			var got []string
			for _, f := range p.Facts {
				switch f.Kind {
				case "framework", "database", "orm", "test_tool":
					got = append(got, f.Kind+"/"+f.Name+"/"+f.Value)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("dependency facts = %v; want %v", got, tc.want)
			}
		})
	}
}
