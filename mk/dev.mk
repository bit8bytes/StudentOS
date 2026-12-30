## run/www: run the web application with live reload
.PHONY: run/www
run/www:
	reflex -s -r '\.(go|tmpl|js|css)$$' -- go run ./cmd/www server

## fmt/tmpl: format .tmpl files with djlint
.PHONY: fmt/tmpl
fmt/tmpl:
	djlint . --extension=tmpl --profile=golang --reformat --quiet --warn