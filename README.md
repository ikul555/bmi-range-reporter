# bmi-range-reporter

BMI from metric (`--kg`, `--cm`) or imperial (`--lb`, `--in`) flags, with the category printed next to the number. `--json` prints the same report as one object, and `--serve :8080` exposes it at `/bmi`.

```
go run . --kg 70 --cm 175
BMI 22.9 (normal)
```

```
git clone https://github.com/ikul555/bmi-range-reporter
go test ./...
```
